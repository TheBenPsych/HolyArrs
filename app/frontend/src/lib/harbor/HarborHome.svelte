<!-- Angler's Home (picked by Ben). One sentence that says how things are, then
     Tower's problem lines (worst first, up to 3, then "more" opens a drawer).
     Under them one card for everything that needs an answer, each with Undo,
     and the next title to land. Then what else is on its way beside what landed
     today, Tower's six readings beside This week and the Monday report, and new
     things from people you follow. The first days end with Getting started. -->
<script lang="ts">
	import { everyWhileVisible } from './while-visible.ts';
	import HarborFollowNews from './HarborFollowNews.svelte';
	import { onMount } from 'svelte';
	import Icon, { type IconName } from '#lib/ui/Icon.svelte';
	import { api } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import type { AlertView, CalendarEntry, LibraryFolder, TitleView } from '#lib/core/types.ts';
	import { subtitleNeeds, type Stats as SubStats } from './subtitles.ts';
	import { createBoardData } from './board-data.svelte.ts';
	import type { BoardCard } from './board.ts';
	import { KIND_ONE, problemItems, type ProblemItem } from './activity.ts';
	import { createFixes, fixPage } from './fixes.svelte.ts';
	import { gliding } from './glide.svelte.ts';
	import HarborProblemDrawer from './HarborProblemDrawer.svelte';
	import HarborTide from './HarborTide.svelte';
	import { shelfOf } from './shelves.ts';
	import { ago } from './today.ts';
	import { homeTitle, tonight, weekStrip, type Stop } from './tonight.ts';
	import { libraryGrid } from '#lib/mediafiles/index.ts';
	import { towerNow, refreshTowerNow, type TowerAlert } from './tower-now.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { ALERT_LINES, alertsShown, dropHidden, mondayKey, tileOf, type Hidden } from './home.ts';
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
			{ done: servers.length > 0, name: 'Sign in with Jellyfin', line: servers.length ? `Linked to ${servers.length === 1 ? 'your media server' : `${servers.length} media servers`}` : 'Link Jellyfin so Angler knows what is already watched', href: '/settings/media-servers', button: 'Set up' },
			{ done: folders > 0, name: 'Media folders', line: folders ? `${folders} ${folders === 1 ? 'folder' : 'folders'} found` : 'Tell Angler where Movies, Shows and Music live', href: '/settings/library-folders', button: 'Set up' },
			{ done: titles > 0, name: 'Bring over Sonarr, Radarr, Seerr...', line: titles ? `${titles.toLocaleString()} titles brought over` : 'Read the old apps so nothing has to be typed again', href: '/settings/move', button: 'Start' },
			{ done: dls.length > 0, name: 'Download app', line: dls.length ? `${dls.map((d) => d.name).join(', ')} connected` : 'Connect qBittorrent so Angler can download', href: '/settings/downloaders', button: 'Set up' },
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
		if (data.manager) {
			void loadSeasons();
			// Only for the word Anime beside a show; the page does not wait for it.
			void libraryGrid().then((ts) => (titles = new Map(ts.map((t) => [t.id, t]))), () => {});
		}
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
	let drawer = $state(false);
	function hideDay(a: TowerAlert) {
		hidden = { ...hidden, [a.key]: Date.now() + 86_400_000 };
		writeStore(HIDE_KEY, hidden);
	}
	const ALERT_ICON: Record<string, IconName> = {
		power: 'plug', vpn: 'shield', heat: 'alert', memory: 'grid', drive: 'archive', crash: 'refresh', space: 'folder',
		app: 'play', outside: 'globe', backup: 'archive', update: 'download', link: 'search'
	};

	// ---------- What needs you ----------
	let titles = $state.raw(new Map<number, TitleView>());
	const fixes = createFixes(() => data.load());
	let open = $state<ProblemItem | null>(null);
	const asks = $derived<BoardCard[]>(data.approver ? data.cards.filter((c) => c.lane === 'asked' && !c.trouble && c.askId != null) : []);
	const everyProblem = $derived(data.manager ? problemItems(data.downloads, data.decisions, titles, now.getTime()) : []);
	const problems = $derived(fixes.left(everyProblem));
	// Requests in trouble that no download or decision speaks for (they could not even be added).
	const stuckAsks = $derived(data.manager ? data.cards.filter((c) => c.trouble && c.askId != null && !everyProblem.some((p) => p.titleId === c.titleId)) : []);
	let subs = $state<SubStats | null>(null);
	const subLines = $derived(subtitleNeeds(subs));
	const needs = $derived(asks.length + problems.length + stuckAsks.length + subLines.length);
	const ASKS_SHOWN = 9;
	const PROBLEMS_SHOWN = 6;
	const kindWord = (c: { kind: string; titleId?: number }) => {
		const t = c.titleId ? titles.get(c.titleId) : undefined;
		const shelf = t ? shelfOf(t) : null;
		return shelf ? KIND_ONE[shelf] : c.kind === 'show' ? 'Show' : c.kind === 'music' ? 'Music' : 'Movie';
	};

	// ---------- What lands next, what is on its way and what landed ----------
	const vpnDown = $derived(shown.some((a) => a.kind === 'vpn'));
	const row = $derived(tonight(data.cards, now, vpnDown));
	/** The one that lands first has its own card; the rest of what is coming, then what is still being looked for, sit below. */
	const next = $derived(row.coming[0]);
	const also = $derived([...row.coming.slice(1), ...row.looking]);
	const landed = $derived([...row.landed].reverse());
	/** "4 min left", or where it stands when nobody can tell. */
	const left = (s: Stop) => (s.when === 'Paused' || s.note === 'No time known yet' ? s.when : s.note);
	const stops = $derived(landed.length + row.coming.length + row.looking.length);
	const heading = $derived(homeTitle({ needs: data.approver || data.manager ? needs : null, asks: asks.length, tower: shown.length > 0, cards: data.cards, onWay: row.moving, held: vpnDown, now }));

	// ---------- This week ----------
	const days = $derived(weekStrip(calendar, now));
	let picked = $state('');
	const day = $derived(days.find((d) => d.key === picked) ?? days.find((d) => d.items.length) ?? days[0]);

	// ---------- Tower's six readings ----------
	const tiles = $derived(tileIds.map((id) => tileOf(id, { tower, watching, freeBytes, speedBps: speed, coming: data.loaded ? row.onWay : null, waiting: data.loaded ? asks.length : null })));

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
			toasts.push(`Angler stopped getting ${s.name} season ${s.season}`, 'ok', {
				action: { label: 'Get it after all', run: () => void api.put(`/titles/${s.title_id}/seasons/${s.season}`, { keep_up_to_date: true }).then(() => loadSeasons()) }
			});
		} catch (e) {
			toasts.push(`Could not undo ${s.name} season ${s.season}`, 'fail', { body: e instanceof Error ? e.message : String(e) });
		} finally {
			undoing = new Set([...undoing].filter((x) => x !== k));
		}
	}

	const name = $derived(session.s.name ? session.s.name.charAt(0).toUpperCase() + session.s.name.slice(1) : '');
	/** A cover's name while it slides from the cards into the row; none the rest of the time. */
	const slide = (key: string) => (gliding.keys.includes(key) ? `tide-${key.replace(/[^a-z0-9-]/gi, '')}` : '');
