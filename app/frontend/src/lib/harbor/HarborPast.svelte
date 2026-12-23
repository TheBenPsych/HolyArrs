<!-- The list behind History and Downloads > Finished (redesign 4, batch 3, Ben
     2026-12-21): days on the left, what happened on the right, with the cover
     of each title. Several episodes of one show on one day are one line that
     opens. Put it back brings back what sits in the recycle bin. -->
<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import Menu, { type MenuItem } from '#lib/ui/Menu.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { live } from '#lib/core/live.svelte.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import type { EventPage, EventRecord, TitleView } from '#lib/core/types.ts';
	import { libraryGrid, type HeldFile } from '#lib/mediafiles/index.ts';
	import HarborTide from './HarborTide.svelte';
	import { BIN_DAYS, clockWords, heldForEvent, historyLine, type HistoryLine } from './activity.ts';
	import { pastDays, type PastItem } from './past.ts';

	let { kinds, find = '', other = false, empty }: {
		/** The event kinds to list. */
		kinds: string[];
		/** What was typed in the find box; it looks through everything, not only what is on the page. */
		find?: string;
		/** A visible way to a different copy on each line that arrived (Finished). */
		other?: boolean;
		/** Shown when there is nothing: a bold line and a sentence. */
		empty: [string, string];
	} = $props();

	const PAGE = 100;
	const manager = $derived(session.can('manage_library'));
	const query = $derived(`kind=${kinds.join(',')}&feed=0${find.trim() ? `&find=${encodeURIComponent(find.trim())}` : ''}`);

	let events = $state.raw<EventRecord[]>([]);
	let total = $state(0);
	let titles = $state.raw(new Map<number, TitleView>());
	let keepDays = $state(BIN_DAYS);
	/** The query the list on screen answers; '' before the first answer. */
	let shown = $state('');
	let failed = $state('');
	let older = $state(false);
	let now = $state(new Date());
	let putBack = $state.raw(new Set<number>());
	let open = $state.raw(new Set<string>());

	/** Every read takes a number; an answer that is not the newest is thrown away, so a slow one never lands on another tab. */
	let turn = 0;
	async function read(more: boolean) {
		const mine = ++turn;
		const q = query;
		older = more;
		try {
			const p = await api.get<EventPage>(`/events?${q}&limit=${PAGE}&offset=${more ? events.length : 0}`);
			if (mine !== turn) return;
			const got = p.events ?? [];
			const seen = new Set(got.map((e) => e.ID));
			// A fresh first page joins what was already read, unless so much happened that there is a gap between them.
			const join = q === shown && (more || events.some((e) => seen.has(e.ID)));
			events = join ? (more ? [...events.filter((e) => !seen.has(e.ID)), ...got] : [...got, ...events.filter((e) => !seen.has(e.ID))]) : got;
			total = p.total ?? events.length;
			shown = q;
			failed = '';
		} catch (e) {
			if (mine === turn) failed = message(e);
		} finally {
			if (mine === turn) {
				older = false;
				now = new Date();
			}
		}
	}
	$effect(() => {
		void query;
		const t = setTimeout(() => void read(false), untrack(() => (shown && find ? 250 : 0)));
		return () => clearTimeout(t);
	});
	onMount(() => {
		void libraryGrid().then((l) => (titles = new Map(l.map((t) => [t.id, t]))), () => {});
		if (session.can('manage_library')) void api.get<{ holding_days: number }>('/settings/files').then((r) => (keepDays = r.holding_days), () => {});
		let soon: ReturnType<typeof setTimeout> | undefined;
		const later = () => {
			clearTimeout(soon);
			soon = setTimeout(() => void (older ? later() : read(false)), 2000);
		};
		const offs = [live.on('event', later), live.on('resync', later)];
		return () => (offs.forEach((o) => o()), clearTimeout(soon));
	});

	const days = $derived(pastDays(events.map((e) => historyLine(e, titles, now, keepDays)), now));
	const more = $derived(total > events.length);

	/** Put it back: the files these events sent to the recycle bin go back where they were. */
	async function undo(i: PastItem) {
		const es = i.lines.filter((l) => l.undo && !putBack.has(l.id)).flatMap((l) => events.find((e) => e.ID === l.id) ?? []);
		if (!es.length) return;
		const ids = es.map((e) => e.ID);
		putBack = new Set([...putBack, ...ids]);
		try {
			const r = await api.get<{ files: HeldFile[] }>(`/holding?title_id=${i.titleId ?? 0}`);
			const files = [...new Map(es.flatMap((e) => heldForEvent(r.files ?? [], e)).map((f) => [f.id, f])).values()];
			if (!files.length) throw new Error('Those files are no longer in the recycle bin.');
			// A better copy that was swapped in trades places with the old one.
			const swap = es[0].Kind === 'file_replaced';
			const res = await api.post<{ results: { result: string; taken?: boolean }[] }>('/holding/restore', { ids: files.map((f) => f.id), how: swap ? 'swap' : '' });
			const bad = res.results.find((x) => x.result !== 'restored');
			if (bad) throw new Error(bad.taken ? 'Another file is in its place now. The recycle bin lets you swap them or keep both.' : bad.result);
			toasts.push(swap ? 'The old copy is back.' : 'Put back where it was.', 'ok');
			void read(false);
		} catch (err) {
			toasts.push('Could not put it back.', 'fail', { body: message(err) });
			putBack = new Set([...putBack].filter((id) => !ids.includes(id)));
		}
	}
	const busy = (i: PastItem) => i.lines.filter((l) => l.undo).every((l) => putBack.has(l.id));
	function toggle(k: string) {
		const n = new Set(open);
		if (!n.delete(k)) n.add(k);
		open = n;
	}
	const menu = (i: PastItem): MenuItem[] => (i.titleId ? [{ label: 'Open its page', icon: 'arrowUpRight', href: to(`/library/${i.titleId}`) }, ...(other && manager ? [{ label: 'Choose another copy', icon: 'refresh' as const, href: to(`/library/${i.titleId}?tab=library`) }] : []), { label: 'Its whole story', icon: 'list', href: to(`/downloads/history?old=1&title=${i.titleId}`) }] : []);
	const time = (l: { at: string }) => clockWords(new Date(l.at));
	const ICON: Record<HistoryLine['tone'], 'check' | 'x' | 'clock'> = { ok: 'check', info: 'check', ask: 'check', fail: 'x', idle: 'clock' };
