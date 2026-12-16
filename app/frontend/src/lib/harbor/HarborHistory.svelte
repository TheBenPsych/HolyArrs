<!-- Harbor's History page (redesign 3, part 4; Ben approved batch 5 on
     2026-11-30). What happened, as plain sentences grouped by day, with
     quick filters, a find box and the Recycle bin (files kept 7 days).
     Anything still in the recycle bin has Put it back. Replaces the old
     apps' History pages; HolyArrs's full History stays at ?old=1. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import Icon, { type IconName } from '#lib/ui/Icon.svelte';
	import Menu, { type MenuItem } from '#lib/ui/Menu.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { live } from '#lib/core/live.svelte.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import type { EventPage, EventRecord, TitleView } from '#lib/core/types.ts';
	import { libraryGrid, type HeldFile } from '#lib/mediafiles/index.ts';
	import { KIND_LOOK } from './library.ts';
	import { BIN_DAYS, HISTORY_ALL, HISTORY_CHIPS, KIND_ONE, byDayGroups, clockWords, heldForEvent, historyLine, readChip, type HistoryChip, type HistoryLine } from './activity.ts';

	const PAGE = 100;
	const manager = $derived(session.can('manage_library'));
	const chip = $derived<HistoryChip>(readChip(page.url.searchParams.get('only')));

	let events = $state<EventRecord[]>([]);
	let total = $state(0);
	let limit = $state(PAGE);
	let titles = $state(new Map<number, TitleView>());
	let loaded = $state(false);
	let failed = $state('');
	let find = $state('');
	let now = $state(new Date());
	let putBack = $state(new Set<number>());

	async function load() {
		const kinds = chip === 'all' ? HISTORY_ALL : HISTORY_CHIPS.find((c) => c.id === chip)!.kinds;
		try {
			const [p, ts] = await Promise.all([
				api.get<EventPage>(`/events?kind=${kinds.join(',')}&feed=0&limit=${limit}`),
				titles.size ? Promise.resolve(null) : libraryGrid().catch(() => [] as TitleView[])
			]);
			events = p.events ?? [];
			total = p.total ?? events.length;
			if (ts) titles = new Map(ts.map((t) => [t.id, t]));
			failed = '';
		} catch (e) {
			failed = message(e);
		} finally {
			now = new Date();
			loaded = true;
		}
	}
	$effect(() => {
		void chip;
		void limit;
		void load();
	});
	onMount(() => {
		let soon: ReturnType<typeof setTimeout> | undefined;
		const later = () => {
			clearTimeout(soon);
			soon = setTimeout(() => void load(), 2000);
		};
		const offs = [live.on('event', later), live.on('resync', later)];
		return () => (offs.forEach((o) => o()), clearTimeout(soon));
	});

	const lines = $derived.by<HistoryLine[]>(() => {
		const q = find.trim().toLowerCase();
		const all = events.map((e) => historyLine(e, titles, now));
		return q ? all.filter((l) => `${l.head} ${l.sub}`.toLowerCase().includes(q)) : all;
	});
	const days = $derived(byDayGroups(lines, now));

	function chipHref(c: HistoryChip): string {
		const u = new URL(page.url.href);
		if (c === 'all') u.searchParams.delete('only');
		else u.searchParams.set('only', c);
		return u.pathname + u.search;
	}

	const ICON: Record<HistoryLine['icon'], IconName> = { check: 'check', x: 'x', arrow: 'upload', requests: 'requests', subtitle: 'subtitle', folder: 'folder', plus: 'plus', alert: 'alert', clock: 'clock' };

	/** Put it back: the files this event sent to the recycle bin go back where they were. */
	async function undo(l: HistoryLine) {
		const e = events.find((x) => x.ID === l.id);
		if (!e || putBack.has(l.id)) return;
		putBack = new Set([...putBack, l.id]);
		try {
			const r = await api.get<{ files: HeldFile[] }>(`/holding?title_id=${e.TitleID ?? 0}`);
			const files = heldForEvent(r.files ?? [], e);
			if (!files.length) throw new Error('Those files are no longer in the recycle bin.');
			// A better copy that was swapped in trades places with the old one.
			const how = e.Kind === 'file_replaced' ? 'swap' : '';
			const res = await api.post<{ results: { result: string; taken?: boolean }[] }>('/holding/restore', { ids: files.map((f) => f.id), how });
			const bad = res.results.find((x) => x.result !== 'restored');
			if (bad) throw new Error(bad.taken ? 'Another file is in its place now.' : bad.result);
			toasts.push(e.Kind === 'file_replaced' ? 'The old copy is back.' : 'Put back where it was.', 'ok');
			void load();
		} catch (err) {
			toasts.push('Could not put it back.', 'fail', { body: message(err) });
			const n = new Set(putBack);
			n.delete(l.id);
			putBack = n;
		}
	}

	function more(l: HistoryLine): MenuItem[] {
		const items: MenuItem[] = [];
		if (l.titleId) items.push({ label: 'Open its page', icon: 'arrowUpRight', href: to(`/library/${l.titleId}`) });
		if (l.undo && manager) items.push({ label: 'Put it back', icon: 'replay', onselect: () => void undo(l) });
		if (l.titleId) items.push({ label: 'Its whole story', icon: 'list', href: to(`/downloads/history?old=1&title=${l.titleId}`) });
		return items;
	}
