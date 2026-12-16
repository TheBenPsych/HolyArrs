<!-- Harbor's Downloads page (redesign 3, part 4; Ben approved batch 5 on
     2026-11-30). Four facts on top (speed, VPN, space, all done by), then
     problems first in red with one fix button each, then Coming in, then
     Next up. Tabs: Now, Problems, Finished (the last 30 days) and Skipped
     copies (the old apps' Blocklist). A problem opens a drawer with the
     story and three choices. Replaces the old apps' Queue and Blocklist. -->
<script lang="ts">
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
	import { sized } from '#lib/core/tmdb-image.ts';
	import type { Decision, DownloadRow, EventPage, EventRecord, LibraryFolder, ReleasePage, ReleaseView, TitleView } from '#lib/core/types.ts';
	import { libraryGrid } from '#lib/mediafiles/index.ts';
	import { plainReason } from '#lib/core/plain.ts';
	import HarborProblemDrawer from './HarborProblemDrawer.svelte';
	import { KIND_LOOK } from './library.ts';
	import { spaceShort } from './home.ts';
	import {
		FINISHED_DAYS, KIND_ONE, allDoneBy, byDayGroups, clockWords, flowItems, historyLine, problemItems, rate,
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
	let speed = $state(0);
	let health = $state<ClientHealth[]>([]);
	let freeBytes = $state<number | null>(null);
	let loaded = $state(false);
	let failed = $state('');
	let now = $state(new Date());
	let open = $state<ProblemItem | null>(null);

	// ---------- Wait: hidden until Harbor's next try (this device) ----------
	const WAIT_KEY = 'harbor.downloads.waiting';
	let waiting = $state<Record<string, number>>({});
	function readWaiting(): Record<string, number> {
		try {
			const v = JSON.parse(localStorage.getItem(WAIT_KEY) ?? '{}') as Record<string, number>;
			const t = Date.now();
			return Object.fromEntries(Object.entries(v).filter(([, until]) => until > t));
		} catch {
			return {};
		}
	}
	function wait(p: ProblemItem) {
		const until = p.retryAt && Date.parse(p.retryAt) > Date.now() ? Date.parse(p.retryAt) + 10 * 60_000 : Date.now() + 12 * 3_600_000;
		waiting = { ...waiting, [p.key]: until };
		try {
			localStorage.setItem(WAIT_KEY, JSON.stringify(waiting));
		} catch {
			// Private windows: it lasts this visit.
		}
	}

	const allProblems = $derived(problemItems(rows, decisions, titles, now.getTime()));
	const problems = $derived(allProblems.filter((p) => !waiting[p.key]));
	const flow = $derived(flowItems(rows, new Set(allProblems.map((p) => p.key)), titles));
	const etas = $derived(rows.filter((r) => flow.coming.some((c) => c.id === r.id)).map((r) => r.eta ?? 0));
	const doneBy = $derived(allDoneBy(flow.coming, etas, now));
	const vpnBad = $derived(health.filter((c) => c.health === 'offline' || c.health === 'degraded'));
	const vpnWords = $derived(!health.length ? (loaded ? 'No download app' : '–') : vpnBad.length ? 'Not answering' : 'On');

	async function load() {
		try {
			const [v, d, ts, f] = await Promise.all([
				api.get<{ downloads: DownloadRow[]; totals?: { speed: number }; clients?: ClientHealth[] }>(manager ? '/downloads/view?limit=100' : '/downloads/view?asked=1'),
				manager ? api.get<{ items: Decision[] }>('/needs-decision').catch(() => ({ items: [] as Decision[] })) : Promise.resolve({ items: [] as Decision[] }),
				titles.size ? Promise.resolve(null) : libraryGrid().catch(() => [] as TitleView[]),
				manager ? api.get<{ library_folders: LibraryFolder[] }>('/library-folders').catch(() => null) : Promise.resolve(null)
			]);
			rows = v.downloads ?? [];
			speed = v.totals?.speed ?? rows.reduce((n, r) => n + (r.speed || 0), 0);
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
	async function loadFinished() {
		const from = new Date(Date.now() - FINISHED_DAYS * 86_400_000).toISOString().slice(0, 10);
		try {
			const r = await api.get<EventPage>(`/events?kind=import_done,import_partly_done,file_replaced&from=${from}&limit=300`);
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
		waiting = readWaiting();
		void load();
		let soon: ReturnType<typeof setTimeout> | undefined;
		const later = () => {
			clearTimeout(soon);
			soon = setTimeout(() => void load(), 1200);
		};
		const offs = ['download', 'import', 'slot', 'resync'].map((t) => live.on(t, later));
		const tick = setInterval(() => void load(), 15_000);
		return () => (offs.forEach((o) => o()), clearInterval(tick), clearTimeout(soon));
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
	function fix(p: ProblemItem) {
		switch (p.fix.action) {
			case 'another':
				return void act(p.key, () => api.post(`/downloads/${p.downloadId}/mark-failed`), `Harbor is getting another copy of ${p.name}.`);
			case 'look':
				return void act(p.key, () => api.post(`/needs-decision/${p.slotId}/decide`, { action: 'search' }), `Harbor is looking for ${p.name} again.`);
			case 'import':
				return void act(p.key, () => api.post(`/downloads/${p.downloadId}/import`), `Harbor is trying ${p.name} again.`);
			case 'resume':
				return void act(p.key, () => api.post(`/downloads/${p.downloadId}/resume`), `${p.name} started again.`);
		}
	}
	const fixHref = (p: ProblemItem) => (p.fix.action === 'choose' ? to(`/library/${p.titleId}?tab=library`) : p.fix.action === 'tower' ? to('/tower') : null);

	let pausedAll = $state(false);
	async function pauseAll() {
		const pause = !pausedAll;
		await act('all', async () => {
			const r = await api.post<{ clients: ClientView[] }>(pause ? '/downloads/pause-all' : '/downloads/resume-all');
			const bad = r.clients.filter((c) => c.controls && c.error);
			if (bad.length) throw new Error(`${bad[0].name}: ${bad[0].error}`);
			pausedAll = pause;
		}, pause ? 'Every download is paused.' : 'Every download started again.');
	}
	function flowMenu(f: FlowItem): MenuItem[] {
		return [
			{ label: 'Do this first', icon: 'arrowUpRight', onselect: () => void act(f.key, () => api.post(`/downloads/${f.id}/top`, {}), `${f.name} is first in line now.`) },
			{ label: 'Get another copy', icon: 'refresh', onselect: () => void act(f.key, () => api.post(`/downloads/${f.id}/mark-failed`), `Harbor is getting another copy of ${f.name}.`) },
			...(f.titleId ? [{ label: 'Open its page', icon: 'arrowUpRight' as const, href: to(`/library/${f.titleId}`) }] : []),
			{ label: 'All the details (old page)', icon: 'list', href: to(`/downloads?old=1`) }
		];
	}
	function pause(f: FlowItem) {
		void act(f.key, () => api.post(`/downloads/${f.id}/${f.paused ? 'resume' : 'pause'}`), f.paused ? `${f.name} started again.` : `${f.name} is paused.`);
	}
	function problemMenu(p: ProblemItem): MenuItem[] {
		return [
			{ label: 'See what happened', icon: 'info', onselect: () => (open = p) },
			...(p.titleId ? [{ label: 'Open its page', icon: 'arrowUpRight' as const, href: to(`/library/${p.titleId}`) }] : [])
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
	const nowCount = $derived(flow.coming.length + flow.next.length);
</script>

{#snippet art(src: string | undefined, w: number)}
	{#if src}<img class="art" style:width="{w}px" style:height="{Math.round(w * 1.5)}px" src={sized(src, 'poster', 92)} alt="" loading="lazy" decoding="async" />{:else}<span class="art blank" style:width="{w}px" style:height="{Math.round(w * 1.5)}px"></span>{/if}
{/snippet}
{#snippet kindTag(k: keyof typeof KIND_ONE)}
	<span class="kt" style:--c={KIND_LOOK[k].color}><i></i>{KIND_ONE[k]}</span>
{/snippet}
{#snippet problemRow(p: ProblemItem)}
	<div class="prow" data-testid="harbor-problem-row">
		<button type="button" class="pr-open" onclick={() => (open = p)} aria-label="What happened to {p.name}">{@render art(p.art, 46)}</button>
		<button type="button" class="pr-main" onclick={() => (open = p)}>
			<span class="nm">{p.name} {@render kindTag(p.kind)}</span>
			<span class="bad">{p.what ? `${p.what} · ` : ''}{p.reason}</span>
		</button>
		{#if fixHref(p)}
			<a class="btn sm" href={fixHref(p)}>{p.fix.label}</a>
		{:else}
			<button type="button" class="btn sm" disabled={busy.has(p.key)} onclick={() => fix(p)}>{busy.has(p.key) ? 'Working…' : p.fix.label}</button>
		{/if}
		<button type="button" class="btn sm see" onclick={() => (open = p)}>See</button>
		<Menu label="More for {p.name}" items={problemMenu(p)} width={210} />
	</div>
{/snippet}

<svelte:head><title>Downloads · Harbor</title></svelte:head>

<section class="hd" data-testid="harbor-downloads">
	<header class="hd-head">
		<span class="hd-ico" aria-hidden="true"><Icon name="download" size={22} /></span>
		<h1>Downloads</h1>
		<span class="grow"></span>
		{#if manager}
			<button type="button" class="btn" disabled={busy.has('all')} onclick={() => void pauseAll()}><Icon name={pausedAll ? 'play' : 'pause'} size={16} />{pausedAll ? 'Start all' : 'Pause all'}</button>
			<button type="button" class="btn hide-phone" onclick={() => void openLimits()}><Icon name="sliders" size={16} />Speed limits</button>
		{/if}
	</header>

	<nav class="hd-tabs" aria-label="Downloads">
		<a href={href('now')} class:on={tab === 'now'} aria-current={tab === 'now' ? 'page' : undefined}>Now{#if loaded && nowCount}<b class="blue">{nowCount}</b>{/if}</a>
		<a href={href('problems')} class:on={tab === 'problems'} aria-current={tab === 'problems' ? 'page' : undefined}>Problems{#if problems.length}<b class="red">{problems.length}</b>{/if}</a>
		<a href={href('finished')} class:on={tab === 'finished'} aria-current={tab === 'finished' ? 'page' : undefined}>Finished</a>
		<a href={href('skipped')} class:on={tab === 'skipped'} aria-current={tab === 'skipped' ? 'page' : undefined}>Skipped copies</a>
	</nav>

	{#if tab === 'now' || tab === 'problems'}
		<div class="facts">
			<div class="fact"><span class="fi"><Icon name="download" size={18} /></span><div><small>Speed</small><b>{speed ? `${rate(speed)} down` : 'Nothing moving'}</b></div></div>
			<div class="fact"><span class="fi"><Icon name="shield" size={18} /></span><div><small>VPN</small><b class:badtxt={vpnBad.length} class:oktxt={!vpnBad.length && health.length}>{vpnWords}</b></div></div>
			{#if manager}<div class="fact hide-phone"><span class="fi"><Icon name="folder" size={18} /></span><div><small>Download space</small><b>{freeBytes != null ? `${spaceShort(freeBytes)} free` : '–'}</b></div></div>{/if}
			<div class="fact hide-phone"><span class="fi"><Icon name="clock" size={18} /></span><div><small>All done by</small><b>{vpnBad.length ? 'paused' : doneBy}</b></div></div>
		</div>
	{/if}

	{#if failed && !rows.length}
		<div class="empty"><p>Harbor could not read the downloads: {failed}</p><button type="button" class="btn" onclick={() => void load()}>Try again</button></div>
	{:else if tab === 'now' || tab === 'problems'}
		{#if problems.length}
			<h2 class="sec red">Needs a look</h2>
			<div class="box problems">{#each problems as p (p.key)}{@render problemRow(p)}{/each}</div>
		{:else if tab === 'problems' && loaded}
			<p class="empty">No problems. Everything is moving.</p>
		{/if}

		{#if tab === 'now'}
			<h2 class="sec">Coming in</h2>
			{#if flow.coming.length}
				<div class="box">
					{#each flow.coming as f (f.key)}
						<div class="frow" data-testid="harbor-coming-row">
							<a class="fa" href={f.titleId ? to(`/library/${f.titleId}`) : undefined}>{@render art(f.art, 46)}</a>
							<div class="fmain">
								<span class="ftop"><b>{f.name}</b><span class="muted hide-phone">{f.line}</span>{@render kindTag(f.kind)}<span class="right">{f.paused ? 'Paused' : f.left}</span></span>
								<span class="bar" style:--c={KIND_LOOK[f.kind].color}><i style:width="{Math.round(f.progress * 100)}%"></i></span>
								<span class="fbot"><span class="muted"><span class="show-phone">{f.line}&nbsp;·&nbsp;</span>{f.done}{#if f.speed}<span class="sp">{f.speed}</span>{/if}</span><span class="right muted hide-phone">{f.why}</span></span>
							</div>
							{#if manager && f.canAct}
								<button type="button" class="ib hide-phone" aria-label={f.paused ? `Start ${f.name}` : `Pause ${f.name}`} disabled={busy.has(f.key)} onclick={() => pause(f)}><Icon name={f.paused ? 'play' : 'pause'} size={16} /></button>
								<Menu label="More for {f.name}" items={flowMenu(f)} width={220} />
							{/if}
						</div>
					{/each}
				</div>
			{:else if loaded}
				<p class="empty">Nothing is downloading right now.</p>
			{/if}

			{#if flow.next.length}
				<h2 class="sec">Next up</h2>
				<div class="box">
					{#each flow.next as f (f.key)}
						<div class="frow next">
							<a class="fa" href={f.titleId ? to(`/library/${f.titleId}`) : undefined}>{@render art(f.art, 46)}</a>
							<div class="fmain">
								<span class="ftop"><b>{f.name}</b>{@render kindTag(f.kind)}</span>
								<span class="muted">{f.stepLine}</span>
							</div>
							<span class="step" class:filing={f.step === 'Filing'}><i></i>{f.step}</span>
						</div>
					{/each}
				</div>
			{/if}
		{/if}
	{:else if tab === 'finished'}
		<p class="note">Everything that arrived in the last {FINISHED_DAYS} days. Older ones are in <a href={to('/downloads/history')}>History</a>.</p>
		{#if finished === null}
			<p class="empty">Reading…</p>
		{:else if !finished.length}
			<p class="empty">Nothing arrived in the last {FINISHED_DAYS} days.</p>
		{:else}
			{#each finishedDays as g (g.day)}
				<h2 class="sec">{g.label}</h2>
				<div class="box">
					{#each g.items as l (l.key)}
						<div class="hrow">
							<span class="hi {l.tone}"><Icon name={l.icon === 'arrow' ? 'upload' : 'check'} size={15} /></span>
							<div class="fmain"><b>{l.head}</b>{#if l.sub}<span class="muted">{l.sub}</span>{/if}</div>
							{#if l.kind}<span class="hide-phone">{@render kindTag(l.kind)}</span>{/if}
							<time class="muted">{clockWords(new Date(l.at))}</time>
						</div>
					{/each}
				</div>
			{/each}
		{/if}
	{:else if tab === 'skipped'}
		<p class="note">Copies Harbor turned down, so it never picks them again. Allow one again if it was turned down by mistake.</p>
		{#if skipped === null}
			<p class="empty">Reading…</p>
		{:else if !skipped.list.length}
			<p class="empty">No skipped copies.</p>
		{:else}
			<div class="box">
				{#each skipped.list as r (r.id)}
					<div class="hrow">
						<span class="hi fail"><Icon name="x" size={15} /></span>
						<div class="fmain"><b>{r.title_name ?? 'A copy'}{r.episode ? ` ${r.episode}` : ''}</b><span class="muted rel">{r.name}</span><span class="badtxt small">{r.turned_down_for || r.reasons?.[0]?.text || 'Turned down'}</span></div>
						<time class="muted hide-phone">{new Date(r.created_at).toLocaleDateString('en-US', { month: 'short', day: 'numeric' })}</time>
						{#if manager}<button type="button" class="btn sm" onclick={() => void allowAgain(r)}>Allow again</button>{/if}
					</div>
				{/each}
			</div>
			{#if skipped.total > skipped.list.length}<div class="more"><button type="button" class="btn" onclick={() => ((skipLimit += 50), void loadSkipped())}>Show more ({skipped.total - skipped.list.length} left)</button></div>{/if}
		{/if}
	{/if}
	<p class="old"><a href={to('/downloads?old=1')}>Open the old Downloads page</a> for every detail and setting.</p>
</section>

<HarborProblemDrawer bind:problem={open} onwait={wait} onchanged={() => void load()} />

<Sheet bind:open={limitOpen} title="Speed limits" size="sm">
	<form class="limits" onsubmit={saveLimits}>
		{#if limitErr}<p class="badtxt">{limitErr}</p>{/if}
		{#each clients as c (c.id)}
			<label><span>{c.name}</span><span class="lin"><input type="number" min="0" step="0.5" bind:value={limits[c.id]} /> MB/s</span></label>
		{:else}
			{#if !limitErr}<p class="muted">Reading the download apps…</p>{/if}
		{/each}
		<p class="muted small">0 means no limit.</p>
		<div class="lact"><button type="button" class="btn" onclick={() => (limitOpen = false)}>Cancel</button><button type="submit" class="btn primary" disabled={!clients.length}>Save</button></div>
	</form>
</Sheet>

<style>
	.hd { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; min-width: 0; padding: 24px clamp(16px, 3vw, 48px) 64px; font-family: var(--font-ui); color: var(--text); }
	.grow { flex: 1; }
	.hd-head { display: flex; align-items: center; gap: 12px; }
	.hd-ico { width: 44px; height: 44px; display: grid; place-items: center; border-radius: var(--r-b); background: color-mix(in srgb, var(--sea-downloads) 16%, transparent); color: var(--sea-downloads); }
	.hd-head h1 { margin: 0; font: 600 var(--fs-6)/1.15 var(--font-ui); letter-spacing: -0.01em; }
	.btn { display: inline-flex; align-items: center; gap: 7px; height: 40px; padding: 0 16px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: var(--surface-2); color: var(--text); font: 500 var(--fs-2)/1 var(--font-ui); text-decoration: none; white-space: nowrap; cursor: pointer; flex: none; }
	.btn:hover:not(:disabled) { background: var(--surface-3); }
	.btn:disabled { opacity: 0.55; cursor: default; }
	.btn.sm { height: 36px; padding: 0 14px; background: transparent; }
	.btn.primary { background: var(--accent-fill); border-color: transparent; color: var(--accent-ink); font-weight: 600; }
	.btn:focus-visible, .hd-tabs a:focus-visible, .ib:focus-visible, .pr-main:focus-visible, .pr-open:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.hd-tabs { display: flex; gap: 28px; border-bottom: 1px solid var(--line); overflow-x: auto; scrollbar-width: none; }
	.hd-tabs a { flex: none; display: flex; align-items: center; gap: 8px; padding: 6px 0 14px; border-bottom: 2px solid transparent; margin-bottom: -1px; color: var(--text-muted); font: 500 var(--fs-3)/1 var(--font-ui); text-decoration: none; }
	.hd-tabs a.on { color: var(--text); border-bottom-color: var(--text); }
	.hd-tabs b { min-width: 22px; height: 22px; padding: 0 6px; display: grid; place-items: center; border-radius: var(--r-b); font: 600 var(--fs-1)/1 var(--font-ui); }
	.hd-tabs b.blue { background: var(--sea-downloads); color: #04202c; }
	.hd-tabs b.red { background: var(--fail); color: #fff; }
	.facts { display: flex; gap: 14px; flex-wrap: wrap; }
	.fact { display: flex; align-items: center; gap: 12px; min-width: 200px; padding: 12px 18px 12px 14px; border: 1px solid var(--line); border-radius: var(--r-c); background: var(--surface-1); }
	.fact div { display: grid; gap: 3px; }
	.fact small { color: var(--text-muted); font-size: var(--fs-2); }
	.fact b { font-weight: 600; font-size: var(--fs-3); white-space: nowrap; }
	.fi { width: 34px; height: 34px; display: grid; place-items: center; border-radius: var(--r-b); background: var(--surface-3); color: var(--text-muted); }
	.oktxt { color: var(--ok-text); }
	.badtxt { color: var(--fail-text); }
	.sec { margin: 8px 0 -4px; color: var(--text-muted); font: 600 var(--fs-2)/1 var(--font-ui); letter-spacing: 0.12em; text-transform: uppercase; }
	.sec.red { color: var(--fail-text); }
	.box { border: 1px solid var(--line); border-radius: var(--r-c); overflow: hidden; background: var(--surface-1); }
	.box.problems { background: color-mix(in srgb, var(--fail) 5%, var(--surface-1)); }
	.box > * + * { border-top: 1px solid var(--line); }
	.prow, .frow, .hrow { display: flex; align-items: center; gap: 16px; padding: 14px 18px; min-height: 72px; }
	.pr-open, .pr-main { border: 0; background: none; padding: 0; color: inherit; font: inherit; text-align: left; cursor: pointer; border-radius: var(--r-s); }
	.pr-main { flex: 1; min-width: 0; display: grid; gap: 5px; }
	.nm { display: flex; align-items: center; gap: 10px; font-weight: 500; font-size: var(--fs-3); }
	.bad { color: var(--fail-text); font-size: var(--fs-3); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.btn.see { display: none; }
	.art { display: block; border-radius: var(--r-s); object-fit: cover; background: var(--surface-3); flex: none; }
	.kt { display: inline-flex; align-items: center; gap: 6px; color: var(--c); font: 500 var(--fs-2)/1 var(--font-ui); white-space: nowrap; }
	.kt i { width: 7px; height: 7px; border-radius: 50%; background: var(--c); }
	.fa { flex: none; }
	.fmain { flex: 1; min-width: 0; display: grid; gap: 7px; }
	.ftop, .fbot { display: flex; align-items: baseline; gap: 10px; min-width: 0; }
	.ftop b { font-weight: 500; font-size: var(--fs-3); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.ftop .muted { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.muted { color: var(--text-muted); font-size: var(--fs-3); }
	.right { margin-left: auto; white-space: nowrap; }
	.sp { margin-left: 18px; }
	.bar { display: block; height: 6px; border-radius: var(--r-s); background: var(--surface-3); overflow: hidden; }
	.bar i { display: block; height: 100%; background: var(--c); border-radius: var(--r-s); }
	.ib { width: 34px; height: 34px; display: grid; place-items: center; border: 0; border-radius: var(--r-b); background: transparent; color: var(--text-muted); cursor: pointer; flex: none; }
	.ib:hover { background: var(--surface-2); color: var(--text); }
	.step { display: inline-flex; align-items: center; gap: 8px; color: var(--text-muted); font-size: var(--fs-3); white-space: nowrap; }
	.step i { width: 8px; height: 8px; border-radius: 50%; background: var(--text-faint); }
	.step.filing { color: var(--sea-home); }
	.step.filing i { background: var(--sea-home); }
	.hi { width: 34px; height: 34px; flex: none; display: grid; place-items: center; border-radius: var(--r-b); background: var(--surface-3); color: var(--text-muted); }
	.hi.ok { background: color-mix(in srgb, var(--ok) 18%, transparent); color: var(--ok-text); }
	.hi.info { background: color-mix(in srgb, var(--sea-home) 18%, transparent); color: var(--sea-home); }
	.hi.fail { background: color-mix(in srgb, var(--fail) 18%, transparent); color: var(--fail-text); }
	.hrow b { font-weight: 500; font-size: var(--fs-3); }
	.rel { font-size: var(--fs-2); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.small { font-size: var(--fs-2); }
	.note { margin: 0; color: var(--text-muted); font-size: var(--fs-3); }
	.note a, .old a { color: var(--accent-text, var(--sea-home)); }
	.old { margin: 12px 0 0; color: var(--text-faint); font-size: var(--fs-2); }
	.empty { display: grid; justify-items: start; gap: 10px; margin: 8px 0; color: var(--text-muted); font-size: var(--fs-3); }
	.more { display: grid; place-items: center; }
	.limits { display: grid; gap: 14px; font-family: var(--font-ui); }
	.limits label { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
	.limits input { width: 90px; height: 36px; padding: 0 10px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: var(--surface-1); color: var(--text); font: inherit; }
	.lin { display: inline-flex; align-items: center; gap: 8px; color: var(--text-muted); }
	.lact { display: flex; justify-content: flex-end; gap: 10px; }
	.show-phone { display: none; }
	@media (max-width: 767px) {
		.hd-ico, .hide-phone { display: none !important; }
		.show-phone { display: inline; }
		.hd-head h1 { font-size: var(--fs-5); }
		.hd-tabs { gap: 20px; }
		.hd-tabs a { font-size: var(--fs-3); }
		.facts { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
		.fact { min-width: 0; padding: 12px 14px; }
		.fi { display: none; }
		.prow, .frow, .hrow { padding: 12px 14px; gap: 12px; }
		.prow .btn.sm:not(.see) { display: none; }
		.btn.see { display: inline-flex; }
		.bad { white-space: normal; }
		.sec { margin-top: 4px; }
	}
</style>
