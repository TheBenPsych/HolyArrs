<!-- Harbor's Downloads page (redesign 4, batch 1, R6, picked by Ben
     2026-12-21). The top says how many are on the way and when they are all
     here, with Pause all, which asks the download apps whether they are really
     paused. Then speed, VPN (compares the internet addresses) and space. Tabs:
     Now, Problems, Finished and Skipped copies. Stuck titles come first, then
     what Harbor downloads, what other apps started, what is next, and what it
     keeps looking for. Covers fill with colour as they download. -->
<script lang="ts">
	import { everyWhileVisible } from './while-visible.ts';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import Icon from '#lib/ui/Icon.svelte';
	import Menu, { type MenuItem } from '#lib/ui/Menu.svelte';
	import Sheet from '#lib/ui/Sheet.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { live } from '#lib/core/live.svelte.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import type { Decision, DownloadRow, EventPage, EventRecord, LibraryFolder, ReleasePage, ReleaseView, TitleView } from '#lib/core/types.ts';
	import { libraryGrid } from '#lib/mediafiles/index.ts';
	import { plainReason } from '#lib/core/plain.ts';
	import { finishAt, whenHere } from './finish.ts';
	import { createFixes, fixPage } from './fixes.svelte.ts';
	import { moveRow } from './moving.ts';
	import HarborTide from './HarborTide.svelte';
	import HarborProblemDrawer from './HarborProblemDrawer.svelte';
	import { spaceShort } from './home.ts';
	import {
		FINISHED_DAYS, KIND_ONE, byDayGroups, clockWords, epShort, flowItems, historyLine, nextWords, problemItems, rate,
		type FlowItem, type HistoryLine, type ProblemItem
	} from './activity.ts';

	type Tab = 'now' | 'problems' | 'finished' | 'skipped';
	type ClientView = { id: number; name: string; protocol: string; controls: boolean; status?: { paused: boolean; speed_limit: number; up_limit: number }; error?: string };
	type ClientHealth = { id: number; name: string; health: string };

	const manager = $derived(session.can('manage_library'));
	const params = $derived(page.url.searchParams);
	const tab = $derived<Tab>(((s) => (s?.startsWith('problem') ? 'problems' : s === 'finished' || s === 'done' ? 'finished' : s === 'skipped' ? 'skipped' : 'now'))(params.get('show')));

	let rows = $state.raw<DownloadRow[]>([]);
	let decisions = $state<Decision[]>([]);
	let titles = $state(new Map<number, TitleView>());
	let health = $state<ClientHealth[]>([]);
	let freeBytes = $state<number | null>(null);
	let loaded = $state(false);
	let failed = $state('');
	let now = $state(new Date());
	let open = $state<ProblemItem | null>(null);

	const allProblems = $derived(problemItems(rows, decisions, titles, now.getTime()));
	// Every choice hides its row, can be undone for a few seconds, then goes out.
	const fixes = createFixes(() => load());
	const problems = $derived(fixes.left(allProblems));
	const kept = $derived(fixes.kept(allProblems));
	const flow = $derived(flowItems(rows, new Set(allProblems.map((p) => p.key)), titles));
	const speed = $derived(rows.reduce((n, r) => n + (r.speed || 0), 0));
	// Harbor's own first, then what other apps started, so the speed above adds up.
	const groups = $derived(
		[...new Set(['Harbor', ...flow.coming.map((f) => f.by)])].map((by) => ({ by, items: flow.coming.filter((f) => f.by === by).sort((a, b) => Number(a.paused) - Number(b.paused) || (a.eta || Infinity) - (b.eta || Infinity)) }))
	);
	const moving = $derived(flow.coming.filter((f) => !f.paused));
	const doneAt = $derived(finishAt(moving.map((f) => ({ size: f.size, progress: f.progress, speed: f.bps, eta: f.eta })), now));

	// ---------- VPN: is the download app's address really another one? ----------
	type IpCheck = { setting: string; own_state: string; downloaders: { name: string; ips: string[]; same: boolean }[] };
	let ip = $state<IpCheck | null>(null);
	const down = $derived(health.filter((c) => c.health === 'offline' || c.health === 'degraded'));
	const vpn = $derived.by<{ words: string; tone: '' | 'good' | 'bad'; why: string }>(() => {
		if (down.length) return { words: 'Not answering', tone: 'bad', why: `${down.map((c) => c.name).join(', ')} is not answering, so nothing downloads.` };
		const seen = ip?.downloaders.filter((d) => d.ips.length) ?? [];
		if (seen.some((d) => d.same) && ip?.own_state === 'ok') return { words: 'Not hiding your address', tone: 'bad', why: 'Downloads go out with the same internet address as Harbor.' };
		if (seen.length && ip?.own_state === 'ok') return { words: 'Working', tone: 'good', why: 'Downloads go out with a different internet address than yours.' };
		return { words: loaded ? "Can't tell" : '–', tone: '', why: 'Harbor could not compare the two internet addresses. The check is in Settings, under Downloaders.' };
	});
	async function checkVpn() {
		if (session.can('settings')) ip = await api.get<IpCheck>('/settings/ip-check').catch(() => null);
	}

	async function load() {
		try {
			const [v, d, ts, f] = await Promise.all([
				api.get<{ downloads: DownloadRow[]; clients?: ClientHealth[] }>(manager ? '/downloads/view?limit=100&outside_limit=2000' : '/downloads/view?asked=1'),
				manager ? api.get<{ items: Decision[] }>('/needs-decision').catch(() => ({ items: [] as Decision[] })) : Promise.resolve({ items: [] as Decision[] }),
				titles.size ? Promise.resolve(null) : libraryGrid().catch(() => [] as TitleView[]),
				manager ? api.get<{ library_folders: LibraryFolder[] }>('/library-folders').catch(() => null) : Promise.resolve(null)
			]);
			rows = v.downloads ?? [];
			health = v.clients ?? [];
			decisions = d.items ?? [];
			if (ts) titles = new Map(ts.map((t) => [t.id, t]));
			if (f) {
				const frees = (f.library_folders ?? []).map((x) => x.free_space).filter((n) => n > 0);
				freeBytes = frees.length ? Math.max(...frees) : null;
			}
			failed = '';
		} catch (e) {
			failed = message(e);
		} finally {
			now = new Date();
			loaded = true;
		}
	}

	// ---------- Finished (the last 30 days) ----------
	let finished = $state<HistoryLine[] | null>(null);
	/** How far back it reads; Show older adds another stretch. */
	let stretch = $state(1);
	async function loadFinished() {
		const from = new Date(Date.now() - stretch * FINISHED_DAYS * 86_400_000).toISOString().slice(0, 10);
		try {
			const r = await api.get<EventPage>(`/events?kind=import_done,import_partly_done,file_replaced&from=${from}&limit=${stretch * 300}`);
			finished = (r.events ?? []).map((e: EventRecord) => historyLine(e, titles, now));
		} catch (e) {
			finished = [];
			toasts.push('Could not read what finished.', 'fail', { body: message(e) });
		}
	}

	// ---------- Skipped copies (the old Blocklist) ----------
	let skipped = $state<{ list: ReleaseView[]; total: number } | null>(null);
	let skipLimit = $state(50);
	async function loadSkipped() {
		try {
			const r = await api.get<ReleasePage>(`/turned-down?limit=${skipLimit}&offset=0`);
			skipped = { list: r.releases ?? [], total: r.total ?? 0 };
		} catch (e) {
			skipped = { list: [], total: 0 };
			toasts.push('Could not read the skipped copies.', 'fail', { body: message(e) });
		}
	}
	async function allowAgain(r: ReleaseView) {
		try {
			await api.del(`/turned-down/${r.id}`);
			toasts.push('Harbor may pick that copy again.', 'ok');
			await loadSkipped();
		} catch (e) {
			toasts.push('That did not work.', 'fail', { body: message(e) });
		}
	}

	$effect(() => {
		if (tab === 'finished' && finished === null && loaded) void loadFinished();
		if (tab === 'skipped' && skipped === null) void loadSkipped();
	});

	onMount(() => {
		void load();
		void checkVpn();
		void readClients();
		let soon: ReturnType<typeof setTimeout> | undefined;
		const later = () => {
			clearTimeout(soon);
			soon = setTimeout(() => void load(), 1200);
		};
		const offs = ['import', 'slot', 'resync'].map((t) => live.on(t, later));
		// "A bit further along" only moves the numbers; anything else reads the list again.
		offs.push(
			live.on('download', (data) => {
				const moved = moveRow(rows, data);
				if (!moved) return later();
				rows = moved;
				now = new Date();
			})
		);
		const ticks = [everyWhileVisible(15_000, () => void load()), everyWhileVisible(60_000, () => void readClients()), everyWhileVisible(300_000, () => void checkVpn())];
		return () => ([...offs, ...ticks].forEach((o) => o()), clearTimeout(soon));
	});

	function href(show: Tab): string {
		const u = new URL(page.url.href);
		if (show === 'now') u.searchParams.delete('show');
		else u.searchParams.set('show', show);
		return u.pathname + u.search;
	}

	// ---------- Actions ----------
	let busy = $state(new Set<string>());
	async function act(key: string, run: () => Promise<unknown>, ok: string) {
		if (busy.has(key)) return;
		busy = new Set([...busy, key]);
		try {
			await run();
			toasts.push(ok, 'ok');
			await load();
		} catch (e) {
			toasts.push('That did not work.', 'fail', { body: plainReason(message(e)).text });
		} finally {
			const n = new Set(busy);
			n.delete(key);
			busy = n;
		}
	}
	// Asked from the download apps themselves, so it is right after a restart or a pause made somewhere else.
	let pausedAll = $state(false);
	async function readClients() {
		if (!manager) return;
		try {
			const on = (await api.get<{ clients: ClientView[] }>('/downloads/clients')).clients.filter((c) => c.controls && c.status);
			pausedAll = on.length > 0 && on.every((c) => c.status!.paused);
		} catch {
			// The button keeps what it last knew.
		}
	}
	async function pauseAll() {
		const pause = !pausedAll;
		await act('all', async () => {
			const r = await api.post<{ clients: ClientView[] }>(pause ? '/downloads/pause-all' : '/downloads/resume-all');
			const bad = r.clients.filter((c) => c.controls && c.error);
			if (bad.length) throw new Error(`${bad[0].name}: ${bad[0].error}`);
			pausedAll = pause;
		}, pause ? 'Every download is paused.' : 'Every download started again.');
	}
	/** One action on a download: Harbor's own by its number, another app's through the download app that holds it. */
	const send = (f: FlowItem, own: string, bulk: string) =>
		f.outside ? api.post(`/downloaders/${f.outside.downloader}/bulk`, { action: bulk, hashes: [f.outside.hash] }) : api.post(`/downloads/${f.id}/${own}`, {});
	const mayAct = (f: FlowItem) => manager && (f.canAct || !!f.outside);
	const first = (f: FlowItem) => void act(f.key, () => send(f, 'top', 'top'), `${f.name} is first in line now.`);
	const pause = (f: FlowItem) => void act(f.key, () => (f.paused ? send(f, 'resume', 'start') : send(f, 'pause', 'pause')), f.paused ? `${f.name} started again.` : `${f.name} is paused.`);
	function flowMenu(f: FlowItem): MenuItem[] {
		return [
			{ label: 'Do this first', icon: 'arrowUpRight', onselect: () => first(f) },
			...(f.outside ? [] : [{ label: 'Get another copy', icon: 'refresh' as const, onselect: () => void act(f.key, () => api.post(`/downloads/${f.id}/mark-failed`), `Harbor is getting another copy of ${f.name}.`) }]),
			...(f.titleId ? [{ label: 'Open its page', icon: 'arrowUpRight' as const, href: to(`/library/${f.titleId}`) }] : []),
			{ label: 'All the details (old page)', icon: 'list', href: to(`/downloads?old=1`) }
		];
	}

	// ---------- Speed limits ----------
	let limitOpen = $state(false);
	let clients = $state<ClientView[]>([]);
	let limits = $state<Record<number, number>>({});
	let limitErr = $state('');
	const MB = 1_000_000;
	async function openLimits() {
		limitOpen = true;
		limitErr = '';
		try {
			const r = await api.get<{ clients: ClientView[] }>('/downloads/clients');
			clients = r.clients.filter((c) => c.controls && !!c.status);
			limits = Object.fromEntries(clients.map((c) => [c.id, +((c.status?.speed_limit ?? 0) / MB).toFixed(1)]));
		} catch (e) {
			limitErr = message(e);
		}
	}
	async function saveLimits(e: SubmitEvent) {
		e.preventDefault();
		try {
			for (const c of clients) await api.put(`/downloaders/${c.id}/speed-limit`, { down: Math.round(Math.max(0, limits[c.id] || 0) * MB), up: c.status?.up_limit ?? 0 });
			limitOpen = false;
			toasts.push('Speed limit saved.', 'ok');
		} catch (err) {
			limitErr = message(err);
		}
	}

	const finishedDays = $derived(byDayGroups(finished ?? [], now));
	const says = $derived.by(() => {
		if (!loaded) return 'Reading the downloads…';
		if (pausedAll) return 'Everything is paused. Nothing comes in until you start again.';
		const n = flow.coming.length;
		if (!n) return flow.next.length ? 'Nothing is downloading. A few are waiting their turn.' : 'Nothing is on the way';
		return doneAt && !down.length ? `${n} on the way, all here by about ${whenHere(doneAt, now)}` : `${n} on the way`;
	});
	const TABS: { id: Tab; label: string }[] = [{ id: 'now', label: 'Now' }, { id: 'problems', label: 'Problems' }, { id: 'finished', label: 'Finished' }, { id: 'skipped', label: 'Skipped copies' }];
	const big = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);
	const pageOf = (id: number) => (id ? to(`/library/${id}`) : undefined);