</script>

<div class="past" aria-busy={shown !== query}>
	{#if failed && !events.length}
		<div class="hb-empty"><b>Angler could not read this</b>{failed} <button type="button" class="hb-btn" onclick={() => void read(false)}>Try again</button></div>
	{:else if !shown}
		<div class="hb-empty">Reading…</div>
	{:else if !days.length}
		<div class="hb-empty"><b>{find.trim() ? `Nothing about “${find.trim()}”` : empty[0]}</b>{find.trim() ? 'Angler looked through everything it ever did.' : empty[1]}</div>
	{:else}
		{#each days as d, n (d.day)}
			<section class="day" aria-labelledby="d-{d.day}">
				<header><h2 id="d-{d.day}">{d.label}</h2>{#if d.date}<p>{d.date}</p>{/if}{#if d.total && (!more || n < days.length - 1)}<p>{d.total}</p>{/if}</header>
				<div class="hb-deck">
					{#each d.items as i (i.key)}
						{@const t = i.titleId ? titles.get(i.titleId) : undefined}
						{@const on = open.has(i.key)}
						<div class="hb-row" class:trouble={i.tone === 'fail'} data-testid="harbor-history-row">
							{#if i.titleId}
								<a class="c" href={to(`/library/${i.titleId}`)} tabindex="-1" aria-hidden="true"><HarborTide src={t?.artwork?.[0]} name={i.lines[0].name} width={44} dim={/removed|failed|rejected|turned_down|stopped/.test(i.lines[0].what)} /></a>
							{:else}<span class="hb-sq plain"><Icon name={ICON[i.tone]} size={18} /></span>{/if}
							<div class="g"><b>{i.head}</b>{#if i.sub}<small>{i.sub}</small>{/if}</div>
							<div class="hb-acts">
								{#if i.lines.length > 1}<button type="button" class="hb-btn q" aria-expanded={on} onclick={() => toggle(i.key)}>{on ? 'Fold' : `Show all ${i.lines.length}`}</button>{/if}
								{#if other && manager && i.titleId && i.lines[0].what !== 'file_replaced'}<a class="hb-btn q wide" href={to(`/library/${i.titleId}?tab=library`)}>Choose another copy</a>{/if}
								{#if i.undo && manager}<button type="button" class="hb-btn" disabled={busy(i)} onclick={() => void undo(i)}><Icon name="replay" size={16} />{busy(i) ? 'Putting back…' : i.lines.length > 1 ? 'Put them back' : 'Put it back'}</button>{/if}
							</div>
							<div class="side"><time datetime={i.at}>{time(i)}</time>{#if menu(i).length}<Menu label="More for this line" items={menu(i)} width={200} />{/if}</div>
						</div>
						{#if on}
							<ul class="all">
								{#each i.lines as l (l.key)}<li><span>{l.ep || l.name}{#if l.sub}<small>{l.sub}</small>{/if}</span><time datetime={l.at}>{time(l)}</time></li>{/each}
							</ul>
						{/if}
					{/each}
				</div>
			</section>
		{/each}
		{#if more}<p class="end"><button type="button" class="hb-btn" disabled={older} onclick={() => void read(true)}>{older ? 'Reading…' : 'Show older'}</button></p>{/if}
	{/if}
</div>

<style>
	.past { display: grid; grid-template-columns: minmax(0, 1fr); gap: 22px; font-family: var(--font-ui); }
	.day { display: grid; grid-template-columns: minmax(0, 1fr); gap: 10px; }
	header { display: flex; align-items: baseline; flex-wrap: wrap; gap: 0 10px; }
	h2 { margin: 0; color: var(--text); font: 500 var(--fs-3)/1.35 var(--font-ui); }
	header p { margin: 0; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.hb-deck { padding-block: 6px; }
	.hb-row .c { width: 44px; }
	.hb-row b { font-weight: 400; }
	.hb-row small::first-letter { text-transform: uppercase; }
	.trouble small { color: var(--fail-text); }
	.plain { width: 44px; height: 44px; background: var(--surface-2); color: var(--text-muted); }
	.trouble .plain { background: var(--fail-soft); color: var(--fail-text); }
	time { flex: none; min-width: 66px; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); text-align: end; white-space: nowrap; }
	.side { display: flex; align-items: center; gap: 10px; flex: none; }
	.all { margin: 0 0 12px 59px; padding: 0; list-style: none; border-radius: var(--r-b); background: var(--surface-2); }
	.all li { display: flex; justify-content: space-between; gap: 14px; padding: 8px 14px; color: var(--text); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.all li + li { border-top: 1px solid var(--line); }
	.all span { min-width: 0; overflow-wrap: anywhere; }
	.all small { margin-inline-start: 10px; color: var(--text-muted); font: inherit; }
	.end { display: grid; place-items: center; margin: 0; }
	@media (max-width: 767px) {
		.hb-row { flex-wrap: wrap; align-items: flex-start; gap: 6px 13px; }
		.hb-row .g { flex: 1 1 calc(100% - 135px); }
		.side { flex-direction: column; align-items: flex-end; gap: 0; width: 64px; }
		.side time { min-width: 0; }
		.hb-acts { order: 3; width: 100%; padding-inline-start: 57px; }
		/* On a phone it is in the three dots. */
		.wide { display: none; }
		.hb-acts:not(:has(> :not(.wide))) { display: none; }
		.hb-acts .hb-btn.q { margin-inline-start: -15px; }
		.all { margin-inline-start: 0; }
		.all small { display: block; margin: 0; }
	}
</style>
