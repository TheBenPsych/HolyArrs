<!-- Harbor's Tower page (redesign 3, part 5; redrawn in redesign 4, batch 6):
     how Tower is in one sentence, what needs you, six readings (press one and
     its day opens in place), the drives as tanks, the apps with a Restart
     button, Tower's jobs (app updates only when Ben presses Update in
     Unraid), the black box, game servers from AMP and the nightly internet
     check. -->
<script lang="ts">
	import './harbor-tower.css';
	import HarborTitle from './HarborTitle.svelte';
	import HarborTanks from './HarborTanks.svelte';
	import Menu, { type MenuItem } from '#lib/ui/Menu.svelte';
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
	import { appButton, appLine, appsInOrder, dayTile, drivesLine, playersLine, sparkPath, tileScale, towerSay, towerSubtitle, type DayTile, type GamesAnswer, type SpeedView, type TowerPage } from './tower-page.ts';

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
	const apps = $derived(appsInOrder(data?.apps ?? []));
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
	const unraid = $derived(`http://${page.url.hostname}:8080/Main`);

	const menu = $derived<MenuItem[]>([
		{ label: 'Drop folders', icon: 'inbox', href: to('/tower?tab=drops') },
		{ label: 'Copies turned down', icon: 'shield', href: to('/library/turned-down') },
		{ label: 'Switch-over check', icon: 'refresh', href: to('/tower?tab=switchover') },
		{ label: 'Health checks', icon: 'gauge', href: to('/settings/health') }
	]);
	/** The chart opens right under the row of readings its reading is in: six, three or two to a row. */
	const at = $derived(tiles.findIndex((t) => t.id === open));
	const under = (cols: number) => (Math.floor(at / cols) + 1) * cols * 2 - 1;
</script>