</script>

{#snippet nm(name: string, what: string)}<b>{name}{#if what}{' '}<span>{what}</span>{/if}</b>{/snippet}

{#snippet stuck(p: ProblemItem)}
	{@const page = fixPage(p)}
	<article class="stuck" data-testid="harbor-problem-row">
		<button type="button" class="cover" onclick={() => (open = p)} aria-label="What happened to {p.name}"><HarborTide src={p.art} name={p.name} dim width={84} /></button>
		<div class="words">
			{@render nm(p.name, p.what)}
			<small>{KIND_ONE[p.kind]}{p.who ? `, ${p.who.split(/[,;]/)[0].trim()} asked` : ''}</small>
			<small class="bad">{big(p.reason)}</small>
		</div>
		{#if manager}
			<div class="hb-acts">
				{#if page}<a class="hb-btn y" href={page}>{p.fix.label}</a>
				{:else if p.fix.action === 'choose'}<button type="button" class="hb-btn y" onclick={() => (open = p)}>{p.fix.label}</button>
				{:else}<button type="button" class="hb-btn y" onclick={() => fixes.fix(p)}>{p.fix.label}</button>{/if}
				<button type="button" class="hb-btn q" onclick={() => fixes.wait(p)}>Keep looking</button>
			</div>
		{/if}
	</article>
{/snippet}

{#snippet moves(f: FlowItem)}
	{@const secs = f.eta && f.eta > 0 && !f.paused && !pausedAll ? f.eta : 0}
	<div class="dl" data-testid="harbor-coming-row">
		<a class="cover" href={pageOf(f.titleId)} tabindex="-1" aria-hidden="true"><HarborTide src={f.art} name={f.name} progress={f.progress} width={78} /></a>
		<div class="words">
			{#if f.titleId}<a href={pageOf(f.titleId)}>{@render nm(f.name, f.what)}</a>{:else}{@render nm(f.name, f.what)}{/if}
			<small>{[KIND_ONE[f.kind], f.why, f.line].filter(Boolean).join(', ')}</small>
			<small>{f.done || `${Math.round(f.progress * 100)}%`}{f.speed && !f.paused ? `, ${f.speed}` : ''}</small>
		</div>
		<div class="eta">
			<strong>{f.paused || pausedAll ? 'Paused' : f.left ? big(f.left.replace(/ left$/, '')) : 'No time yet'}</strong>
			{#if secs}<span>here {secs < 86_400 ? 'at ' : ''}{whenHere(new Date(now.getTime() + secs * 1000), now)}</span>{/if}
		</div>
		{#if mayAct(f)}
			<div class="tools">
				<button type="button" class="hb-ib" aria-label={f.paused ? `Start ${f.name}` : `Pause ${f.name}`} title={f.paused ? 'Start' : 'Pause'} disabled={busy.has(f.key)} onclick={() => pause(f)}><Icon name={f.paused ? 'play' : 'pause'} size={19} /></button>
				<Menu label="More for {f.name}" items={flowMenu(f)} width={220} />
			</div>
		{/if}
	</div>
{/snippet}

<svelte:head><title>Downloads · Harbor</title></svelte:head>

<section class="hd" data-testid="harbor-downloads">
	<header>
		<div>
			<h1>Downloads</h1>
			<p>{says}</p>
		</div>
		{#if manager}
			<div class="hb-links">
				<button type="button" class="hb-btn" class:y={pausedAll} disabled={busy.has('all')} onclick={() => void pauseAll()}><Icon name={pausedAll ? 'play' : 'pause'} size={17} />{pausedAll ? 'Start again' : 'Pause all'}</button>
				<button type="button" class="hb-btn" onclick={() => void openLimits()}><Icon name="gauge" size={17} />Speed limits</button>
			</div>
		{/if}
	</header>

	<div class="facts">
		<div><span>Speed</span><b>{speed ? rate(speed) : 'Nothing moving'}</b></div>
		{#if session.can('settings') || down.length}<div title={vpn.why}><span>VPN</span><b class={vpn.tone}>{vpn.words}</b></div>{/if}
		{#if manager && freeBytes != null}<div><span>Space left</span><b>{spaceShort(freeBytes)}</b></div>{/if}
	</div>

	<nav class="hb-tabs" aria-label="Downloads">
		{#each TABS as x (x.id)}<a href={href(x.id)} aria-current={tab === x.id ? 'page' : undefined}>{x.label}{#if x.id === 'problems' && problems.length}<em>{problems.length}</em>{/if}</a>{/each}
	</nav>

	{#if failed && !rows.length}
		<div class="hb-empty"><b>Harbor could not read the downloads</b>{failed} <button type="button" class="hb-btn" onclick={() => void load()}>Try again</button></div>
	{:else if tab === 'now' || tab === 'problems'}
		{#if problems.length}
			<h2 class="hb-sect">Stuck<small>Harbor needs a decision</small></h2>
			<div class="cards">{#each problems as p (p.key)}{@render stuck(p)}{/each}</div>
		{:else if tab === 'problems' && loaded}
			<div class="hb-empty"><b>No problems</b>Anything Harbor cannot sort out by itself shows up here.</div>
		{/if}

		{#if tab === 'now'}
			{#each groups as g (g.by)}
				<h2 class="hb-sect">{g.by === 'Harbor' ? 'Coming in' : `Started by ${g.by}`}{#if g.by !== 'Harbor'}<small>Harbor watches these too</small>{/if}</h2>
				<section class="hb-deck">
					{#each g.items as f (f.key)}{@render moves(f)}{:else}
						<div class="hb-empty">{#if loaded}<b>Harbor is not downloading anything</b>Approve a request and it starts here.{:else}Reading the downloads…{/if}</div>
					{/each}
				</section>
			{/each}

			{#if flow.next.length}
				<h2 class="hb-sect">Next up</h2>
				<section class="hb-deck">
					{#each flow.next as f (f.key)}
						<div class="hb-row">
							<a class="c" href={pageOf(f.titleId)} tabindex="-1" aria-hidden="true"><HarborTide src={f.art} name={f.name} dim={f.step !== 'Filing'} width={50} /></a>
							<div class="g">{@render nm(f.name, f.what)}<small>{f.stepLine}</small></div>
						</div>
					{/each}
				</section>
			{/if}
		{/if}

		{#if kept.length}
			<h2 class="hb-sect">Still looking for a copy</h2>
			<section class="hb-deck">
				{#each kept as p (p.key)}
					<div class="hb-row">
						<button type="button" class="c" onclick={() => (open = p)} aria-label="What happened to {p.name}"><HarborTide src={p.art} name={p.name} dim width={50} /></button>
						<div class="g">{@render nm(p.name, p.what)}<small>{nextWords(p.retryAt, now)}</small></div>
						{#if manager}<button type="button" class="hb-btn q" onclick={() => (open = p)}>Choose a copy</button>{/if}
					</div>
				{/each}
			</section>
		{/if}
	{:else if tab === 'finished'}
		{#if finished === null}
			<p class="hb-empty">Reading…</p>
		{:else if !finished.length}
			<div class="hb-empty"><b>Nothing arrived in the last {stretch * FINISHED_DAYS} days</b>New files show up here as they land.</div>
		{:else}
			{#each finishedDays as g (g.day)}
				<h2 class="hb-sect">{g.label}</h2>
				<section class="hb-deck">
					{#each g.items as l (l.key)}
						{@const t = l.titleId ? titles.get(l.titleId) : undefined}
						<div class="hb-row">
							<a class="c" href={pageOf(l.titleId ?? 0)} tabindex="-1" aria-hidden="true"><HarborTide src={t?.artwork?.[0]} name={l.head} width={50} /></a>
							<div class="g"><b>{l.head}</b><small>{l.sub.replaceAll(' · ', ', ')}</small></div>
							<time>{clockWords(new Date(l.at))}</time>
						</div>
					{/each}
				</section>
			{/each}
		{/if}
		{#if finished}<p class="mid"><button type="button" class="hb-btn q" onclick={() => ((stretch += 1), void loadFinished())}>Show older</button></p>{/if}
	{:else}
		<h2 class="hb-sect">Copies Harbor will not use again</h2>
		{#if skipped === null}
			<p class="hb-empty">Reading…</p>
		{:else if !skipped.list.length}
			<div class="hb-empty"><b>No skipped copies</b>A copy Harbor turned down, or one you blocked, is listed here.</div>
		{:else}
			<section class="hb-deck">
				{#each skipped.list as r (r.id)}
					<div class="hb-row ask">
						<div class="g">{@render nm(r.title_name ?? 'A copy', epShort(r.episode))}<small class="bad">{r.turned_down_for || r.reasons?.[0]?.text || 'Turned down'}</small><small class="file">{r.name}</small></div>
						{#if manager}<button type="button" class="hb-btn q" onclick={() => void allowAgain(r)}>Allow it again</button>{/if}
					</div>
				{/each}
			</section>
			{#if skipped.total > skipped.list.length}<p class="mid"><button type="button" class="hb-btn q" onclick={() => ((skipLimit += 50), void loadSkipped())}>Show {skipped.total - skipped.list.length} more</button></p>{/if}
		{/if}
	{/if}
	<p class="old"><a href={to('/downloads?old=1')}>Open the old Downloads page</a> for every detail and setting.</p>
</section>

<HarborProblemDrawer bind:problem={open} {fixes} />

<Sheet bind:open={limitOpen} title="Speed limits" size="sm">
	<form class="limits" onsubmit={saveLimits}>
		{#if limitErr}<p class="bad">{limitErr}</p>{/if}
		{#each clients as c (c.id)}
			<label><span>{c.name}</span><span class="lin"><input type="number" min="0" step="0.5" bind:value={limits[c.id]} /> MB/s</span></label>
		{:else}
			{#if !limitErr}<p class="soft">Reading the download apps…</p>{/if}
		{/each}
		<p class="soft">0 means no limit.</p>
		<div class="lact"><button type="button" class="hb-btn q" onclick={() => (limitOpen = false)}>Cancel</button><button type="submit" class="hb-btn y" disabled={!clients.length}>Save</button></div>
	</form>
</Sheet>

<style>
	.hd { min-width: 0; padding-bottom: 48px; font-family: var(--font-ui); color: var(--text); }
	header { display: flex; align-items: flex-start; justify-content: space-between; gap: 16px; flex-wrap: wrap; }
	h1 { margin: 0; font: 500 var(--fs-6)/1.15 var(--font-ui); letter-spacing: -0.015em; }
	header p { margin: 6px 0 0; color: var(--text-muted); font-size: var(--fs-3); }
	.facts { display: flex; flex-wrap: wrap; gap: 10px 34px; margin: 20px 0 22px; }
	.facts span { display: block; color: var(--text-muted); font-size: var(--fs-1); }
	.facts b { font: 500 var(--fs-4)/1.3 var(--font-ui); }
	.good { color: var(--accent-text); }
	.bad { color: var(--fail-text); }
	.soft { margin: 0; color: var(--text-muted); font-size: var(--fs-2); }

	b { font: 500 var(--fs-3)/1.3 var(--font-ui); overflow-wrap: anywhere; }
	b span { color: var(--text-muted); font-weight: 400; }
	.words { min-width: 0; }
	.words small { display: block; margin-top: 2px; font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.words small:not(.bad) { color: var(--text-muted); }
	.words a { color: inherit; text-decoration: none; }
	.words a:hover b { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 3px; }
	.cover { display: block; padding: 0; border: 0; border-radius: var(--r-cover); background: none; color: inherit; }

	.cards { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 330px), 1fr)); gap: 14px; }
	.stuck { display: grid; grid-template-columns: 84px minmax(0, 1fr); align-content: space-between; gap: 14px 15px; padding: 14px; border-radius: var(--r-c); background: var(--surface-1); }
	.stuck .cover { cursor: pointer; align-self: start; }
	.stuck .cover:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.stuck .hb-acts { grid-column: 1 / -1; }
	.stuck .hb-btn { flex: 1; }

	.dl { display: grid; grid-template-columns: 78px minmax(0, 1fr) auto auto; gap: 18px; align-items: center; padding: 14px 0; }
	.dl + .dl { border-top: 1px solid var(--line); }
	.eta { text-align: end; }
	.eta strong { display: block; font: 500 var(--fs-5)/1.2 var(--font-ui); white-space: nowrap; }
	.eta span { color: var(--text-muted); font-size: var(--fs-2); white-space: nowrap; }
	.tools { display: flex; align-items: center; }

	time { flex: none; color: var(--text-muted); font-size: var(--fs-2); }
	.file { overflow-wrap: anywhere; }
	.mid { display: grid; place-items: center; margin: 16px 0 0; }
	.old { margin: 32px 0 0; color: var(--text-muted); font-size: var(--fs-2); }
	.old a { color: var(--accent-text); }
	.limits { display: grid; gap: 14px; font-family: var(--font-ui); }
	.limits label { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
	.limits input { width: 90px; height: 40px; padding: 0 10px; border: 0; border-radius: var(--r-b); background: var(--surface-2); color: var(--text); font: inherit; }
	.lin { display: inline-flex; align-items: center; gap: 8px; color: var(--text-muted); }
	.lact { display: flex; justify-content: flex-end; gap: 10px; }

	@media (max-width: 767px) {
		header .hb-links { width: 100%; }
		header .hb-btn { flex: 1; }
		.facts { gap: 12px 24px; margin: 16px 0 14px; }
		.facts b { font-size: var(--fs-3); }
		.cards { display: flex; overflow-x: auto; margin-inline: calc(-1 * var(--gutter)); padding-inline: var(--gutter); scroll-padding-inline: var(--gutter); scroll-snap-type: x proximity; scrollbar-width: none; }
		.stuck { flex: 0 0 88%; scroll-snap-align: start; }
		.stuck:only-child { flex-basis: 100%; }
		.dl { grid-template-columns: 64px minmax(0, 1fr) auto; gap: 4px 14px; }
		.dl .cover { grid-row: 1 / 3; }
		.dl .words { grid-column: 2 / 4; }
		.eta { grid-column: 2; display: flex; align-items: baseline; flex-wrap: wrap; gap: 0 8px; text-align: start; }
		.eta strong { font-size: var(--fs-3); }
	}
</style>