</script>

<svelte:head><title>History · Harbor</title></svelte:head>

<section class="hh" data-testid="harbor-history">
	<header class="hh-head">
		<span class="hh-ico" aria-hidden="true"><Icon name="clock" size={22} /></span>
		<h1>History</h1>
		<span class="grow"></span>
		<label class="find"><Icon name="search" size={16} /><input type="search" placeholder="Find in history" bind:value={find} aria-label="Find in history" /></label>
		{#if manager}<a class="btn" href={to('/library/deleted')}><Icon name="folder" size={16} />Recycle bin</a>{/if}
	</header>

	<div class="chips" role="group" aria-label="Show">
		{#each HISTORY_CHIPS as c (c.id)}<a class="hx-chip" class:on={chip === c.id} href={chipHref(c.id)}>{c.label}</a>{/each}
	</div>

	{#if failed && !events.length}
		<div class="empty"><p>Harbor could not read History: {failed}</p><button type="button" class="btn" onclick={() => void load()}>Try again</button></div>
	{:else if loaded && !lines.length}
		<p class="empty">{find ? 'Nothing matches that.' : 'Nothing here yet.'}</p>
	{:else}
		{#each days as g (g.day)}
			<h2 class="sec">{g.label}</h2>
			<div class="box">
				{#each g.items as l (l.key)}
					<div class="hrow" data-testid="harbor-history-row">
						<span class="hi {l.tone}"><Icon name={ICON[l.icon]} size={16} /></span>
						<div class="main"><b>{l.head}</b>{#if l.sub}<span class="muted">{l.sub}</span>{/if}</div>
						{#if l.undo && manager}<button type="button" class="btn sm" disabled={putBack.has(l.id)} onclick={() => void undo(l)}><Icon name="replay" size={15} />{putBack.has(l.id) ? 'Putting back…' : 'Put it back'}</button>{/if}
						{#if l.kind}<span class="kt hide-phone" style:--c={KIND_LOOK[l.kind].color}><i></i>{KIND_ONE[l.kind]}</span>{/if}
						<time class="muted">{clockWords(new Date(l.at))}</time>
						{#if more(l).length}<Menu label="More for this line" items={more(l)} width={200} />{/if}
					</div>
				{/each}
			</div>
		{/each}
		{#if total > events.length}<div class="more"><button type="button" class="btn" onclick={() => (limit += PAGE)}>Show older</button></div>{/if}
	{/if}
	<p class="old">Removed files stay in the recycle bin for {BIN_DAYS} days. <a href={to('/downloads/history?old=1')}>Open the full History</a> for every step, searches included.</p>
</section>

<style>
	.hh { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; min-width: 0; padding: 8px 0 64px; font-family: var(--font-ui); color: var(--text); }
	.grow { flex: 1; }
	.hh-head { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
	.hh-ico { width: 44px; height: 44px; display: grid; place-items: center; border-radius: var(--r-b); background: color-mix(in srgb, var(--sea-history) 16%, transparent); color: var(--sea-history); }
	.hh-head h1 { margin: 0; font: 600 var(--fs-6)/1.15 var(--font-ui); letter-spacing: -0.01em; }
	.find { display: flex; align-items: center; gap: 8px; height: 40px; width: min(300px, 100%); padding: 0 12px; border: 1px solid var(--line-strong); border-radius: var(--r-b); color: var(--text-muted); }
	.find input { flex: 1; min-width: 0; border: 0; background: none; color: var(--text); font: 400 var(--fs-3)/1 var(--font-ui); outline: none; }
	.find:focus-within { box-shadow: var(--focus-ring); }
	.btn { display: inline-flex; align-items: center; gap: 7px; height: 40px; padding: 0 16px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: var(--surface-2); color: var(--text); font: 500 var(--fs-2)/1 var(--font-ui); text-decoration: none; white-space: nowrap; cursor: pointer; flex: none; }
	.btn:hover:not(:disabled) { background: var(--surface-3); }
	.btn:disabled { opacity: 0.55; cursor: default; }
	.btn.sm { height: 34px; padding: 0 12px; background: transparent; }
	.btn:focus-visible, .hx-chip:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.chips { display: flex; gap: 10px; overflow-x: auto; scrollbar-width: none; }
	.hx-chip { flex: none; display: inline-flex; align-items: center; height: 40px; padding: 0 18px; border-radius: var(--r-pill); border: 1px solid var(--line-strong); color: var(--text); font: 500 var(--fs-3)/1 var(--font-ui); text-decoration: none; }
	.hx-chip:hover { background: var(--surface-2); }
	.hx-chip.on { background: var(--surface-3); border-color: var(--text-faint); }
	.sec { margin: 8px 0 -4px; color: var(--text-muted); font: 600 var(--fs-2)/1 var(--font-ui); letter-spacing: 0.12em; text-transform: uppercase; }
	.box { border: 1px solid var(--line); border-radius: var(--r-c); overflow: hidden; background: var(--surface-1); }
	.box > * + * { border-top: 1px solid var(--line); }
	.hrow { display: flex; align-items: center; gap: 16px; padding: 14px 18px; min-height: 72px; }
	.hi { width: 38px; height: 38px; flex: none; display: grid; place-items: center; border-radius: var(--r-b); background: var(--surface-3); color: var(--text-muted); }
	.hi.ok { background: color-mix(in srgb, var(--ok) 18%, transparent); color: var(--ok-text); }
	.hi.info { background: color-mix(in srgb, var(--sea-home) 18%, transparent); color: var(--sea-home); }
	.hi.fail { background: color-mix(in srgb, var(--fail) 18%, transparent); color: var(--fail-text); }
	.hi.ask { background: color-mix(in srgb, var(--sea-requests) 18%, transparent); color: var(--sea-requests); }
	.main { flex: 1; min-width: 0; display: grid; gap: 5px; }
	.main b { font-weight: 500; font-size: var(--fs-3); }
	.muted { color: var(--text-muted); font-size: var(--fs-3); }
	time { white-space: nowrap; }
	.kt { display: inline-flex; align-items: center; gap: 6px; color: var(--c); font: 500 var(--fs-2)/1 var(--font-ui); white-space: nowrap; }
	.kt i { width: 7px; height: 7px; border-radius: 50%; background: var(--c); }
	.empty { display: grid; justify-items: start; gap: 10px; margin: 8px 0; color: var(--text-muted); font-size: var(--fs-3); }
	.more { display: grid; place-items: center; }
	.old { margin: 12px 0 0; color: var(--text-faint); font-size: var(--fs-2); }
	.old a { color: var(--sea-home); }
	@media (max-width: 767px) {
		.hh-ico, .hide-phone { display: none !important; }
		.hh-head h1 { font-size: var(--fs-5); }
		.find { order: 3; width: 100%; }
		.hrow { padding: 12px 14px; gap: 6px 12px; flex-wrap: wrap; }
		.main { flex: 1 1 calc(100% - 52px); }
		.hrow time { margin-left: 50px; margin-right: auto; font-size: var(--fs-2); }
	}
</style>
