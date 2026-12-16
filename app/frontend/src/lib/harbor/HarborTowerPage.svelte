<!-- Harbor's Tower page (redesign 3, part 5; Ben approved the picture on 30
     Nov 2026): problems first, then six tiles with their last day as a
     little line (tap one for the full day, week or month), the drives, the
     apps with a Restart button, Tower's jobs (app updates only when Ben
     presses Update in Unraid), the black box, game servers from AMP and the
     nightly internet check. The older tabs (Jobs, Downloads, Rules,
     Shrinker) are one tap away under "More". -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import Icon, { type IconName } from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import type { ScheduleRow } from '#lib/health/index.ts';
	import type { LibraryFolder } from '#lib/core/types.ts';
	import { refreshTowerNow, towerNow } from './tower-now.svelte.ts';
	import { TILE_DEFAULT, tileOf, type TileId } from './home.ts';
	import { jobLines } from './tower.ts';
	import HarborTowerChart from './HarborTowerChart.svelte';
	import HarborFailingDrive from './HarborFailingDrive.svelte';
	import { appButton, appLine, dayTile, driveSize, drivesLine, playersLine, sparkPath, tileScale, towerSubtitle, type DayTile, type GamesAnswer, type SpeedView, type TowerPage } from './tower-page.ts';

	const canAct = $derived(session.can('settings') && !session.kid);

	let data = $state<TowerPage | null>(null);
	let failed = $state('');
	let games = $state<GamesAnswer | null>(null);
	let watching = $state<number | null>(null);
	let freeBytes = $state<number | null>(null);
	let schedules = $state<ScheduleRow[]>([]);
	let now = $state(Date.now());

	// Home's tiles link to /tower?tile=cpu and so on: that tile opens first.
	let open = $state<DayTile | null>(dayTile(page.url.searchParams.get('tile')));
	function openTile(k: DayTile | null) {
		open = k;
	}

	async function load() {
		const [p, w, f, s] = await Promise.allSettled([
			api.get<TowerPage>('/harbor/tower/page'),
			api.get<{ watching: unknown[] | null }>('/media-servers/watching'),
			api.get<{ library_folders: LibraryFolder[] }>('/library-folders'),
			api.get<{ schedules: ScheduleRow[] }>('/schedules'),
			refreshTowerNow()
		]);
		if (p.status === 'fulfilled') {
			data = p.value;
			failed = '';
		} else if (!data) failed = message(p.reason);
		if (w.status === 'fulfilled') watching = w.value.watching?.length ?? 0;
		if (f.status === 'fulfilled') {
			const frees = (f.value.library_folders ?? []).map((x) => x.free_space).filter((n) => n > 0);
			freeBytes = frees.length ? Math.max(...frees) : null;
		}
		if (s.status === 'fulfilled') schedules = s.value.schedules ?? [];
		now = Date.now();
	}
	async function loadGames() {
		games = await api.get<GamesAnswer>('/harbor/tower/games').catch(() => games);
	}

	onMount(() => {
		void load();
		void loadGames();
		const t = setInterval(() => {
			if (document.visibilityState === 'visible') {
				void load();
				void loadGames();
			}
		}, 30_000);
		return () => clearInterval(t);
	});

	const alerts = $derived(towerNow.answer?.alerts ?? []);
	const tiles = $derived(TILE_DEFAULT.map((id) => tileOf(id, { tower: towerNow.answer, watching, freeBytes, speedBps: null, coming: null, waiting: null })));
	const sub = $derived(towerSubtitle(data?.unraid ?? '', data?.up_since ?? towerNow.answer?.up_since ?? null, page.url.hostname, now));
	let showAllApps = $state(false);
	const apps = $derived(data?.apps ?? []);
	const shownApps = $derived(showAllApps ? apps : apps.filter((a) => !a.game || !games?.set_up).slice(0, 6));
	const running = $derived(apps.filter((a) => a.running).length);
	const backup = $derived(jobLines(schedules, now).find((j) => j.kind.includes('backup')));

	function spark(id: TileId) {
		return sparkPath(data?.spark?.[id] ?? [], 200, 36, tileScale(id));
	}

	// Restart asks twice when people are watching (only Jellyfin can tell).
	let sure = $state('');
	let sureTimer: ReturnType<typeof setTimeout> | undefined;
	let busy = $state('');
	async function appAction(name: string, action: 'restart' | 'start' | 'stop', careful: boolean) {
		if (careful && sure !== name + action) {
			sure = name + action;
			clearTimeout(sureTimer);
			sureTimer = setTimeout(() => (sure = ''), 5000);
			return;
		}
		sure = '';
		busy = name;
		try {
			const r = await api.post<{ message: string }>(`/harbor/tower/apps/${encodeURIComponent(name)}/${action}`);
			toasts.push(r.message, 'ok');
			await load();
		} catch (e) {
			toasts.push('Tower did not take that', 'fail', { body: message(e) });
		} finally {
			busy = '';
		}
	}
	async function gameAction(id: string, name: string, action: 'start' | 'stop') {
		if (action === 'stop' && sure !== id + action) {
			sure = id + action;
			clearTimeout(sureTimer);
			sureTimer = setTimeout(() => (sure = ''), 5000);
			return;
		}
		sure = '';
		busy = id;
		try {
			const r = await api.post<{ message: string }>(`/harbor/tower/games/${encodeURIComponent(id)}/${action}`);
			toasts.push(r.message, 'ok');
			setTimeout(() => void loadGames(), 4000);
		} catch (e) {
			toasts.push(`Could not ${action} ${name}`, 'fail', { body: message(e) });
		} finally {
			busy = '';
		}
	}

	let speedBusy = $state(false);
	async function checkSpeed() {
		speedBusy = true;
		try {
			const v = await api.post<SpeedView>('/harbor/tower/speed/run');
			if (data) data.speed = v;
			toasts.push(v.words, v.slow ? 'info' : 'ok');
		} catch (e) {
			toasts.push('The speed check did not run', 'fail', { body: message(e) });
		} finally {
			speedBusy = false;
		}
	}

	const ALERT_ICON: Record<string, IconName> = { power: 'plug', vpn: 'shield', heat: 'alert', memory: 'grid', drive: 'archive', crash: 'refresh', space: 'folder', app: 'tools', backup: 'archive', update: 'download', link: 'globe', outside: 'globe' };
	const TONE_DOT: Record<string, string> = { ok: 'ok', grey: 'grey', red: 'red', amber: 'amber' };
	const JOB_ICON: Record<string, IconName> = { parity: 'check', mover: 'refresh', updates: 'download', backup: 'archive', speed: 'gauge' };
	const unraid = $derived(`http://${page.url.hostname}:8080/Main`);
