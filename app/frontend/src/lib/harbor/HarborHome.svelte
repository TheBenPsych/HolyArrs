<!-- Harbor's Home (redesign 4, batch 1, picked by Ben 2026-12-21). From the
     top: Tower's problem lines (worst first, up to 3, then "+N more" opens a
     drawer), one sentence that says how things are, and the row of covers in
     the order they land: here today, now, on their way (each cover fills with
     colour as it downloads), still looking. Under it, one Needs you list with
     every request, problem and subtitle line, each with Undo; beside it the
     Monday Tower report, new seasons, This week and Tower's six readings. The
     first days start with Getting started. Replaces HolyArrs's Home
     (routes/(home)/+page.svelte keeps its own rows hidden). -->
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
	import { ago, clock } from './today.ts';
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

	// ---------- Needs you ----------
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
	const PROBLEMS_SHOWN = 6;
	const kindWord = (c: { kind: string; titleId?: number }) => {
		const t = c.titleId ? titles.get(c.titleId) : undefined;
		const shelf = t ? shelfOf(t) : null;
		return shelf ? KIND_ONE[shelf] : c.kind === 'show' ? 'Show' : c.kind === 'music' ? 'Music' : 'Movie';
	};

	// ---------- The row of covers ----------
	const vpnDown = $derived(shown.some((a) => a.kind === 'vpn'));
	const row = $derived(tonight(data.cards, now, vpnDown));
	const stops = $derived(row.landed.length + row.coming.length + row.looking.length);
	const heading = $derived(homeTitle({ needs: data.approver || data.manager ? needs : null, tower: shown.length > 0, cards: data.cards, onWay: row.moving, held: vpnDown, now }));
	// On a narrow screen the row opens on "now", with one landed cover beside it, until you move it yourself.
	let lane = $state<HTMLElement>();
	let marker = $state<HTMLElement>();
	let placed = false;
	$effect(() => {
		if (placed || !data.loaded || !lane || !marker || !stops) return;
		placed = true;
		const before = marker.previousElementSibling as HTMLElement | null;
		if (lane.scrollWidth > lane.clientWidth) lane.scrollLeft = (before ?? marker).offsetLeft - lane.offsetLeft - parseFloat(getComputedStyle(lane).paddingLeft);
	});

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
			toasts.push(`Harbor stopped getting ${s.name} season ${s.season}`, 'ok', {
				action: { label: 'Get it after all', run: () => void api.put(`/titles/${s.title_id}/seasons/${s.season}`, { keep_up_to_date: true }).then(() => loadSeasons()) }
			});
		} catch (e) {
			toasts.push(`Could not undo ${s.name} season ${s.season}`, 'fail', { body: e instanceof Error ? e.message : String(e) });
		} finally {
			undoing = new Set([...undoing].filter((x) => x !== k));
		}
	}

	const name = $derived(session.s.name ? session.s.name.charAt(0).toUpperCase() + session.s.name.slice(1) : '');
	const dateLine = $derived(now.toLocaleDateString('en-US', { weekday: 'long', month: 'long', day: 'numeric' }));
	/** A cover's name while it slides from Needs you into the row; none the rest of the time. */
	const slide = (key: string) => (gliding.keys.includes(key) ? `tide-${key.replace(/[^a-z0-9-]/gi, '')}` : '');
</script>

