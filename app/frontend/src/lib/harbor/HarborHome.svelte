<!-- Harbor's Home (redesign 3, part 1; batch 2 approved by Ben 2026-11-30).
     From the top: the Tower line (only problems, worst first, up to 3 lines,
     then "+N more" opens a drawer split into Needs you now and Can wait),
     six Tower tiles that turn amber or red by themselves, the greeting, then
     two columns: Getting started (first days), Needs you, Coming in on the
     left; the Monday Tower report, Arrived today (with who asked) and This
     week on the right. Replaces HolyArrs's Home (routes/(home)/+page.svelte
     keeps its own rows hidden). -->
<script lang="ts">
	import { everyWhileVisible } from './while-visible.ts';
	import HarborFollowNews from './HarborFollowNews.svelte';
	import { onMount } from 'svelte';
	import Icon, { type IconName } from '#lib/ui/Icon.svelte';
	import { api } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { sized } from '#lib/core/tmdb-image.ts';
	import type { AlertView, CalendarEntry, LibraryFolder } from '#lib/core/types.ts';
	import { subtitleNeeds, type Stats as SubStats } from './subtitles.ts';
	import { createBoardData } from './board-data.svelte.ts';
	import { etaWords, sameDay, type BoardCard } from './board.ts';
	import { ago, clock, greetWord } from './today.ts';
	import { towerNow, refreshTowerNow, type TowerAlert } from './tower-now.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { ALERT_LINES, alertsShown, doneBy, dropHidden, mondayKey, tileOf, towerWords, weekRows, type Hidden } from './home.ts';
	import { homeTiles, loadTiles } from './home-tiles.svelte.ts';
	import { newSeasonWords, type NewSeason } from './new-seasons.ts';

	const data = createBoardData();
	const owner = $derived(session.s.role === 'owner');

	let calendar = $state<CalendarEntry[]>([]);
	let freeBytes = $state<number | null>(null);
	let watching = $state<number | null>(null);
	let speed = $state<number | null>(null);
	let now = $state(new Date());

	// ---------- Saved on this device ----------
	const HIDE_KEY = 'harbor.home.hidden';
	const START_KEY = 'harbor.home.started';
	const REPORT_KEY = 'harbor.home.report';
	function readStore<T>(key: string, fallback: T): T {
		try {
			const v = localStorage.getItem(key);
			return v ? (JSON.parse(v) as T) : fallback;
		} catch {
			return fallback;
		}
	}
	function writeStore(key: string, v: unknown) {
		try {
			localStorage.setItem(key, JSON.stringify(v));
		} catch {
			// Private windows: it lasts this visit.
		}
	}
	let hidden = $state<Hidden>({});
	const tileIds = $derived(homeTiles.ids);
	let started = $state<{ hidden?: boolean; rulesChecked?: boolean }>({});
	let reportRead = $state('');

	// ---------- Loading ----------
	const ymd = (d: Date) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
	async function loadSide() {
		const start = new Date();
		const end = new Date(start.getTime() + 7 * 86_400_000);
		const [c, f] = await Promise.all([
			api.get<{ dates: CalendarEntry[] | null }>(`/calendar?from=${ymd(start)}&to=${ymd(end)}`).catch(() => null),
			data.manager ? api.get<{ library_folders: LibraryFolder[] }>('/library-folders').catch(() => null) : Promise.resolve(null)
		]);
		calendar = c?.dates ?? [];
		// Folders on one disk report the same free space, so the largest is the honest number.
		const frees = (f?.library_folders ?? []).map((x) => x.free_space).filter((n) => n > 0);
		freeBytes = frees.length ? Math.max(...frees) : null;
		if (owner) void loadStart(f?.library_folders?.length ?? 0);
	}
	async function loadLive() {
		now = new Date();
		if (!data.manager) return;
		const [w, p] = await Promise.all([
			api.get<{ watching: unknown[] | null }>('/media-servers/watching').catch(() => null),
			tileIds.includes('speed') ? api.get<{ down_bps: number }>('/harbor/tower/pulse').catch(() => null) : Promise.resolve(null)
		]);
		watching = w ? (w.watching?.length ?? 0) : null;
		speed = p ? p.down_bps : null;
	}

	// ---------- Getting started (the owner's first days) ----------
	interface Step { done: boolean; name: string; line: string; href: string; button: string }
	let steps = $state<Step[] | null>(null);
	async function loadStart(folders: number) {
		const [ms, st, dl, pr, al] = await Promise.all([
			api.get<{ media_servers: { kind: string }[] }>('/media-servers').catch(() => null),
			api.get<{ kinds: { kind: string; titles: number }[] }>('/library/stats').catch(() => null),
			api.get<{ downloaders: { name: string }[] }>('/downloaders').catch(() => null),
			api.get<{ pick_rules: { name: string }[] }>('/pick-rules').catch(() => null),
			api.get<{ alerts: AlertView[] }>('/alerts').catch(() => null)
		]);
		const servers = ms?.media_servers ?? [];
		const titles = (st?.kinds ?? []).reduce((n, k) => n + k.titles, 0);
		const dls = dl?.downloaders ?? [];
		const rules = pr?.pick_rules ?? [];
		const phone = (al?.alerts ?? []).some((a) => a.enabled && a.moments.includes('health' as never));
		steps = [
			{ done: servers.length > 0, name: 'Sign in with Jellyfin', line: servers.length ? `Linked to ${servers.length === 1 ? 'your media server' : `${servers.length} media servers`}` : 'Link Jellyfin so Harbor knows what is already watched', href: '/settings/media-servers', button: 'Set up' },
			{ done: folders > 0, name: 'Media folders', line: folders ? `${folders} ${folders === 1 ? 'folder' : 'folders'} found` : 'Tell Harbor where Movies, Shows and Music live', href: '/settings/library-folders', button: 'Set up' },
			{ done: titles > 0, name: 'Bring over Sonarr, Radarr, Seerr...', line: titles ? `${titles.toLocaleString()} titles brought over` : 'Read the old apps so nothing has to be typed again', href: '/settings/move', button: 'Start' },
			{ done: dls.length > 0, name: 'Download app', line: dls.length ? `${dls.map((d) => d.name).join(', ')} connected` : 'Connect qBittorrent so Harbor can download', href: '/settings/downloaders', button: 'Set up' },
			{ done: !!started.rulesChecked, name: 'Quality rules', line: rules.length ? `Check the ${rules.length} ${rules.length === 1 ? 'rule' : 'rules'} that came over` : 'Pick what a good copy looks like', href: '/settings/pick-rules', button: 'Check' },
			{ done: phone, name: 'Phone alerts', line: phone ? 'Tower problems reach your phone' : 'Install ntfy, then add it in Alerts with Health ticked', href: '/settings/alerts', button: 'Set up' }
		];
	}
	const stepsDone = $derived(steps ? steps.filter((s) => s.done).length : 0);
	const showStart = $derived(owner && !!steps && !started.hidden && stepsDone < steps.length);
	function checkRules() {
		started = { ...started, rulesChecked: true };
		writeStore(START_KEY, started);
	}
	function hideStart() {
		started = { ...started, hidden: true };
		writeStore(START_KEY, started);
	}

	// ---------- Monday Tower report ----------
	let report = $state<{ arrived: number; hottest: number | null; restarts: number; crashes: number } | null>(null);
	const monday = $derived(mondayKey(now));
	const showReport = $derived(data.manager && !!monday && reportRead !== monday && !!report);
	function readReport() {
		reportRead = monday ?? '';
		writeStore(REPORT_KEY, reportRead);
	}

	onMount(() => {
		hidden = dropHidden(readStore<Hidden>(HIDE_KEY, {}), Date.now());
		void loadTiles().then(() => void loadLive());
		if (data.manager) void loadSeasons();
		started = readStore(START_KEY, {});
		reportRead = readStore(REPORT_KEY, '');
		void data.load();
		void loadSide();
		void loadLive();
		if (data.manager) void refreshTowerNow();
		// Subtitle problems (Ben 2026-11-30): arrivals of today with no subtitles, and Glowfin reports.
		if (data.manager) void api.get<{ stats: SubStats }>('/harbor/subtitles?tab=summary').then((r) => (subs = r.stats)).catch(() => {});
		if (data.manager && mondayKey(new Date())) void api.get<NonNullable<typeof report>>('/harbor/home/report').then((r) => (report = r)).catch(() => {});
		const a = everyWhileVisible(60_000, () => void data.load());
		const b = everyWhileVisible(300_000, () => void loadSide());
		const c = everyWhileVisible(20_000, () => void loadLive());
		return () => {
			a();
			b();
			c();
		};
	});

	// ---------- The Tower line ----------
	const tower = $derived(towerNow.answer);
	const shown = $derived(tower ? alertsShown(tower.alerts, hidden, now.getTime()) : []);
	const lines = $derived(shown.slice(0, ALERT_LINES));
	const extra = $derived(shown.length - lines.length);
	const status = $derived(towerWords(shown, tower?.up_since ?? null, now));
	let drawer = $state(false);
	function hideDay(a: TowerAlert) {
		hidden = { ...hidden, [a.key]: Date.now() + 86_400_000 };
		writeStore(HIDE_KEY, hidden);
	}
	const ALERT_ICON: Record<string, IconName> = {
		power: 'plug', vpn: 'shield', heat: 'alert', memory: 'grid', drive: 'archive', crash: 'refresh', space: 'folder',
		app: 'play', outside: 'globe', backup: 'archive', update: 'download', link: 'search'
	};

	// ---------- Tiles ----------
	const way = $derived<BoardCard[]>(
		data.cards.filter((c) => c.lane === 'looking' || c.lane === 'coming' || c.lane === 'inspection').sort((a, b) => (a.eta ?? 1e12) - (b.eta ?? 1e12))
	);
	const asks = $derived<BoardCard[]>(data.approver ? data.cards.filter((c) => c.lane === 'asked' && !c.trouble && c.askId != null) : []);
	const trouble = $derived<BoardCard[]>(data.manager ? data.cards.filter((c) => c.trouble) : []);
	let subs = $state<SubStats | null>(null);
	const subLines = $derived(subtitleNeeds(subs));
	const tiles = $derived(tileIds.map((id) => tileOf(id, { tower, watching, freeBytes, speedBps: speed, coming: data.loaded ? way.length : null, waiting: data.loaded ? asks.length : null })));

	// ---------- A button on an alert that asks Tower (Start or Restart a stopped app) ----------
	let doing = $state(new Set<string>());
	async function doAlert(a: TowerAlert) {
		if (!a.do || doing.has(a.key)) return;
		doing = new Set([...doing, a.key]);
		try {
			await api.post(a.do, {});
			toasts.push('Asked Tower', 'ok', { body: 'Tower does it within a minute.' });
			void refreshTowerNow();
		} catch (e) {
			toasts.push('Tower could not be asked', 'fail', { body: e instanceof Error ? e.message : String(e) });
		} finally {
			doing = new Set([...doing].filter((k) => k !== a.key));
		}
	}

	// ---------- New seasons Harbor added for you (with Undo) ----------
	const SEASONS_KEY = 'harbor.home.seasons-seen';
	let seasons = $state<NewSeason[]>([]);
	let seasonsSeen = $state<string[]>([]);
	let undoing = $state(new Set<string>());
	const seasonKey = (s: NewSeason) => `${s.title_id}:${s.season}`;
	const newSeasons = $derived(seasons.filter((s) => !seasonsSeen.includes(seasonKey(s))));
	async function loadSeasons() {
		seasonsSeen = readStore<string[]>(SEASONS_KEY, []);
		try {
			seasons = (await api.get<{ seasons: NewSeason[] }>('/harbor/home/new-seasons')).seasons ?? [];
		} catch {
			seasons = [];
		}
	}
	function seasonsOk() {
		seasonsSeen = [...new Set([...seasonsSeen, ...seasons.map(seasonKey)])].slice(-200);
		writeStore(SEASONS_KEY, seasonsSeen);
	}
	async function undoSeason(s: NewSeason) {
		const k = seasonKey(s);
		undoing = new Set([...undoing, k]);
		try {
			await api.put(`/titles/${s.title_id}/seasons/${s.season}`, { keep_up_to_date: false });
			seasons = seasons.filter((x) => seasonKey(x) !== k);
			toasts.push(`Harbor stopped getting ${s.name} season ${s.season}`, 'ok', {
				action: { label: 'Get it after all', run: () => void api.put(`/titles/${s.title_id}/seasons/${s.season}`, { keep_up_to_date: true }).then(() => loadSeasons()) }
			});
		} catch (e) {
			toasts.push(`Could not undo ${s.name} season ${s.season}`, 'fail', { body: e instanceof Error ? e.message : String(e) });
		} finally {
			undoing = new Set([...undoing].filter((x) => x !== k));
		}
	}

	// ---------- The cards ----------
	const landed = $derived<BoardCard[]>(data.cards.filter((c) => c.lane === 'landed' && c.at && sameDay(new Date(c.at), data.now)).sort((a, b) => Date.parse(b.at!) - Date.parse(a.at!)));
	const week = $derived(weekRows(calendar, now, 4));
	const finish = $derived(doneBy(way.map((c) => c.eta ?? 0), now));
	const vpnDown = $derived(shown.some((a) => a.kind === 'vpn'));
	const name = $derived(session.s.name ? session.s.name.charAt(0).toUpperCase() + session.s.name.slice(1) : '');
	const dateLine = $derived(now.toLocaleDateString('en-US', { weekday: 'long', month: 'long', day: 'numeric' }));
	const summary = $derived([way.length ? `${way.length} coming in` : '', landed.length ? `${landed.length} arrived today` : ''].filter(Boolean).join(' · '));
	const KIND_CLASS: Record<string, string> = { movie: 'movies', show: 'shows', music: 'music' };
	const KIND_LABEL: Record<string, string> = { movie: 'Movie', show: 'Show', music: 'Music' };
	let approvingAll = $state(false);
	async function approveAll() {
		approvingAll = true;
		for (const c of asks) if (c.askId != null) await data.answer(c.askId, true);
		approvingAll = false;
	}