</script>

<section class="tower" aria-label="Tower" data-testid="harbor-tower-page">
	<header class="top">
		<span class="ticon"><Icon name="tools" size={20} /></span>
		<div class="grow">
			<h1>Tower</h1>
			{#if sub}<span class="muted sub">{sub}</span>{/if}
		</div>
		<a class="btn" href={to('/settings/alerts')}><Icon name="bell" size={16} />Alerts</a>
		<details class="more-menu">
			<summary class="btn icon" aria-label="More Tower pages"><Icon name="more" size={18} /></summary>
			<div class="menu" role="menu">
				<a role="menuitem" href={to('/tower?tab=jobs')}>Harbor's own jobs</a>
				<a role="menuitem" href={to('/tower?tab=downloads')}>Downloads and safety checks</a>
				<a role="menuitem" href={to('/tower?tab=rules')}>Everyday rules</a>
				<a role="menuitem" href={to('/tower?tab=shrinker')}>Shrinker</a>
				<a role="menuitem" href={to('/tower?tab=switchover')}>Switch-over check</a>
				<a role="menuitem" href={to('/tower?tab=drops')}>Drop folders</a>
				<a role="menuitem" href={to('/settings/health')}>Health checks</a>
			</div>
		</details>
	</header>

	{#each alerts as a (a.key)}
		<div class="al {a.level === 'red' ? 'r' : 'a'}" data-testid="tower-alert">
			<span class="ai"><Icon name={ALERT_ICON[a.kind] ?? 'alert'} size={17} /></span>
			<p><b>{a.title}</b> <span class="muted">{a.text}</span></p>
			{#if a.kind === 'drive' && a.key.startsWith('drive:failing:')}<a class="btn sm" href="#failing">See what's on it</a>{:else if a.kind === 'drive'}<a class="btn sm" href="#drives">See drives</a>{:else if a.do}<a class="btn sm" href="#apps">See apps</a>{:else if a.button && a.href && a.href !== '/tower'}<a class="btn sm" href={to(a.href)}>{a.button}</a>{/if}
		</div>
	{/each}

	{#if failed}<p class="al a"><span class="muted">Harbor could not read the Tower page: {failed}</span></p>{/if}
	{#if data && !data.linked}
		<div class="al a"><span class="ai"><Icon name="info" size={17} /></span><p><b>Tower's health readings are not shared with Harbor yet.</b> <span class="muted">Run Glowfin's setup command on Tower once, then run Harbor's install command again. The tiles fill in after that.</span></p></div>
	{:else if data && !data.tower_file}
		<div class="al a"><span class="ai"><Icon name="info" size={17} /></span><p><b>Drives and apps show up within the hour.</b> <span class="muted">Tower picks up the newest Glowfin helper by itself each hour, and then hands Harbor its drives, apps and jobs.</span></p></div>
	{/if}

	<div class="tiles" data-testid="tower-tiles">
		{#each tiles as tl (tl.id)}
			{@const sp = spark(tl.id)}
			<button type="button" class="tile {tl.tone}" onclick={() => openTile(tl.id as DayTile)} aria-label="{tl.label}: {tl.value}. Show the last 24 hours">
				<span class="tl"><Icon name={tl.icon as IconName} size={16} />{tl.label}</span>
				<b>{tl.value}</b>
				<svg viewBox="0 0 200 36" preserveAspectRatio="none" aria-hidden="true">
					{#if sp.line}<path d={sp.area} class="ar" /><path d={sp.line} class="ln" vector-effect="non-scaling-stroke" />{/if}
				</svg>
			</button>
		{/each}
	</div>

	<div class="grid">
		<HarborFailingDrive />
		<div class="card" id="drives" data-testid="tower-drives">
			<div class="card-h">
				<span class="hic"><Icon name="archive" size={15} /></span>
				<h2>Drives</h2>
				{#if data}<span class="muted sub">{drivesLine(data.drives)}</span>{/if}
				<a class="more" href={unraid} target="_blank" rel="noopener">Open Unraid</a>
			</div>
			{#each data?.drives ?? [] as d (d.name)}
				<div class="drow">
					<span class="dn"><b>{d.label}</b> <span class="muted">{driveSize(d.size)}</span></span>
					{#if d.used_pct >= 0}
						<span class="bar"><i class:warm={d.used_pct >= 90 || d.tone === 'red'} style:width="{d.used_pct}%"></i></span>
						<span class="pct">{d.used_pct}%</span>
					{:else}
						<span class="note muted">{d.note ?? ''}</span>
					{/if}
					<span class="tmp muted">{d.temp != null ? `${d.temp}°C` : d.asleep ? 'Asleep' : '–'}</span>
					<span class="state {d.tone}" title={d.tone === 'red' && d.note ? d.note : undefined}><i class="dot"></i>{d.words}</span>
				</div>
			{:else}
				<p class="empty">{data ? 'Tower has not shared its drives yet.' : 'Reading the drives…'}</p>
			{/each}
		</div>

		<div class="card" id="apps" data-testid="tower-apps">
			<div class="card-h">
				<span class="hic"><Icon name="play" size={15} /></span>
				<h2>Apps</h2>
				{#if apps.length}<span class="muted sub">{running} running</span>{/if}
				{#if apps.length > 6}<button type="button" class="more" onclick={() => (showAllApps = !showAllApps)}>{showAllApps ? 'Fewer' : `All ${apps.length}`}</button>{/if}
			</div>
			{#each shownApps as a (a.name)}
				{@const act = appButton(a)}
				{@const careful = act === 'restart' && a.name.toLowerCase() === 'jellyfin' && !!watching}
				<div class="arow">
					<i class="dot {TONE_DOT[a.tone]}"></i>
					<b class="an">{a.nice}</b>
					<span class="muted al2">{appLine(a, watching)}</span>
					{#if canAct && !a.asked}
						<button type="button" class="btn sm" disabled={busy === a.name} onclick={() => appAction(a.name, act, careful)} data-testid="app-{act}">
							{sure === a.name + act ? `Sure? ${watching} watching` : act === 'restart' ? 'Restart' : 'Start'}
						</button>
					{/if}
				</div>
			{:else}
				<p class="empty">{data ? 'Tower has not shared its apps yet.' : 'Reading the apps…'}</p>
			{/each}
		</div>

		<div class="card" data-testid="tower-jobs">
			<div class="card-h">
				<span class="hic amber"><Icon name="clock" size={15} /></span>
				<h2>Jobs</h2>
			</div>
			{#if backup}
				<div class="jrow">
					<span class="ji {backup.tone === 'fail' ? 'amber' : ''}"><Icon name={backup.tone === 'fail' ? 'alert' : 'check'} size={15} /></span>
					<div class="grow"><b>Harbor's backup</b><span class="muted">{backup.note || (backup.last ? `${backup.last} · finished` : 'Not run yet')}</span></div>
					<span class="nx">{backup.next}</span>
				</div>
			{/if}
			{#each data?.jobs ?? [] as j (j.key)}
				<div class="jrow">
					<span class="ji {j.tone}"><Icon name={JOB_ICON[j.key] ?? 'clock'} size={15} /></span>
					<div class="grow"><b>{j.name}</b><span class="muted">{j.line}</span></div>
					<span class="nx">{j.next}</span>
				</div>
			{/each}
			<div class="jrow" data-testid="tower-speed">
				<span class="ji {data?.speed?.slow ? 'amber' : ''}"><Icon name="gauge" size={15} /></span>
				<div class="grow"><b>Internet speed check</b><span class="muted">{data?.speed?.words ?? 'Every night at 4:30 AM. The first one runs tonight.'}</span></div>
				{#if canAct}<button type="button" class="btn sm" disabled={speedBusy} onclick={checkSpeed}>{speedBusy ? 'Checking…' : 'Check now'}</button>{:else}<span class="nx">{data?.speed?.next ?? 'Tonight 4:30 AM'}</span>{/if}
			</div>
		</div>

		<div class="card" data-testid="tower-box">
			<div class="card-h">
				<span class="hic"><Icon name="shield" size={15} /></span>
				<h2>Black box</h2>
				<a class="more" href={to('/settings/health')}>All records</a>
			</div>
			{#each data?.box ?? [] as b, i (i)}
				<div class="brow"><i class="dot {b.tone}"></i><div class="grow"><b>{b.title}</b><span class="muted">{b.text}</span></div></div>
			{:else}
				<p class="empty">{data ? 'Nothing written down yet.' : 'Reading the black box…'}</p>
			{/each}
		</div>

		<div class="card wide" data-testid="tower-games">
			<div class="card-h">
				<span class="hic violet"><Icon name="sparkle" size={15} /></span>
				<h2>Game servers</h2>
				{#if games?.set_up && games.games.length}<span class="muted sub">{games.games.filter((g) => g.running).length} running</span>{/if}
				{#if games?.link}<a class="more" href={games.link} target="_blank" rel="noopener">Open AMP</a>{:else}<a class="more" href={to('/settings/connections#amp')}>Set up AMP</a>{/if}
			</div>
			{#if !games}
				<p class="empty">Asking AMP…</p>
			{:else if !games.set_up}
				<p class="empty">Game servers run in AMP. Give Harbor its own AMP account in <a href={to('/settings/connections#amp')}>Settings › Connections</a> and they show up here with their players and a Start or Stop button.</p>
			{:else if games.problem}
				<p class="empty">Harbor could not read AMP: {games.problem}. <a href={to('/settings/connections#amp')}>Check Harbor's AMP sign-in</a>.</p>
			{:else}
				{#each games.games as g (g.id)}
					<div class="arow">
						<i class="dot {TONE_DOT[g.tone]}"></i>
						<b class="an">{g.name}</b>
						<span class="muted al2">{playersLine(g)}{g.game ? ` · ${g.game}` : ''}</span>
						{#if canAct}
							{#if g.running}
								<button type="button" class="btn sm" disabled={busy === g.id} onclick={() => gameAction(g.id, g.name, 'stop')}>{sure === g.id + 'stop' ? (g.players ? `Sure? ${g.players} playing` : 'Sure?') : 'Stop'}</button>
							{:else}
								<button type="button" class="btn sm" disabled={busy === g.id} onclick={() => gameAction(g.id, g.name, 'start')}>Start</button>
							{/if}
						{/if}
					</div>
				{:else}
					<p class="empty">AMP has no game servers yet.</p>
				{/each}
			{/if}
		</div>
	</div>
</section>

{#if open}<HarborTowerChart tile={open} onclose={() => openTile(null)} />{/if}

<style>
	.tower { display: flex; flex-direction: column; gap: 16px; max-width: 1480px; margin: 0 auto; }
	.muted { color: var(--text-muted); }
	.grow { flex: 1; min-width: 0; }
	.top { display: flex; align-items: center; gap: 14px; }
	.top .grow { display: flex; align-items: baseline; gap: 14px; flex-wrap: wrap; }
	.top h1 { margin: 0; font: 600 var(--fs-6)/1.15 var(--font-ui); letter-spacing: -0.01em; }
	.top .sub { font-size: var(--fs-3); }
	.ticon { width: 44px; height: 44px; border-radius: var(--r-b); display: grid; place-items: center; background: var(--surface-2); border: 1px solid var(--line); color: var(--text-muted); flex: none; }
	.btn { display: inline-flex; align-items: center; gap: 7px; height: 38px; padding: 0 14px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: var(--surface-1); color: var(--text); font: 500 var(--fs-2)/1 var(--font-ui); text-decoration: none; white-space: nowrap; cursor: pointer; flex: none; }
	.btn:hover:not(:disabled) { background: var(--surface-2); }
	.btn:disabled { opacity: 0.55; cursor: default; }
	.btn.sm { height: 32px; padding: 0 13px; font-size: var(--fs-2); }
	.btn.icon { width: 38px; padding: 0; justify-content: center; list-style: none; }
	.btn.icon::-webkit-details-marker { display: none; }
	.btn:focus-visible, .more:focus-visible, .tile:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.more-menu { position: relative; }
	.menu { position: absolute; right: 0; top: calc(100% + 6px); z-index: 20; min-width: 240px; padding: 6px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: var(--surface-1); box-shadow: var(--shadow-lift); display: flex; flex-direction: column; }
	.menu a { padding: 10px 12px; border-radius: var(--r-s); color: var(--text); text-decoration: none; font-size: var(--fs-2); }
	.menu a:hover, .menu a:focus-visible { background: var(--surface-2); outline: none; }

	.al { display: flex; align-items: center; gap: 12px; margin: 0; padding: 10px 12px 10px 14px; border-radius: var(--r-c); border: 1px solid; font-size: var(--fs-3); }
	.al p { flex: 1; min-width: 0; margin: 0; }
	.al b { font-weight: 600; }
	.ai { width: 32px; height: 32px; border-radius: var(--r-b); display: grid; place-items: center; flex: none; }
	.al.r { background: color-mix(in srgb, var(--fail) 12%, var(--surface-1)); border-color: color-mix(in srgb, var(--fail) 42%, transparent); }
	.al.r .ai { background: color-mix(in srgb, var(--fail) 22%, transparent); color: var(--fail); }
	.al.a { background: color-mix(in srgb, var(--wait) 9%, var(--surface-1)); border-color: color-mix(in srgb, var(--wait) 36%, transparent); }
	.al.a .ai { background: color-mix(in srgb, var(--wait) 20%, transparent); color: var(--wait); }

	.tiles { display: grid; grid-template-columns: repeat(6, minmax(0, 1fr)); gap: 12px; }
	.tile { display: flex; flex-direction: column; gap: 8px; padding: 14px 14px 10px; border-radius: var(--r-c); background: var(--surface-1); border: 1px solid var(--line); color: var(--text); text-align: start; cursor: pointer; min-width: 0; font: inherit; }
	.tile:hover { background: var(--surface-2); }
	.tl { display: flex; align-items: center; gap: 8px; color: var(--text-muted); font-size: var(--fs-2); }
	.tl :global(.icon) { color: var(--ok); }
	.tile b { font: 600 var(--fs-4)/1.2 var(--font-ui); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.tile svg { width: 100%; height: 36px; display: block; }
	.tile .ln { fill: none; stroke: var(--ok); stroke-width: 2; stroke-linejoin: round; }
	.tile .ar { fill: color-mix(in srgb, var(--ok) 16%, transparent); }
	.tile.live .tl :global(.icon), .tile.live .ln { color: var(--sea-home); stroke: var(--sea-home); }
	.tile.amber { border-color: color-mix(in srgb, var(--wait) 45%, transparent); }
	.tile.amber b, .tile.amber .tl :global(.icon) { color: var(--wait); }
	.tile.amber .ln { stroke: var(--wait); }
	.tile.amber .ar { fill: color-mix(in srgb, var(--wait) 16%, transparent); }
	.tile.red { border-color: color-mix(in srgb, var(--fail) 50%, transparent); }
	.tile.red b, .tile.red .tl :global(.icon) { color: var(--fail); }
	.tile.red .ln { stroke: var(--fail); }
	.tile.red .ar { fill: color-mix(in srgb, var(--fail) 16%, transparent); }

	.grid { display: grid; grid-template-columns: minmax(0, 1.25fr) minmax(0, 1fr); gap: 18px; align-items: start; }
	.card { background: var(--surface-1); border: 1px solid var(--line); border-radius: var(--r-c); overflow: hidden; }
	.card.wide { grid-column: 1 / -1; }
	.card-h { display: flex; align-items: center; gap: 10px; padding: 14px 18px; border-bottom: 1px solid var(--line); }
	.card-h h2 { margin: 0; font: 600 var(--fs-3)/1.2 var(--font-ui); }
	.card-h .sub { font-size: var(--fs-2); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; min-width: 0; }
	.hic { width: 30px; height: 30px; border-radius: var(--r-b); display: grid; place-items: center; flex: none; background: var(--surface-3); color: var(--text-muted); }
	.hic.amber { background: color-mix(in srgb, var(--wait) 18%, transparent); color: var(--wait); }
	.hic.violet { background: color-mix(in srgb, var(--sea-discover) 18%, transparent); color: var(--sea-discover); }
	.more { margin-inline-start: auto; color: var(--accent-text); font: 500 var(--fs-2)/1 var(--font-ui); text-decoration: none; background: none; border: 0; cursor: pointer; padding: 4px 0; white-space: nowrap; }
	.more:hover { text-decoration: underline; }
	.empty { margin: 0; padding: 22px 18px; color: var(--text-muted); font-size: var(--fs-2); }
	.empty a { color: var(--accent-text); }

	.dot { display: inline-block; flex: none; width: 8px; height: 8px; border-radius: 50%; background: var(--ok); }
	.dot.amber { background: var(--wait); }
	.dot.red { background: var(--fail); }
	.dot.grey { background: var(--text-faint); }

	.drow { display: grid; grid-template-columns: minmax(120px, 170px) minmax(0, 1fr) 44px 56px minmax(96px, auto); align-items: center; gap: 14px; padding: 13px 18px; border-top: 1px solid var(--line); font-size: var(--fs-3); }
	.card-h + .drow { border-top: 0; }
	.dn { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.dn b { font-weight: 500; }
	.dn .muted { font-size: var(--fs-2); }
	.bar { display: block; height: 5px; border-radius: var(--r-s); background: var(--line-strong); overflow: hidden; }
	.bar i { display: block; height: 100%; background: var(--accent); border-radius: var(--r-s); }
	.bar i.warm { background: var(--wait); }
	.note { grid-column: span 2; font-size: var(--fs-2); }
	.pct, .tmp { font-size: var(--fs-2); font-variant-numeric: tabular-nums; }
	.state { display: inline-flex; align-items: center; gap: 7px; color: var(--ok); font-size: var(--fs-2); white-space: nowrap; }
	.state.amber { color: var(--wait); }
	.state.amber .dot { background: var(--wait); }
	.state.red { color: var(--fail); }
	.state.red .dot { background: var(--fail); }

	.arow, .jrow, .brow { display: flex; align-items: center; gap: 14px; padding: 12px 18px; border-top: 1px solid var(--line); font-size: var(--fs-3); }
	.card-h + .arow, .card-h + .jrow, .card-h + .brow { border-top: 0; }
	.an { flex: 0 0 180px; font-weight: 500; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.al2 { flex: 1; min-width: 0; font-size: var(--fs-2); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.jrow .grow, .brow .grow { display: flex; flex-direction: column; gap: 4px; }
	.jrow b, .brow b { font-weight: 500; }
	.jrow .muted, .brow .muted { font-size: var(--fs-2); }
	.ji { width: 36px; height: 36px; border-radius: var(--r-b); display: grid; place-items: center; flex: none; background: color-mix(in srgb, var(--ok) 14%, transparent); color: var(--ok); }
	.ji.amber { background: color-mix(in srgb, var(--wait) 16%, transparent); color: var(--wait); }
	.nx { flex: none; color: var(--text-muted); font-size: var(--fs-2); white-space: nowrap; }
	.brow { align-items: flex-start; }
	.brow .dot { margin-top: 7px; }

	@media (max-width: 1279px) { .tiles { grid-template-columns: repeat(3, minmax(0, 1fr)); } }
	@media (max-width: 1023px) { .grid { grid-template-columns: minmax(0, 1fr); } }
	@media (max-width: 599px) {
		.top h1 { font-size: var(--fs-5); }
		.top .sub { font-size: var(--fs-2); }
		.top > .btn:not(.icon) { display: none; }
		.tiles { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
		.tile b { font-size: var(--fs-3); }
		.al { flex-wrap: wrap; font-size: var(--fs-2); }
		.drow { grid-template-columns: minmax(0, 1fr) auto; row-gap: 6px; padding: 12px 14px; }
		.drow .bar, .drow .note { grid-column: 1 / -1; order: 3; }
		.drow .pct, .drow .tmp { display: none; }
		.arow { flex-wrap: wrap; padding: 12px 14px; row-gap: 4px; }
		.an { flex: 1 1 auto; }
		.al2 { order: 3; flex: 1 1 100%; padding-inline-start: 22px; white-space: normal; }
		.jrow, .brow { padding: 12px 14px; }
		.jrow { flex-wrap: wrap; }
		.nx { padding-inline-start: 50px; }
		.card-h { padding: 12px 14px; }
	}
</style>