</script>

{#snippet cover(s: Stop, kind: 'done' | 'come' | 'wait')}
	<a class="cv" href={to(s.href)} data-testid="home-stop-{kind}">
		<HarborTide src={s.poster} name={s.name} progress={kind === 'come' ? (s.progress ?? 0) : null} dim={kind === 'wait'} width={172} move={slide(s.key)} />
		<b>{s.name}</b>
		<small>{[s.what, kind === 'done' ? s.when : kind === 'come' ? left(s) : s.note].filter(Boolean).join(', ')}</small>
	</a>
{/snippet}

{#snippet alertButton(a: TowerAlert)}
	{#if a.button && a.do}<button type="button" class="hb-btn" disabled={doing.has(a.key)} onclick={() => doAlert(a)}>{a.button}</button>{:else if a.button && a.href}<a class="hb-btn" href={to(a.href)} onclick={() => (drawer = false)}>{a.button}</a>{/if}
{/snippet}

<section class="harbor-home" aria-label="Home" data-testid="harbor-home">
	<header>
		<h1 data-testid="harbor-greeting">{data.loaded ? heading : name ? `Hello, ${name}` : 'Hello'}</h1>
		{#if asks.length > 1}<button type="button" class="hb-btn" onclick={() => data.answerSoon(asks.map((c) => c.askId!), true)} title="Says yes to every request here. Problems stay">Yes to all {asks.length}</button>{/if}
	</header>

	{#if lines.length}
		<div class="alerts" data-testid="home-tower">
			{#each lines as a (a.key)}
				<div class="alert" class:red={a.level === 'red'} data-testid="home-alert">
					<Icon name={ALERT_ICON[a.kind] ?? 'alert'} size={20} />
					<p><b>{a.title}</b> {a.text}</p>
					<div class="hb-links">
						{#if a.level !== 'red'}<button type="button" class="hb-btn q" onclick={() => hideDay(a)} title="Hide it for a day">Hide</button>{/if}
						{@render alertButton(a)}
					</div>
				</div>
			{/each}
			{#if extra > 0}<button type="button" class="hb-btn q more" onclick={() => (drawer = true)} aria-haspopup="dialog" data-testid="home-alert-more">{extra} more<Icon name="chevronRight" size={15} /></button>{/if}
		</div>
	{/if}

	{#if data.failed && !data.cards.length}
		<div class="hb-empty"><b>Angler could not read what is going on</b>{data.failed} <button type="button" class="hb-btn" onclick={() => void data.load()}>Try again</button></div>
	{:else if !data.loaded}
		<div class="now ghost" aria-hidden="true">{#each [1, 2, 3, 4] as i (i)}<span class="need"></span>{/each}</div>
	{:else}
		<div class="now" data-testid="home-needs">
			{#each asks.slice(0, ASKS_SHOWN) as c (c.key)}
				<article class="need" data-testid="home-ask">
					<a href={to(c.href)} class="pic" tabindex="-1" aria-hidden="true"><HarborTide src={c.poster} name={c.name} width={70} move={slide(c.key)} /></a>
					<div class="w">
						<a href={to(c.href)}><b>{c.name}{#if c.what}{' '}<span>{c.what}</span>{/if}</b></a>
						<small>{[c.who || kindWord(c), ago(c.at, now)].filter(Boolean).join(', ')}</small>
						<div class="do">
							<button type="button" class="hb-btn y" onclick={() => data.answerSoon(c.askId!, true)} aria-label="Yes to {c.name}">Yes</button>
							<button type="button" class="hb-btn" onclick={() => data.answerSoon(c.askId!, false)} aria-label="No to {c.name}">No</button>
						</div>
					</div>
				</article>
			{/each}
			{#each problems.slice(0, PROBLEMS_SHOWN) as p (p.key)}
				{@const page = fixPage(p)}
				<article class="need" data-testid="home-problem">
					<button type="button" class="pic" onclick={() => (open = p)} aria-label="What happened to {p.name}"><HarborTide src={p.art} name={p.name} dim width={70} /></button>
					<div class="w">
						<b>{p.name}{#if p.what}{' '}<span>{p.what}</span>{/if}</b>
						<small class="bad">{p.reason.charAt(0).toUpperCase() + p.reason.slice(1)}</small>
						<div class="do">
							{#if page}<a class="hb-btn" href={page}>{p.fix.label}</a>
							{:else if p.fix.action === 'choose'}<button type="button" class="hb-btn" onclick={() => (open = p)}>{p.fix.label}</button>
							{:else}<button type="button" class="hb-btn" onclick={() => fixes.fix(p)}>{p.fix.label}</button>{/if}
						</div>
					</div>
				</article>
			{/each}
			{#each stuckAsks as c (c.key)}
				<article class="need" data-testid="home-problem">
					<a href={to(c.href)} class="pic" tabindex="-1" aria-hidden="true"><HarborTide src={c.poster} name={c.name} dim width={70} /></a>
					<div class="w">
						<a href={to(c.href)}><b>{c.name}{#if c.what}{' '}<span>{c.what}</span>{/if}</b></a>
						<small class="bad">{c.trouble}</small>
						<div class="do"><a class="hb-btn" href={to(c.titleId ? `/library/${c.titleId}?tab=library` : c.href)}>{c.titleId ? 'Choose a copy' : 'Open request'}</a></div>
					</div>
				</article>
			{/each}
			{#each subLines as l (l.key)}
				<article class="need" data-testid="home-subtitles">
					<span class="pic sq" aria-hidden="true"><Icon name="subtitle" size={24} /></span>
					<div class="w"><b>{l.title}</b><small>{l.text}</small><div class="do"><a class="hb-btn" href={to('/subtitles')}>Open Subtitles</a></div></div>
				</article>
			{/each}
			{#if !needs && (data.approver || data.manager)}
				<div class="need calm"><span class="pic sq" aria-hidden="true"><Icon name="check" size={24} /></span><div class="w"><b>You're all caught up</b><small>New requests and problems show up here.</small></div></div>
			{/if}
			{#if next}
				<a class="need next" href={to(next.href)} data-testid="home-next">
					<span class="pic"><HarborTide src={next.poster} name={next.name} width={70} move={slide(next.key)} /></span>
					<span class="w">
						<small>Next to land</small>
						<b>{next.name}{#if next.what}{' '}<span>{next.what}</span>{/if}</b>
						<strong>{left(next)}</strong>
						<i class="bar" style:--v="{Math.round((next.progress ?? 0) * 100)}%"></i>
					</span>
				</a>
			{/if}
		</div>
		{#if asks.length > ASKS_SHOWN || problems.length > PROBLEMS_SHOWN}
			<div class="hb-links rest">
				{#if asks.length > ASKS_SHOWN}<a class="hb-btn q" href={to('/requests')}>{asks.length - ASKS_SHOWN} more requests<Icon name="chevronRight" size={15} /></a>{/if}
				{#if problems.length > PROBLEMS_SHOWN}<a class="hb-btn q" href={to('/downloads?show=problems')}>{problems.length - PROBLEMS_SHOWN} more problems<Icon name="chevronRight" size={15} /></a>{/if}
			</div>
		{/if}
		{#if !data.approver && !data.manager && !stops}
			<div class="hb-empty"><b>Nothing is coming in for you yet</b>Ask for something in Find and it shows up here.<br /><a class="hb-btn y" href={to('/discover')}>Open Find</a></div>
		{/if}
	{/if}

	{#if data.loaded && (also.length || landed.length)}
		<div class="two" class:one={!also.length || !landed.length}>
			{#if also.length}
				<section data-testid="home-way">
					<div class="hh"><h2>Also on the way</h2><a href={to(data.manager ? '/downloads' : '/requests?tab=way')}>{row.onWay - 1 > also.length ? `See all ${row.onWay - 1}` : 'See all'}</a></div>
					<div class="shelf">
						{#each row.coming.slice(1) as s (s.key)}{@render cover(s, 'come')}{/each}
						{#each row.looking as s (s.key)}{@render cover(s, 'wait')}{/each}
					</div>
				</section>
			{/if}
			{#if landed.length}
				<section data-testid="home-landed">
					<div class="hh"><h2>Landed today</h2><a href={to(data.manager ? '/downloads?show=finished' : '/requests?tab=arrived')}>See all</a></div>
					<div class="shelf">{#each landed as s (s.key)}{@render cover(s, 'done')}{/each}</div>
				</section>
			{/if}
		</div>
	{/if}

	<div class="two">
		<div class="col">
			{#if data.manager}
				<section data-testid="home-tiles">
					<div class="hh"><h2>Tower</h2><a href={to('/tower')}>Open Tower</a>{#if session.can('settings')}<a href={to('/settings/appearance#home-tiles')}>Choose what shows</a>{/if}</div>
					<div class="gauges">
						{#each tiles as tl (tl.id)}
							<a class={tl.tone} href={to(`/tower?tile=${tl.id}`)} title="See the last 24 hours on the Tower page"><span>{tl.label}</span><b>{tl.value}</b></a>
						{/each}
					</div>
					{#if !tower && towerNow.loaded}<p class="hb-empty">Tower's readings are not shared with Angler yet.</p>{/if}
				</section>
			{/if}

			{#if data.manager}<HarborFollowNews />{/if}
		</div>

		<div class="col">
			{#if showReport && report}
				<section class="hb-deck" data-testid="home-report">
					<div class="hb-dh"><h2>Last week on Tower</h2><button type="button" class="hb-btn q" onclick={readReport}>Got it</button></div>
					<ul class="rep">
						<li><b>{report.arrived}</b> new {report.arrived === 1 ? 'file' : 'files'} arrived</li>
						<li><b>{freeBytes != null ? tileOf('space', { tower, watching, freeBytes, speedBps: null, coming: null, waiting: null }).value : '–'}</b> now</li>
						{#if report.hottest != null}<li>Hottest the processor got: <b>{report.hottest}°C</b></li>{/if}
						<li><b>{report.restarts}</b> {report.restarts === 1 ? 'restart' : 'restarts'}{report.crashes ? `, ${report.crashes} without shutting down` : ''}</li>
					</ul>
				</section>
			{/if}

			{#if newSeasons.length}
				<section class="hb-deck" data-testid="home-new-seasons">
					<div class="hb-dh"><h2>New seasons Angler added</h2><button type="button" class="hb-btn q" onclick={seasonsOk}>Got it</button></div>
					{#each newSeasons.slice(0, 6) as ns (seasonKey(ns))}
						<div class="hb-row small">
							<a href={to(`/library/${ns.title_id}`)} class="c" tabindex="-1" aria-hidden="true"><HarborTide src={ns.art} name={ns.name} width={36} /></a>
							<a href={to(`/library/${ns.title_id}`)} class="g"><b>{ns.name}</b><small>{newSeasonWords(ns, now)}</small></a>
							<button type="button" class="hb-btn q" disabled={undoing.has(seasonKey(ns))} onclick={() => undoSeason(ns)} title="Angler stops getting this season">Undo</button>
						</div>
					{/each}
					{#if newSeasons.length > 6}<p class="hb-empty">And {newSeasons.length - 6} more. Each show's page has its seasons.</p>{/if}
				</section>
			{/if}

			<section data-testid="home-week">
				<div class="hh"><h2>This week</h2><a href={to('/calendar')}>Open Calendar</a></div>
				<div class="hb-deck">
					<div class="days">
						{#each days as d (d.key)}
							<button type="button" class="day" aria-pressed={d.key === day.key} aria-label="{d.label} {d.date}, {d.items.length ? `${d.items.length} coming out` : 'nothing comes out'}" onclick={() => (picked = d.key)}>
								{d.label}<strong>{d.date}</strong><span class="pips">{#each d.items.slice(0, 4) as it (it.key)}<i></i>{/each}</span>
							</button>
						{/each}
					</div>
					<div class="out">
						{#each day.items.slice(0, 5) as w (w.key)}
							<a class="hb-row small" href={to(w.href)}><span class="c"><HarborTide src={w.poster} name={w.name} width={36} /></span><span class="g"><b>{w.name}</b><small>{w.what}</small></span></a>
						{:else}
							<p class="hb-empty">Nothing comes out this day.</p>
						{/each}
						{#if day.items.length > 5}<a class="hb-btn q" href={to('/calendar')}>{day.items.length - 5} more</a>{/if}
					</div>
				</div>
			</section>
		</div>
	</div>

	{#if showStart && steps}
		<section class="hb-deck start" data-testid="home-start">
			<div class="hb-dh"><h2>Getting started</h2><div class="hb-links"><span class="soft">{stepsDone} of {steps.length} done</span><button type="button" class="hb-btn q" onclick={hideStart}>Hide</button></div></div>
			{#each steps as s, i (s.name)}
				<div class="hb-row" class:did={s.done}>
					<span class="num">{#if s.done}<Icon name="check" size={16} />{:else}{i + 1}{/if}</span>
					<div class="g"><b>{s.name}</b><small>{s.line}</small></div>
					{#if !s.done}<a class="hb-btn" href={to(s.href)} onclick={() => { if (s.name === 'Quality rules') checkRules(); }}>{s.button}</a>{/if}
				</div>
			{/each}
		</section>
	{/if}
</section>

<HarborProblemDrawer bind:problem={open} {fixes} />

{#if drawer && tower}
	<button type="button" class="shade" aria-label="Close" onclick={() => (drawer = false)}></button>
	<div class="drawer" role="dialog" aria-modal="true" aria-label="{shown.length} things need a look" data-testid="home-drawer">
		<div class="hb-dh"><h2>{shown.length} things need a look</h2><button type="button" class="hb-ib" aria-label="Close" onclick={() => (drawer = false)}><Icon name="x" size={20} /></button></div>
		{#each [{ label: 'Needs you now', items: shown.filter((a) => a.level === 'red') }, { label: 'Can wait', items: shown.filter((a) => a.level !== 'red') }] as grp (grp.label)}
			{#if grp.items.length}
				<h3>{grp.label}</h3>
				{#each grp.items as a (a.key)}
					<div class="alert" class:red={a.level === 'red'}>
						<Icon name={ALERT_ICON[a.kind] ?? 'alert'} size={20} />
						<p><b>{a.title}</b> {a.text}</p>
						<div class="hb-links">
							{#if a.level !== 'red'}<button type="button" class="hb-btn q" onclick={() => hideDay(a)}>Hide for a day</button>{/if}
							{@render alertButton(a)}
						</div>
					</div>
				{/each}
			{/if}
		{/each}
	</div>
{/if}

<svelte:window onkeydown={(e) => { if (e.key === 'Escape' && drawer) drawer = false; }} />

<style>
	.harbor-home { font-family: var(--font-ui); color: var(--text); }
	.soft { color: var(--text-muted); font-size: var(--fs-2); }

	header { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 10px 20px; min-height: 40px; margin-bottom: 16px; }
	header h1 { margin: 0; font: 500 var(--fs-6)/1.15 var(--font-ui); letter-spacing: -0.015em; text-wrap: balance; }

	/* Tower's lines: only when something is wrong. A red one has a coral edge. */
	.alerts { display: grid; gap: 8px; margin-bottom: 12px; }
	.alert { display: flex; align-items: center; gap: 14px; flex-wrap: wrap; min-height: 58px; padding: 8px 14px 8px 18px; border-radius: var(--r-c); background: var(--surface-1); font-size: var(--fs-2); }
	.alert.red { box-shadow: inset 0 0 0 1px var(--fail); }
	.alert > :global(.icon) { flex: none; color: var(--fail); }
	.alert p { flex: 1 1 240px; min-width: 0; margin: 0; line-height: 1.4; }
	.alert b { font-weight: 500; }
	.more { justify-self: start; }

	/* One card for each thing that needs an answer, and the next title to land. */
	.now { display: flex; flex-wrap: wrap; gap: 12px; }
	.need { flex: 1 1 min(100%, 280px); display: flex; gap: 14px; min-width: 0; min-height: 129px; padding: 12px; border-radius: var(--r-c); background: var(--surface-1); color: inherit; text-decoration: none; }
	.pic { width: 70px; flex: none; align-self: flex-start; padding: 0; border: 0; border-radius: var(--r-cover); background: none; color: inherit; cursor: pointer; }
	.pic.sq { display: grid; place-items: center; height: 70px; background: var(--surface-2); color: var(--text-muted); cursor: default; }
	.w { flex: 1; min-width: 0; display: flex; flex-direction: column; }
	.w a { color: inherit; text-decoration: none; }
	.w a:hover b, .next:hover b { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 3px; }
	.w b { font: 500 var(--fs-3)/1.3 var(--font-ui); overflow-wrap: anywhere; }
	.w b span { color: var(--text-muted); font-weight: 400; }
	.w small { margin-top: 3px; color: var(--text-muted); font: 400 var(--fs-2)/1.35 var(--font-ui); overflow-wrap: anywhere; }
	.w small.bad { color: var(--fail-text); }
	.do { display: flex; flex-wrap: wrap; gap: 8px; margin-top: auto; padding-top: 10px; }
	.calm { align-items: center; }
	.calm .pic { background: var(--ok-soft); color: var(--ok-text); }
	.calm .pic { align-self: center; }
	.next { background: var(--ok-soft); }
	.next .w small { margin: 0 0 1px; color: var(--ok-text); }
	.next strong { margin-top: 6px; font: 500 var(--fs-4)/1.2 var(--font-ui); }
	.bar { display: block; height: 5px; margin-top: auto; overflow: hidden; border-radius: var(--r-pill); background: color-mix(in srgb, var(--text) 16%, transparent); }
	.bar::after { content: ''; display: block; width: var(--v); height: 100%; border-radius: var(--r-pill); background: var(--ok); }
	.next:focus-visible, .pic:focus-visible, .w a:focus-visible, .cv:focus-visible, .hh a:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.w a:focus-visible, .hh a:focus-visible { border-radius: var(--r-s); }
	.rest { margin: 6px 0 0 -15px; }
	.ghost .need { opacity: 0.5; }

	.two { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 28px; margin-top: 30px; align-items: start; }
	.two.one { grid-template-columns: minmax(0, 1fr); }
	.col { display: grid; grid-template-columns: minmax(0, 1fr); gap: 28px; min-width: 0; }
	.col:not(:has(> *)) { display: none; }
	.two:has(> .col:not(:has(> *))) { grid-template-columns: minmax(0, 1fr); }
	.hh { display: flex; flex-wrap: wrap; align-items: baseline; gap: 4px 14px; margin-bottom: 14px; }
	.hh h2 { margin: 0; font: 500 var(--fs-4)/1.3 var(--font-ui); letter-spacing: 0; }
	.hh a { padding: 4px 0; color: var(--accent-text); font: 400 var(--fs-2)/1.3 var(--font-ui); text-decoration: none; }
	.hh a:hover { text-decoration: underline; text-underline-offset: 3px; }

	.shelf { display: flex; gap: 16px; margin: -4px; padding: 4px; overflow-x: auto; scrollbar-width: none; scroll-snap-type: x proximity; }
	.shelf::-webkit-scrollbar { display: none; }
	.cv { flex: 0 0 144px; min-width: 0; border-radius: var(--r-cover); color: inherit; text-decoration: none; scroll-snap-align: start; scroll-margin-inline: 4px; }
	.cv b { display: block; margin-top: 9px; font: 500 var(--fs-3)/1.3 var(--font-ui); overflow-wrap: anywhere; }
	.cv small { display: block; margin-top: 2px; color: var(--text-muted); font: 400 var(--fs-2)/1.35 var(--font-ui); }
	.cv:hover b { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 3px; }

	.small .c { width: 36px; }
	.small b { font-size: var(--fs-2); }
	a.hb-row { color: inherit; text-decoration: none; }
	a.hb-row:hover b { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 3px; }
	.start { margin-top: 28px; }
	.num { width: 34px; height: 34px; flex: none; display: grid; place-items: center; border-radius: 50%; background: var(--surface-2); color: var(--text-muted); font: 500 var(--fs-2)/1 var(--font-ui); }
	.did .num { background: var(--ok-soft); color: var(--ok-text); }

	.rep { list-style: none; display: grid; gap: 8px; margin: 0; padding: 0 0 4px; color: var(--text-muted); font-size: var(--fs-2); }
	.rep b { color: var(--text); font-weight: 500; }

	.days { display: grid; grid-template-columns: repeat(7, minmax(0, 1fr)); gap: 4px; }
	.day { padding: 8px 0 9px; border: 0; border-radius: var(--r-b); background: none; color: var(--text-muted); font: 400 var(--fs-1)/1.4 var(--font-ui); text-align: center; cursor: pointer; }
	.day strong { display: block; color: var(--text); font: 500 var(--fs-3)/1.3 var(--font-ui); }
	.day:hover { background: var(--surface-2); }
	.day[aria-pressed='true'] { background: var(--accent-soft); color: var(--text); }
	.day:focus-visible, .gauges a:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.pips { display: flex; justify-content: center; gap: 3px; height: 6px; margin-top: 5px; }
	.pips i { width: 6px; height: 6px; border-radius: 50%; background: var(--ok); }
	.out { min-height: 60px; margin-top: 8px; }

	.gauges { display: grid; grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); gap: 12px; }
	.gauges a { min-width: 0; padding: 14px 18px; border-radius: var(--r-c); background: var(--surface-1); color: inherit; text-decoration: none; }
	.gauges a:hover { background: var(--surface-2); }
	.gauges span { color: var(--text-muted); font-size: var(--fs-2); }
	.gauges b { display: block; margin-top: 3px; font: 500 var(--fs-4)/1.3 var(--font-ui); overflow-wrap: anywhere; }
	.gauges .amber b, .gauges .red b { color: var(--fail-text); }
	.gauges .red { box-shadow: inset 0 0 0 1px var(--fail); }

	.shade { position: fixed; inset: 0; z-index: 60; border: 0; background: var(--scrim); }
	.drawer { position: fixed; inset-block: 0; inset-inline-end: 0; z-index: 61; width: min(520px, 100vw); display: grid; align-content: start; gap: 10px; padding: 24px; overflow-y: auto; background: var(--bg); color: var(--text); font-family: var(--font-ui); }
	.drawer h3 { margin: 10px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.3 var(--font-ui); }

	@media (max-width: 1100px) { .two { grid-template-columns: minmax(0, 1fr); } }
	@media (max-width: 767px) {
		.two, .col { gap: 24px; }
		.two { margin-top: 26px; }
		.shelf { margin-inline: calc(-1 * var(--gutter)); padding-inline: var(--gutter); gap: 12px; }
		.cv { flex-basis: 122px; scroll-margin-inline: var(--gutter); }
		.gauges { grid-template-columns: repeat(2, minmax(0, 1fr)); }
		.gauges a { padding: 12px 14px; }
		.gauges b { font-size: var(--fs-3); }
		.do .hb-btn { flex: 1; }
		.alert .hb-links { width: 100%; justify-content: flex-end; }
	}
</style>