<section class="tw" aria-label="Tower" data-testid="harbor-tower-page">
	<HarborTitle title={towerNow.answer || data ? towerSay(alerts, !!(towerNow.answer?.linked ?? data?.linked)) : 'Tower'} {sub}>
		{#snippet actions()}
			<a class="hb-btn" href={to('/settings/alerts')}><Icon name="bell" size={17} />Alerts</a>
			<div class="hb-menu dots"><Menu label="More about Tower" items={menu} width={240} /></div>
		{/snippet}
	</HarborTitle>

	{#each alerts as a (a.key)}
		<div class="hb-note {a.level === 'red' ? 'bad' : 'wait'}" data-testid="tower-alert">
			<Icon name={ALERT_ICON[a.kind] ?? 'alert'} size={18} />
			<span><b>{a.title}</b> {a.text}</span>
			{#if a.kind === 'drive' && a.key.startsWith('drive:failing:')}<a class="hb-btn" href="#failing">See what's on it</a>{:else if a.kind === 'drive'}<a class="hb-btn" href="#drives">See drives</a>{:else if a.do}<a class="hb-btn" href="#apps">See apps</a>{:else if a.button && a.href && a.href !== '/tower'}<a class="hb-btn" href={to(a.href)}>{a.button}</a>{/if}
		</div>
	{/each}

	{#if failed}<p class="hb-note wait"><Icon name="alert" size={18} /><span>Harbor could not read the Tower page: {failed}</span></p>{/if}
	{#if data && !data.linked}
		<p class="hb-note"><Icon name="info" size={18} /><span><b>Tower's readings are not shared with Harbor yet.</b> Run Glowfin's setup command on Tower once, then run Harbor's install command again. The page fills in after that.</span></p>
	{:else if data && !data.tower_file}
		<p class="hb-note"><Icon name="info" size={18} /><span><b>Drives and apps show up within the hour.</b> Tower picks up the newest Glowfin helper by itself, and then hands Harbor its drives, apps and jobs.</span></p>
	{/if}

	<div class="hb-deck tw-read reads" style:--n="6" style:--o6={under(6)} style:--o3={under(3)} style:--o2={under(2)} data-testid="tower-tiles">
		{#each tiles as tl, i (tl.id)}
			{@const sp = spark(tl.id)}
			<button type="button" class="r {tl.tone}" class:on={open === tl.id} style:order={i * 2} aria-expanded={open === tl.id} onclick={() => (open = open === tl.id ? null : (tl.id as DayTile))}>
				<span>{tl.label}</span>
				<b>{tl.value}</b>
				<svg viewBox="0 0 200 36" preserveAspectRatio="none" aria-hidden="true">
					{#if sp.line}<path d={sp.area} class="ar" /><path d={sp.line} class="ln" vector-effect="non-scaling-stroke" />{/if}
				</svg>
			</button>
		{/each}
		{#if open}<div class="chart">{#key open}<HarborTowerChart tile={open} name={tiles[at]?.label ?? ''} onclose={() => (open = null)} />{/key}</div>{/if}
	</div>

	<HarborFailingDrive />

	<section class="hb-deck" id="drives" data-testid="tower-drives">
		<div class="hb-dh">
			<h2>Drives</h2>
			{#if data?.drives.length}<p>{drivesLine(data.drives)}</p>{/if}
			<span class="sp"></span>
			<a class="hb-btn q" href={unraid} target="_blank" rel="noopener">Open Unraid</a>
		</div>
		{#if data?.drives.length}<HarborTanks drives={data.drives} />{:else}<p class="hb-empty">{data ? 'Tower has not shared its drives yet.' : 'Reading the drives…'}</p>{/if}
	</section>

	<div class="tw-two">
		<section class="hb-deck" id="apps" data-testid="tower-apps">
			<div class="hb-dh">
				<h2>Apps</h2>
				{#if apps.length}<p>{running} of {apps.length} running</p>{/if}
				<span class="sp"></span>
				{#if apps.length > 6}<button type="button" class="hb-btn q" onclick={() => (showAllApps = !showAllApps)}>{showAllApps ? 'Show fewer' : `Show all ${apps.length}`}</button>{/if}
			</div>
			{#each shownApps as a (a.name)}
				{@const act = appButton(a)}
				{@const careful = act === 'restart' && a.name.toLowerCase() === 'jellyfin' && !!watching}
				<div class="hb-row">
					<i class="tw-dot {a.tone}"></i>
					<div class="g"><b>{a.nice}</b><small class:bad={a.tone === 'red'}>{appLine(a, watching)}</small></div>
					{#if canAct && !a.asked}
						<button type="button" class="hb-btn q" class:sure={sure === a.name + act} disabled={busy === a.name} aria-label="{act === 'restart' ? 'Restart' : 'Start'} {a.nice}" onclick={() => appAction(a.name, act, careful)} data-testid="app-{act}">
							{sure === a.name + act ? `${watching} watching. Restart?` : act === 'restart' ? 'Restart' : 'Start'}
						</button>
					{/if}
				</div>
			{:else}
				<p class="hb-empty">{data ? 'Tower has not shared its apps yet.' : 'Reading the apps…'}</p>
			{/each}
		</section>

		<div class="tw-col">
			<section class="hb-deck" data-testid="tower-jobs">
				<div class="hb-dh"><h2>What Tower does by itself</h2></div>
				{#if backup}
					<div class="hb-row">
						<i class="tw-dot {backup.tone}"></i>
						<div class="g"><b>Harbor's backup</b><small class:bad={backup.tone === 'fail'}>{backup.note || (backup.last ? `Went fine, ${backup.last.toLowerCase()}` : 'Not run yet')}</small></div>
						<span class="nx">{backup.next}</span>
					</div>
				{/if}
				{#each data?.jobs ?? [] as j (j.key)}
					<div class="hb-row">
						<i class="tw-dot {j.tone}"></i>
						<div class="g"><b>{j.name}</b><small>{j.line}</small></div>
						<span class="nx">{j.next}</span>
					</div>
				{/each}
				<div class="hb-row" data-testid="tower-speed">
					<i class="tw-dot {data?.speed?.slow ? 'amber' : ''}"></i>
					<div class="g"><b>Internet speed check</b><small>{data?.speed?.words ?? 'Every night at 4:30 AM. The first one runs tonight.'}</small></div>
					{#if canAct}<button type="button" class="hb-btn q" disabled={speedBusy} onclick={checkSpeed}>{speedBusy ? 'Checking…' : 'Check now'}</button>{:else}<span class="nx">{data?.speed?.next ?? 'Tonight 4:30 AM'}</span>{/if}
				</div>
			</section>

			<section class="hb-deck" data-testid="tower-box">
				<div class="hb-dh"><h2>Black box</h2><span class="sp"></span><a class="hb-btn q" href={to('/settings/health')}>All records</a></div>
				{#each data?.box ?? [] as b, i (i)}
					<div class="hb-row"><i class="tw-dot {b.tone}"></i><div class="g"><b>{b.title}</b><small>{b.text}</small></div></div>
				{:else}
					<p class="hb-empty">{data ? 'Nothing written down yet.' : 'Reading the black box…'}</p>
				{/each}
			</section>

			<section class="hb-deck" data-testid="tower-games">
				<div class="hb-dh">
					<h2>Game servers</h2>
					{#if games?.set_up && games.games.length}<p>{games.games.filter((g) => g.running).length} running</p>{/if}
					<span class="sp"></span>
					{#if games?.link}<a class="hb-btn q" href={games.link} target="_blank" rel="noopener">Open AMP</a>{:else}<a class="hb-btn q" href={to('/settings/connections#amp')}>Set up AMP</a>{/if}
				</div>
				{#if !games}
					<p class="hb-empty">Asking AMP…</p>
				{:else if !games.set_up}
					<p class="hb-empty">Game servers run in AMP. Give Harbor its own AMP account and they show up here with their players and a Start or Stop button.</p>
				{:else if games.problem}
					<p class="hb-empty">Harbor could not read AMP: {games.problem}. <a href={to('/settings/connections#amp')}>Check Harbor's AMP sign-in</a>.</p>
				{:else}
					{#each games.games as g (g.id)}
						{@const act = g.running ? 'stop' : 'start'}
						<div class="hb-row">
							<i class="tw-dot {g.tone}"></i>
							<div class="g"><b>{g.name}</b><small>{[playersLine(g), g.game].filter(Boolean).join(', ')}</small></div>
							{#if canAct}<button type="button" class="hb-btn q" class:sure={sure === g.id + act} disabled={busy === g.id} aria-label="{g.running ? 'Stop' : 'Start'} {g.name}" onclick={() => gameAction(g.id, g.name, act)}>{sure === g.id + act ? (g.players ? `${g.players} playing. Stop?` : 'Stop it?') : g.running ? 'Stop' : 'Start'}</button>{/if}
						</div>
					{:else}
						<p class="hb-empty">AMP has no game servers yet.</p>
					{/each}
				{/if}
			</section>
		</div>
	</div>
</section>

<style>
	.reads .r { cursor: pointer; }
	.reads .r:hover, .reads .r.on { background: var(--surface-2); }
	.reads .r:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
	.reads svg { display: block; width: 100%; height: 30px; margin-top: 8px; }
	.ln { fill: none; stroke: var(--accent); stroke-width: 1.75; stroke-linejoin: round; }
	.ar { fill: var(--accent-soft); }
	.amber .ln { stroke: var(--wait); }
	.amber .ar { fill: var(--wait-soft); }
	.red .ln { stroke: var(--fail); }
	.red .ar { fill: var(--fail-soft); }
	.chart { grid-column: 1 / -1; order: var(--o6); min-width: 0; border-top: 1px solid var(--line); }
	.nx { flex: none; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.sure { color: var(--fail-text) !important; }
	.hb-empty a { color: var(--accent-text); }
	@media (max-width: 1279px) and (min-width: 768px) {
		.reads { grid-template-columns: repeat(3, minmax(0, 1fr)); }
		.reads .r:nth-child(n + 4) { border-top: 1px solid var(--line); }
		.reads .r:nth-child(4)::before { display: none; }
		.chart { order: var(--o3); }
	}
	@media (max-width: 767px) {
		.chart { order: var(--o2); }
		.hb-note { flex-wrap: wrap; }
		.hb-note > span { flex-basis: calc(100% - 40px); }
		.hb-note .hb-btn { flex: 1 1 100%; }
	}
</style>