</script>

{#snippet poster(src: string | undefined, w: number)}
	<span class="po" style:width="{w}px" style:height="{Math.round(w * 1.5)}px">{#if src}<img src={sized(src, 'poster', w * 2)} alt="" loading="lazy" decoding="async" />{/if}</span>
{/snippet}

{#snippet kind(k: string)}<span class="kind" style:--c="var(--sea-{KIND_CLASS[k] ?? 'movies'})">{KIND_LABEL[k] ?? 'Movie'}</span>{/snippet}

{#snippet head(label: string, icon: IconName, place: string, href: string, link: string, extra?: string)}
	<div class="card-h">
		<span class="hic" style:--c="var(--sea-{place})"><Icon name={icon} size={15} /></span>
		<h2>{label}</h2>
		{#if extra}<span class="muted sub">{extra}</span>{/if}
		<a class="more" href={to(href)}>{link}</a>
	</div>
{/snippet}

<section class="harbor-home" aria-label="Home" data-testid="harbor-home">
	{#if data.manager}
		<div class="tw" data-testid="home-tower">
			<div class="twh">
				<b>Tower</b>
				{#if tower}
					<span class="st {status.tone}">{#if status.tone === 'ok'}<i class="dot"></i>{/if}{status.text}</span>
				{:else if towerNow.loaded}
					<span class="muted">Tower's readings are not shared with Harbor yet</span>
				{/if}
				<a class="more" href={to('/tower')}>Open Tower ›</a>
			</div>
			{#each lines as a (a.key)}
				<div class="al {a.level === 'red' ? 'r' : 'a'}" data-testid="home-alert">
					<span class="ai"><Icon name={ALERT_ICON[a.kind] ?? 'alert'} size={16} /></span>
					<p><b>{a.title}</b> <span class="muted">{a.text}</span></p>
					{#if a.button && a.do}<button type="button" class="btn sm" disabled={doing.has(a.key)} onclick={() => doAlert(a)}>{a.button}</button>{:else if a.button && a.href}<a class="btn sm" href={to(a.href)}>{a.button}</a>{/if}
				</div>
			{/each}
			{#if extra > 0}
				<button type="button" class="morebtn" onclick={() => (drawer = true)} aria-haspopup="dialog" data-testid="home-alert-more">+{extra} more <Icon name="chevronDown" size={14} /></button>
			{/if}
			<div class="tiles" data-testid="home-tiles">
				{#each tiles as tl (tl.id)}
					<a class="tile {tl.tone}" href={to(`/tower?tile=${tl.id}`)} title="See the last 24 hours on the Tower page">
						<Icon name={tl.icon as IconName} size={18} />
						<span><small>{tl.label}</small><b>{tl.value}</b></span>
					</a>
				{/each}
			</div>
			{#if session.can('settings')}<a class="choose" href={to('/settings/appearance#home-tiles')}>Choose tiles in Settings</a>{/if}
		</div>
	{/if}

	<header class="hello">
		<div>
			<p class="muted date">{dateLine}</p>
			<h1 data-testid="harbor-greeting">{greetWord(now)}{name ? `, ${name}` : ''}</h1>
		</div>
		<span class="muted">{showStart ? 'Welcome to Harbor' : summary}</span>
	</header>

	<div class="cols">
		<div class="col">
			{#if showStart && steps}
				<div class="hc" data-testid="home-start">
					<div class="card-h">
						<span class="hic" style:--c="var(--sea-home)"><Icon name="sparkle" size={15} /></span>
						<h2>Getting started</h2><span class="muted sub">{stepsDone} of {steps.length} done</span>
						<button type="button" class="more" onclick={hideStart}>Hide</button>
					</div>
					<div class="prog"><i style:width="{(stepsDone / steps.length) * 100}%"></i></div>
					{#each steps as s, i (s.name)}
						<div class="gs" class:done={s.done}>
							<span class="n">{#if s.done}<Icon name="check" size={14} />{:else}{i + 1}{/if}</span>
							<div class="grow"><b>{s.name}</b><span class="muted">{s.line}</span></div>
							{#if !s.done}<a class="btn sm primary" href={to(s.href)} onclick={() => { if (s.name === 'Quality rules') checkRules(); }}>{s.button}</a>{/if}
						</div>
					{/each}
				</div>
			{/if}

			{#if data.approver || data.manager}
				<div class="hc" data-testid="home-needs">
					<div class="card-h">
						<span class="hic" style:--c="var(--sea-requests)"><Icon name="requests" size={15} /></span>
						<h2>Needs you</h2>
						{#if asks.length + trouble.length + subLines.length}<em class="count">{asks.length + trouble.length + subLines.length}</em>{/if}
						{#if asks.length > 1}<button type="button" class="btn sm ghost approve-all" disabled={approvingAll} onclick={approveAll} title="Approves every request here; problems stay">Approve all</button>{/if}
						<a class="more" href={to('/requests')}>All requests</a>
					</div>
					{#each asks as c (c.key)}
						<div class="nrow">
							<a href={to(c.href)} class="nlink">{@render poster(c.poster, 40)}</a>
							<div class="grow"><a href={to(c.href)} class="nm">{c.name}</a><span class="muted line">{@render kind(c.kind)}<span>{[c.line, c.who ? `${c.who} asked ${ago(c.at, now)}` : ''].filter(Boolean).join(' · ')}</span></span></div>
							<button type="button" class="btn sm ghost" onclick={() => data.answer(c.askId!, false)}>No</button>
							<button type="button" class="btn sm primary" onclick={() => data.answer(c.askId!, true)}><Icon name="check" size={14} />Approve</button>
						</div>
					{/each}
					{#each trouble as c (c.key)}
						<div class="nrow">
							<a href={to(c.href)} class="nlink">{@render poster(c.poster, 40)}</a>
							<div class="grow"><a class="nm" href={to('/downloads?show=problems')}>{c.name} <span class="pill r"><i class="dot"></i>Problem</span></a><span class="muted">{c.trouble}</span></div>
							<a class="btn sm" href={to(c.href)}>Choose a copy</a>
						</div>
					{/each}
					{#each subLines as l (l.key)}
						<div class="nrow" data-testid="home-subtitles">
							<span class="nlink subs-ic" aria-hidden="true"><Icon name="subtitle" size={18} /></span>
							<div class="grow"><span class="nm">{l.title}</span><span class="muted">{l.text}</span></div>
							<a class="btn sm" href={to('/subtitles')}>Open Subtitles</a>
						</div>
					{/each}
					{#if data.loaded && !asks.length && !trouble.length && !subLines.length}<p class="empty">Nothing needs you. New requests and download problems show up here.</p>{/if}
				</div>
			{/if}

			{#if data.manager || way.length}
				<div class="hc" data-testid="home-coming">
					{@render head('Coming in', 'download', 'downloads', '/downloads', 'Downloads', vpnDown ? 'paused, the download app is not answering' : finish)}
					{#each way.slice(0, 5) as c (c.key)}
						<a class="crow" href={to(c.href)}>
							{@render poster(c.poster, 30)}
							<div class="grow">
								<span class="ctl"><b>{c.name}</b><span class="muted">{c.line}</span>{@render kind(c.kind)}<span class="muted right">{vpnDown ? 'Paused' : c.eta ? `${etaWords(c.eta)} left` : c.lane === 'looking' ? 'Looking for a copy' : c.lane === 'inspection' ? 'Checking it' : ''}</span></span>
								<span class="bar" style:--c="var(--sea-{KIND_CLASS[c.kind] ?? 'movies'})"><i style:width="{Math.round((c.progress ?? 0) * 100)}%"></i></span>
							</div>
						</a>
					{/each}
					{#if way.length > 5}<a class="morerows" href={to('/downloads')}>+{way.length - 5} more coming in</a>{/if}
					{#if data.loaded && !way.length}<p class="empty">Nothing is downloading right now.</p>{/if}
				</div>
			{/if}
		</div>

		<div class="col side">
			{#if showReport && report}
				<div class="hc" data-testid="home-report">
					<div class="card-h">
						<span class="hic" style:--c="var(--sea-tower)"><Icon name="tools" size={15} /></span>
						<h2>Last week on Tower</h2>
						<button type="button" class="more" onclick={readReport}>Got it</button>
					</div>
					<ul class="rep">
						<li><b>{report.arrived}</b> new {report.arrived === 1 ? 'file' : 'files'} arrived</li>
						<li><b>{freeBytes != null ? tileOf('space', { tower, watching, freeBytes, speedBps: null, coming: null, waiting: null }).value : '–'}</b> space now</li>
						{#if report.hottest != null}<li>Hottest: processor <b>{report.hottest}°C</b></li>{/if}
						<li><b>{report.restarts}</b> {report.restarts === 1 ? 'restart' : 'restarts'}{report.crashes ? `, ${report.crashes} without shutting down` : ''}</li>
					</ul>
				</div>
			{/if}

			{#if newSeasons.length}
				<div class="hc" data-testid="home-new-seasons">
					<div class="card-h">
						<span class="hic" style:--c="var(--sea-shows)"><Icon name="tv" size={15} /></span>
						<h2>New seasons Harbor added for you</h2>
						<button type="button" class="more" onclick={seasonsOk}>Got it</button>
					</div>
					{#each newSeasons.slice(0, 6) as ns (seasonKey(ns))}
						<div class="lrow">
							<a href={to(`/library/${ns.title_id}`)} class="nlink">{@render poster(ns.art, 30)}</a>
							<div class="grow"><a class="nm" href={to(`/library/${ns.title_id}`)}><b>{ns.name}</b></a><span class="muted">{newSeasonWords(ns, now)}</span></div>
							<button type="button" class="btn sm ghost" disabled={undoing.has(seasonKey(ns))} onclick={() => undoSeason(ns)} title="Harbor stops getting this season">Undo</button>
						</div>
					{/each}
					{#if newSeasons.length > 6}<p class="empty">And {newSeasons.length - 6} more. Each show's page has its seasons.</p>{/if}
				</div>
			{/if}

			<div class="hc" data-testid="home-arrived">
				{@render head('Arrived today', 'check', 'home', '/downloads/history', 'History')}
				{#each landed.slice(0, 6) as c (c.key)}
					<a class="lrow" href={to(c.href)}>
						{@render poster(c.poster, 30)}
						<div class="grow"><b>{c.name}</b><span class="muted line">{@render kind(c.kind)}<span>{[c.line, c.who ? `${c.who} asked` : ''].filter(Boolean).join(' · ')}</span></span></div>
						<span class="muted">{c.at ? clock(new Date(c.at)) : ''}</span>
					</a>
				{/each}
				{#if data.loaded && !landed.length}<p class="empty">Nothing yet. New things show up here as they arrive.</p>{/if}
			</div>

			<div class="hc" data-testid="home-week">
				{@render head('This week', 'calendar', 'calendar', '/calendar', 'Calendar')}
				{#each week as w (w.key)}
					<a class="urow" href={to(w.href)}><span class="day">{w.day}</span><div class="grow"><b>{w.name}</b><span class="muted">{w.what}</span></div></a>
				{/each}
				{#if !week.length}<p class="empty">Nothing new comes out in the next 7 days.</p>{/if}
			</div>
			{#if data.manager}<HarborFollowNews />{/if}
		</div>
	</div>
</section>

{#if drawer && tower}
	<button type="button" class="shade" aria-label="Close" onclick={() => (drawer = false)}></button>
	<div class="drawer" role="dialog" aria-modal="true" aria-label="{shown.length} things need a look" data-testid="home-drawer">
		<div class="dh">
			<span class="ai r"><Icon name="alert" size={16} /></span>
			<h2>{shown.length} things need a look</h2>
			<button type="button" class="x" aria-label="Close" onclick={() => (drawer = false)}><Icon name="x" size={18} /></button>
		</div>
		<div class="dl">
			{#each [{ label: 'Needs you now', items: shown.filter((a) => a.level === 'red') }, { label: 'Can wait', items: shown.filter((a) => a.level !== 'red') }] as grp (grp.label)}
				{#if grp.items.length}
					<h3 class="dg">{grp.label}</h3>
					{#each grp.items as a (a.key)}
						<div class="di {a.level === 'red' ? 'r' : 'a'}">
							<span class="ai"><Icon name={ALERT_ICON[a.kind] ?? 'alert'} size={16} /></span>
							<div>
								<b>{a.title.replace(/\.$/, '')}</b>
								<p class="muted">{a.text}</p>
								<div class="acts">
									{#if a.button && a.do}<button type="button" class="btn sm" disabled={doing.has(a.key)} onclick={() => doAlert(a)}>{a.button}</button>{:else if a.button && a.href}<a class="btn sm" href={to(a.href)} onclick={() => (drawer = false)}>{a.button}</a>{/if}
									{#if a.level !== 'red'}<button type="button" class="btn sm" onclick={() => hideDay(a)}>Hide for a day</button>{/if}
								</div>
							</div>
						</div>
					{/each}
				{/if}
			{/each}
		</div>
	</div>
{/if}

<svelte:window onkeydown={(e) => { if (e.key === 'Escape' && drawer) drawer = false; }} />


<style>
	.harbor-home { display: flex; flex-direction: column; gap: 14px; }
	.muted { color: var(--text-muted); }
	.grow { flex: 1; min-width: 0; }
	.dot { display: inline-block; width: 8px; height: 8px; border-radius: 50%; background: currentColor; }

	/* Buttons (plain, calm). */
	.btn { display: inline-flex; align-items: center; gap: 6px; height: 34px; padding: 0 14px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: var(--surface-2); color: var(--text); font: 500 var(--fs-2)/1 var(--font-ui); text-decoration: none; white-space: nowrap; cursor: pointer; flex: none; }
	.btn:hover:not(:disabled) { background: var(--surface-3); }
	.btn:disabled { opacity: 0.5; cursor: default; }
	.btn.sm { height: 32px; padding: 0 12px; }
	.btn.primary { background: var(--accent-fill); border-color: transparent; color: var(--accent-ink, #04201d); }
	.btn.primary:hover:not(:disabled) { background: var(--accent-fill-hover); }
	.btn.ghost { background: transparent; border-color: transparent; color: var(--text-muted); }
	.btn.ghost:hover:not(:disabled) { color: var(--text); background: var(--surface-2); }
	.btn:focus-visible, .more:focus-visible, .tile:focus-visible, .morebtn:focus-visible, .choose:focus-visible { outline: none; box-shadow: var(--focus-ring); }

	/* The Tower line. */
	.tw { display: flex; flex-direction: column; gap: 10px; }
	.twh { display: flex; align-items: center; gap: 12px; font-size: var(--fs-2); flex-wrap: wrap; }
	.twh b { font: 600 var(--fs-2)/1 var(--font-ui); letter-spacing: 0.08em; text-transform: uppercase; color: var(--text-faint); }
	.st { display: inline-flex; align-items: center; gap: 7px; }
	.st.ok { color: var(--ok); }
	.st.bad { color: var(--fail); }
	.more { margin-inline-start: auto; color: var(--accent-text); font: 500 var(--fs-2)/1 var(--font-ui); text-decoration: none; background: none; border: 0; cursor: pointer; padding: 4px 0; }
	.more:hover { text-decoration: underline; }
	.al { display: flex; align-items: center; gap: 12px; padding: 9px 12px 9px 14px; border-radius: var(--r-b); border: 1px solid; font-size: var(--fs-2); }
	.al p { flex: 1; min-width: 0; margin: 0; }
	.al b { font-weight: 600; }
	.ai { width: 30px; height: 30px; border-radius: var(--r-b); display: grid; place-items: center; flex: none; }
	.al.r, .di.r { background: color-mix(in srgb, var(--fail) 12%, var(--surface-1)); border-color: color-mix(in srgb, var(--fail) 42%, transparent); }
	.al.r .ai, .di.r .ai, .ai.r { background: color-mix(in srgb, var(--fail) 22%, transparent); color: var(--fail); }
	.al.a, .di.a { background: color-mix(in srgb, var(--wait) 9%, var(--surface-1)); border-color: color-mix(in srgb, var(--wait) 36%, transparent); }
	.al.a .ai, .di.a .ai { background: color-mix(in srgb, var(--wait) 20%, transparent); color: var(--wait); }
	.morebtn { align-self: flex-start; display: inline-flex; align-items: center; gap: 6px; padding: 4px 2px; background: none; border: 0; color: var(--text); font: 500 var(--fs-2)/1 var(--font-ui); cursor: pointer; border-radius: var(--r-s); }

	.tiles { display: grid; grid-template-columns: repeat(6, minmax(0, 1fr)); gap: 10px; }
	.tile { display: flex; align-items: center; gap: 10px; padding: 10px 12px; border-radius: var(--r-b); background: var(--surface-1); border: 1px solid var(--line); color: var(--text); text-decoration: none; min-width: 0; }
	.tile:hover { background: var(--surface-2); }
	.tile :global(.icon) { color: var(--ok); flex: none; }
	.tile.live :global(.icon) { color: var(--sea-home); }
	.tile span { min-width: 0; }
	.tile small { display: block; font-size: var(--fs-1); color: var(--text-muted); }
	.tile b { display: block; font: 600 var(--fs-3)/1.3 var(--font-ui); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.tile.amber { border-color: color-mix(in srgb, var(--wait) 45%, transparent); background: color-mix(in srgb, var(--wait) 8%, var(--surface-1)); }
	.tile.amber b, .tile.amber :global(.icon) { color: var(--wait); }
	.tile.red { border-color: color-mix(in srgb, var(--fail) 50%, transparent); background: color-mix(in srgb, var(--fail) 10%, var(--surface-1)); }
	.tile.red b, .tile.red :global(.icon) { color: var(--fail); }
	.choose { align-self: flex-end; margin-top: -4px; background: none; border: 0; padding: 2px 0; color: var(--text-faint); font: 400 var(--fs-1)/1 var(--font-ui); cursor: pointer; border-radius: var(--r-s); }
	.choose:hover { color: var(--text-muted); text-decoration: underline; }

	/* The greeting. */
	.hello { display: flex; align-items: flex-end; gap: 16px; margin-top: 6px; flex-wrap: wrap; }
	.hello > div { flex: 1; min-width: 0; }
	.date { margin: 0; font-size: var(--fs-2); }
	.hello h1 { margin: 2px 0 0; font: 600 var(--fs-6)/1.15 var(--font-ui); letter-spacing: -0.01em; }

	/* Cards. */
	.cols { display: grid; grid-template-columns: minmax(0, 1.42fr) minmax(0, 1fr); gap: 20px; align-items: start; }
	.col { display: flex; flex-direction: column; gap: 20px; min-width: 0; }
	.hc { background: var(--surface-1); border: 1px solid var(--line); border-radius: var(--r-c); overflow: hidden; }
	.card-h { display: flex; align-items: center; gap: 10px; padding: 14px 16px; border-bottom: 1px solid var(--line); }
	.card-h h2 { margin: 0; font: 600 var(--fs-3)/1.2 var(--font-ui); }
	.card-h .sub { font-size: var(--fs-2); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; min-width: 0; }
	.hic { width: 28px; height: 28px; border-radius: var(--r-s); display: grid; place-items: center; flex: none; background: var(--accent-soft); color: var(--accent); }
	.count { font-style: normal; min-width: 20px; height: 20px; padding: 0 6px; display: grid; place-items: center; border-radius: var(--r-pill); background: var(--sea-requests); color: #0b0d10; font: 600 var(--fs-1)/1 var(--font-ui); }
	.approve-all { margin-inline-start: auto; }
	.approve-all + .more { margin-inline-start: 4px; }
	.empty { margin: 0; padding: 22px 16px; color: var(--text-muted); font-size: var(--fs-2); text-align: center; }

	.po { flex: none; display: block; border-radius: var(--r-s); overflow: hidden; background: var(--surface-3); }
	.po img { width: 100%; height: 100%; object-fit: cover; display: block; }
	.kind { display: inline-flex; align-items: center; gap: 5px; font: 500 var(--fs-1)/1 var(--font-ui); color: var(--c); flex: none; }
	.kind::before { content: ''; width: 6px; height: 6px; border-radius: 50%; background: var(--c); }
	.line { display: flex; align-items: center; gap: 8px; min-width: 0; }
	.line > span:last-child { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.pill.r { display: inline-flex; align-items: center; gap: 5px; margin-inline-start: 8px; padding: 2px 8px; border-radius: var(--r-s); font: 500 var(--fs-1)/1.4 var(--font-ui); color: var(--fail); background: color-mix(in srgb, var(--fail) 14%, transparent); }
	.pill.r .dot { width: 6px; height: 6px; }

	.nrow, .crow, .lrow, .urow, .gs { display: flex; align-items: center; gap: 12px; padding: 12px 16px; border-top: 1px solid var(--line); color: var(--text); text-decoration: none; }
	.card-h + .nrow, .card-h + .crow, .card-h + .lrow, .card-h + .urow, .prog + .gs { border-top: 0; }
	a.crow:hover, a.lrow:hover, a.urow:hover { background: var(--surface-2); }
	.nrow .grow, .lrow .grow, .urow .grow, .gs .grow { display: flex; flex-direction: column; gap: 4px; }
	.nm { color: var(--text); font: 500 var(--fs-3)/1.3 var(--font-ui); text-decoration: none; }
	a.nm:hover { text-decoration: underline; }
	.nlink { flex: none; }
	.nrow .muted, .lrow .muted, .urow .muted, .gs .muted { font-size: var(--fs-2); }
	.crow .grow { display: flex; flex-direction: column; gap: 7px; }
	.ctl { display: flex; align-items: center; gap: 8px; min-width: 0; font-size: var(--fs-2); }
	.ctl b { font: 500 var(--fs-2)/1.2 var(--font-ui); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.right { margin-inline-start: auto; white-space: nowrap; }
	.bar { display: block; height: 4px; border-radius: var(--r-s); background: var(--line-strong); overflow: hidden; }
	.bar i { display: block; height: 100%; background: var(--c, var(--accent)); border-radius: var(--r-s); }
	.morerows { display: block; padding: 10px 16px; border-top: 1px solid var(--line); color: var(--accent-text); font-size: var(--fs-2); text-decoration: none; }
	.lrow b, .urow b, .gs b { font: 500 var(--fs-2)/1.25 var(--font-ui); }
	.lrow > .muted { flex: none; font-size: var(--fs-2); }
	.day { width: 46px; height: 46px; flex: none; display: grid; place-items: center; border-radius: var(--r-b); border: 1px solid var(--line); background: var(--surface-2); color: var(--sea-calendar); font: 600 var(--fs-2)/1 var(--font-ui); }

	.prog { height: 4px; margin: 12px 16px; border-radius: var(--r-s); background: var(--line-strong); overflow: hidden; }
	.prog i { display: block; height: 100%; background: var(--ok); }
	.gs .n { width: 28px; height: 28px; border-radius: 50%; display: grid; place-items: center; flex: none; font: 600 var(--fs-1)/1 var(--font-ui); border: 1.5px solid var(--line-strong); color: var(--text-muted); }
	.gs.done .n { background: var(--ok); border-color: var(--ok); color: #06251a; }

	.rep { list-style: none; margin: 0; padding: 12px 16px; display: flex; flex-direction: column; gap: 8px; font-size: var(--fs-2); color: var(--text-muted); }
	.rep b { color: var(--text); font-weight: 600; }

	/* The drawer. */
	.shade { position: fixed; inset: 0; z-index: 60; background: var(--scrim); border: 0; }
	.drawer { position: fixed; inset-block: 0; inset-inline-end: 0; z-index: 61; width: min(460px, 100vw); display: flex; flex-direction: column; background: var(--surface-1); border-inline-start: 1px solid var(--line-strong); box-shadow: var(--shadow-lift); }
	.dh { display: flex; align-items: center; gap: 12px; padding: 20px 22px; border-bottom: 1px solid var(--line); }
	.dh h2 { flex: 1; margin: 0; font: 600 var(--fs-4)/1.2 var(--font-ui); }
	.x { width: 34px; height: 34px; display: grid; place-items: center; border-radius: var(--r-b); border: 0; background: none; color: var(--text-muted); cursor: pointer; }
	.x:hover { background: var(--surface-2); color: var(--text); }
	.dl { flex: 1; overflow-y: auto; padding: 14px 22px 22px; display: flex; flex-direction: column; gap: 10px; }
	.dg { margin: 8px 0 0; font: 600 var(--fs-1)/1 var(--font-ui); letter-spacing: 0.08em; text-transform: uppercase; color: var(--text-faint); }
	.di { display: flex; gap: 12px; padding: 12px; border-radius: var(--r-b); border: 1px solid; }
	.di b { font-weight: 600; }
	.di p { margin: 4px 0 0; font-size: var(--fs-2); }
	.di .acts { display: flex; gap: 6px; margin-top: 10px; flex-wrap: wrap; }


	@media (max-width: 1279px) { .tiles { grid-template-columns: repeat(3, minmax(0, 1fr)); } }
	@media (max-width: 1023px) { .cols { grid-template-columns: minmax(0, 1fr); } }
	@media (max-width: 599px) {
		.tiles { grid-template-columns: repeat(2, minmax(0, 1fr)); }
		.al { flex-wrap: wrap; }
		.hello h1 { font-size: var(--fs-5); }
		.hello { flex-direction: column; align-items: flex-start; gap: 4px; }
		.hello > div { flex: none; width: 100%; }
		.nrow { flex-wrap: wrap; }
	}
	.subs-ic { width: 40px; height: 40px; display: grid; place-items: center; border-radius: var(--r-b); background: color-mix(in srgb, var(--sea-subtitles) 16%, transparent); color: var(--sea-subtitles); flex: none; }
</style>