{#snippet stop(s: Stop, kind: 'done' | 'come' | 'wait')}
	<a class="stop {kind}" href={to(s.href)} data-testid="home-stop-{kind}">
		<span class="when">{s.when}</span>
		<HarborTide src={s.poster} name={s.name} progress={kind === 'come' ? (s.progress ?? 0) : null} dim={kind === 'wait'} width={172} move={slide(s.key)} />
		<b>{s.name}</b>
		<small>{[s.what, s.note].filter(Boolean).join(', ')}</small>
	</a>
{/snippet}

{#snippet alertButton(a: TowerAlert)}
	{#if a.button && a.do}<button type="button" class="hb-btn" disabled={doing.has(a.key)} onclick={() => doAlert(a)}>{a.button}</button>{:else if a.button && a.href}<a class="hb-btn" href={to(a.href)} onclick={() => (drawer = false)}>{a.button}</a>{/if}
{/snippet}

<section class="harbor-home" aria-label="Home" data-testid="harbor-home">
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

	<header>
		<h1 data-testid="harbor-greeting">{data.loaded ? heading : name ? `Hello, ${name}` : 'Hello'}</h1>
		<p>{dateLine}</p>
	</header>

	{#if data.failed && !data.cards.length}
		<div class="hb-empty"><b>Harbor could not read what is going on</b>{data.failed} <button type="button" class="hb-btn" onclick={() => void data.load()}>Try again</button></div>
	{:else if stops}
		<!-- The row scrolls sideways, so the keyboard has to reach it. -->
		<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
		<div class="lane" bind:this={lane} tabindex="0" role="group" aria-label="What landed today and what is on its way" data-testid="home-lane">
			{#each row.landed as s (s.key)}{@render stop(s, 'done')}{/each}
			<div class="now" bind:this={marker} aria-label="Now"><span>{clock(now).replace(/\s?[AP]M$/i, '')}</span></div>
			{#each row.coming as s (s.key)}{@render stop(s, 'come')}{/each}
			{#each row.looking as s (s.key)}{@render stop(s, 'wait')}{/each}
			{#if row.onWay > row.coming.length}<a class="stop rest" href={to('/downloads')}>{row.onWay - row.coming.length} more on the way</a>{/if}
		</div>
	{:else if !data.loaded}
		<div class="lane ghost" aria-hidden="true">{#each [1, 2, 3, 4, 5, 6] as i (i)}<span class="stop"><span class="when"></span><HarborTide /></span>{/each}</div>
	{/if}

	<div class="cols">
		<div class="col">
			{#if data.approver || data.manager}
				<section class="hb-deck" data-testid="home-needs">
					<div class="hb-dh">
						<h2>Needs you</h2>
						{#if asks.length > 1}<button type="button" class="hb-btn q" onclick={() => data.answerSoon(asks.map((c) => c.askId!), true)} title="Approves every request here; problems stay">Approve all {asks.length}</button>{/if}
					</div>
					{#each asks as c (c.key)}
						<div class="hb-row ask" data-testid="home-ask">
							<a href={to(c.href)} class="c" tabindex="-1" aria-hidden="true"><HarborTide src={c.poster} name={c.name} width={50} move={slide(c.key)} /></a>
							<a href={to(c.href)} class="g"><b>{c.name}{#if c.what}{' '}<span>{c.what}</span>{/if}</b><small>{kindWord(c)}{c.who ? `, ${c.who} asked ${ago(c.at, now)}` : ''}</small></a>
							<div class="hb-acts">
								<button type="button" class="hb-btn q" onclick={() => data.answerSoon(c.askId!, false)} aria-label="No to {c.name}">No</button>
								<button type="button" class="hb-btn y" onclick={() => data.answerSoon(c.askId!, true)} aria-label="Approve {c.name}"><Icon name="check" size={17} />Approve</button>
							</div>
						</div>
					{/each}
					{#each problems.slice(0, PROBLEMS_SHOWN) as p (p.key)}
						{@const page = fixPage(p)}
						<div class="hb-row ask" data-testid="home-problem">
							<button type="button" class="c" onclick={() => (open = p)} aria-label="What happened to {p.name}"><HarborTide src={p.art} name={p.name} dim width={50} /></button>
							<div class="g"><b>{p.name}{#if p.what}{' '}<span>{p.what}</span>{/if}</b><small class="bad">{p.reason.charAt(0).toUpperCase() + p.reason.slice(1)}</small></div>
							<div class="hb-acts">
								{#if page}<a class="hb-btn" href={page}>{p.fix.label}</a>
								{:else if p.fix.action === 'choose'}<button type="button" class="hb-btn" onclick={() => (open = p)}>{p.fix.label}</button>
								{:else}<button type="button" class="hb-btn" onclick={() => fixes.fix(p)}>{p.fix.label}</button>{/if}
							</div>
						</div>
					{/each}
					{#if problems.length > PROBLEMS_SHOWN}<a class="hb-btn q rest-row" href={to('/downloads?show=problems')}>{problems.length - PROBLEMS_SHOWN} more problems in Downloads<Icon name="chevronRight" size={15} /></a>{/if}
					{#each stuckAsks as c (c.key)}
						<div class="hb-row ask" data-testid="home-problem">
							<a href={to(c.href)} class="c" tabindex="-1" aria-hidden="true"><HarborTide src={c.poster} name={c.name} dim width={50} /></a>
							<div class="g"><b>{c.name}{#if c.what}{' '}<span>{c.what}</span>{/if}</b><small class="bad">{c.trouble}</small></div>
							<div class="hb-acts"><a class="hb-btn" href={to(c.titleId ? `/library/${c.titleId}?tab=library` : c.href)}>{c.titleId ? 'Choose a copy' : 'Open request'}</a></div>
						</div>
					{/each}
					{#each subLines as l (l.key)}
						<div class="hb-row ask" data-testid="home-subtitles">
							<span class="hb-sq" aria-hidden="true"><Icon name="subtitle" size={20} /></span>
							<div class="g"><b>{l.title}</b><small>{l.text}</small></div>
							<div class="hb-acts"><a class="hb-btn" href={to('/subtitles')}>Open Subtitles</a></div>
						</div>
					{/each}
					{#if !data.loaded}<p class="hb-empty">Reading what needs you…</p>
					{:else if !needs}<div class="hb-empty"><b>You're all caught up</b>New requests and problems show up here.</div>{/if}
				</section>
			{/if}

			{#if showStart && steps}
				<section class="hb-deck" data-testid="home-start">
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

			{#if !data.approver && !data.manager && data.loaded && !stops}
				<section class="hb-deck"><div class="hb-empty"><b>Nothing is coming in for you yet</b>Ask for something on Discover and it shows up here.</div><a class="hb-btn y" href={to('/discover')}>Open Discover</a></section>
			{/if}
			{#if data.manager}<HarborFollowNews />{/if}
		</div>

		<div class="col side">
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
					<div class="hb-dh"><h2>New seasons Harbor added</h2><button type="button" class="hb-btn q" onclick={seasonsOk}>Got it</button></div>
					{#each newSeasons.slice(0, 6) as ns (seasonKey(ns))}
						<div class="hb-row small">
							<a href={to(`/library/${ns.title_id}`)} class="c" tabindex="-1" aria-hidden="true"><HarborTide src={ns.art} name={ns.name} width={36} /></a>
							<a href={to(`/library/${ns.title_id}`)} class="g"><b>{ns.name}</b><small>{newSeasonWords(ns, now)}</small></a>
							<button type="button" class="hb-btn q" disabled={undoing.has(seasonKey(ns))} onclick={() => undoSeason(ns)} title="Harbor stops getting this season">Undo</button>
						</div>
					{/each}
					{#if newSeasons.length > 6}<p class="hb-empty">And {newSeasons.length - 6} more. Each show's page has its seasons.</p>{/if}
				</section>
			{/if}

			<section class="hb-deck" data-testid="home-week">
				<div class="hb-dh"><h2>This week</h2><a class="hb-btn q" href={to('/calendar')}>Calendar</a></div>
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
			</section>

			{#if data.manager}
				<section class="hb-deck" data-testid="home-tiles">
					<div class="hb-dh"><h2>Tower</h2><a class="hb-btn q" href={to('/tower')}>Open</a></div>
					<div class="gauges">
						{#each tiles as tl (tl.id)}
							<a class={tl.tone} href={to(`/tower?tile=${tl.id}`)} title="See the last 24 hours on the Tower page">
								<span>{tl.label}</span><b>{tl.value}</b>{#if tl.fill != null}<i style:--v="{Math.min(100, tl.fill)}%"></i>{/if}
							</a>
						{/each}
					</div>
					{#if !tower && towerNow.loaded}<p class="hb-empty">Tower's readings are not shared with Harbor yet.</p>{/if}
					{#if session.can('settings')}<a class="choose" href={to('/settings/appearance#home-tiles')}>Choose what shows here</a>{/if}
				</section>
			{/if}
		</div>
	</div>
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

	/* Tower's lines: only when something is wrong. */
	.alerts { display: grid; gap: 8px; margin-bottom: 22px; }
	.alert { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; padding: 8px 8px 8px 16px; border-radius: var(--r-b); background: var(--wait-soft); font-size: var(--fs-2); }
	.alert.red { background: var(--fail-soft); }
	.alert > :global(.icon) { flex: none; color: var(--wait); }
	.alert.red > :global(.icon) { color: var(--fail); }
	.alert p { flex: 1 1 240px; min-width: 0; margin: 0; line-height: 1.4; }
	.alert b { font-weight: 500; }
	.alert .hb-btn:not(.q) { background: color-mix(in srgb, var(--text) 10%, transparent); }
	.more { justify-self: start; }

	header h1 { margin: 0; font: 500 var(--fs-6)/1.15 var(--font-ui); letter-spacing: -0.015em; text-wrap: balance; }
	header p { margin: 6px 0 0; color: var(--text-muted); font-size: var(--fs-3); }

	/* Tonight, in the order it lands. */
	.lane { --gap: clamp(12px, 1.25vw, 20px); display: flex; gap: var(--gap); margin-top: 26px; padding: 2px 2px 6px; overflow-x: auto; scrollbar-width: none; scroll-snap-type: x proximity; border-radius: var(--r-cover); }
	.lane::-webkit-scrollbar { display: none; }
	.lane:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.stop { flex: 1 1 0; min-width: 116px; max-width: 172px; color: inherit; text-decoration: none; scroll-snap-align: start; }
	.stop:focus-visible { outline: none; }
	.stop:focus-visible :global(.tide) { box-shadow: var(--focus-ring); }
	.stop:hover b { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 3px; }
	.when { display: flex; align-items: center; gap: 8px; height: 26px; margin-bottom: 10px; font: 500 var(--fs-2)/1 var(--font-ui); white-space: nowrap; color: var(--text-muted); }
	.when::after { content: ''; flex: 1; height: 2px; margin-inline-end: calc(8px - var(--gap)); background: var(--line); }
	.stop:last-child .when::after { margin-inline-end: 0; }
	.done .when::after { background: var(--accent-soft); }
	.come .when { color: var(--accent-text); }
	.wait .when::after { background: repeating-linear-gradient(90deg, var(--line) 0 5px, transparent 5px 11px); }
	.stop b { display: block; margin-top: 10px; font: 500 var(--fs-3)/1.3 var(--font-ui); overflow-wrap: anywhere; }
	.stop small { display: block; margin-top: 2px; color: var(--text-muted); font: 400 var(--fs-2)/1.35 var(--font-ui); }
	.now { flex: none; width: 54px; display: flex; flex-direction: column; align-items: center; scroll-snap-align: start; }
	.now span { height: 26px; padding: 0 9px; display: grid; place-items: center; border-radius: var(--r-s); background: var(--text); color: var(--bg); font: 600 var(--fs-2)/1 var(--font-ui); white-space: nowrap; }
	.now::after { content: ''; flex: 1; width: 2px; background: var(--text); opacity: 0.8; }
	.stop.rest { flex: none; width: 116px; align-self: center; color: var(--accent-text); font-size: var(--fs-2); }
	.ghost { opacity: 0.45; }

	.cols { display: grid; grid-template-columns: minmax(0, 1.62fr) minmax(290px, 1fr); gap: 22px; margin-top: 30px; align-items: start; }
	.col { display: grid; grid-template-columns: minmax(0, 1fr); gap: 22px; min-width: 0; }
	.small .c { width: 36px; }
	.small b { font-size: var(--fs-2); }
	a.hb-row { color: inherit; text-decoration: none; }
	a.hb-row:hover b { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 3px; }
	.rest-row { justify-self: start; margin: 4px 0 8px -15px; }
	.num { width: 34px; height: 34px; flex: none; display: grid; place-items: center; border-radius: 50%; background: var(--surface-2); color: var(--text-muted); font: 500 var(--fs-2)/1 var(--font-ui); }
	.did .num { background: var(--accent-soft); color: var(--accent-text); }

	.rep { list-style: none; display: grid; gap: 8px; margin: 0; padding: 0 0 4px; color: var(--text-muted); font-size: var(--fs-2); }
	.rep b { color: var(--text); font-weight: 500; }

	.days { display: grid; grid-template-columns: repeat(7, minmax(0, 1fr)); gap: 4px; }
	.day { padding: 8px 0 9px; border: 0; border-radius: var(--r-b); background: none; color: var(--text-muted); font: 400 var(--fs-1)/1.4 var(--font-ui); text-align: center; cursor: pointer; }
	.day strong { display: block; color: var(--text); font: 500 var(--fs-3)/1.3 var(--font-ui); }
	.day:hover { background: var(--surface-2); }
	.day[aria-pressed='true'] { background: var(--accent-soft); color: var(--text); }
	.day:focus-visible, .gauges a:focus-visible, .choose:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.pips { display: flex; justify-content: center; gap: 3px; height: 6px; margin-top: 5px; }
	.pips i { width: 6px; height: 6px; border-radius: 50%; background: var(--accent); }
	.out { min-height: 118px; margin-top: 8px; }

	.gauges { display: grid; grid-template-columns: repeat(auto-fill, minmax(104px, 1fr)); gap: 18px 14px; }
	.gauges a { color: inherit; text-decoration: none; border-radius: var(--r-s); }
	.gauges a:hover b { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 3px; }
	.gauges span { color: var(--text-muted); font-size: var(--fs-1); }
	.gauges b { display: block; font: 500 var(--fs-3)/1.4 var(--font-ui); white-space: nowrap; }
	.gauges i { display: block; height: 4px; margin-top: 6px; overflow: hidden; border-radius: var(--r-pill); background: var(--line); }
	.gauges i::after { content: ''; display: block; width: var(--v); height: 100%; border-radius: var(--r-pill); background: var(--accent); }
	.gauges .amber b { color: var(--wait-text); }
	.gauges .amber i::after { background: var(--wait); }
	.gauges .red b { color: var(--fail-text); }
	.gauges .red i::after { background: var(--fail); }
	.choose { display: inline-block; margin-top: 16px; color: var(--text-muted); font-size: var(--fs-2); }

	.shade { position: fixed; inset: 0; z-index: 60; border: 0; background: var(--scrim); }
	.drawer { position: fixed; inset-block: 0; inset-inline-end: 0; z-index: 61; width: min(520px, 100vw); display: grid; align-content: start; gap: 10px; padding: 24px; overflow-y: auto; background: var(--surface-1); color: var(--text); font-family: var(--font-ui); }
	.drawer h3 { margin: 10px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.3 var(--font-ui); }

	@media (max-width: 1100px) { .cols { grid-template-columns: minmax(0, 1fr); } }
	@media (max-width: 767px) {
		.lane { margin-inline: calc(-1 * var(--gutter)); padding-inline: var(--gutter); scroll-padding-inline-start: var(--gutter); }
		.stop { flex: none; width: 124px; }
		.cols, .col { gap: 16px; }
		.cols { margin-top: 24px; }
		.alert .hb-links { width: 100%; justify-content: flex-end; }
	}
</style>
