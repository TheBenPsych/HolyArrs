<!-- Harbor's Calendar (redesign 4, batch 3, Ben 2026-12-21). Its name says what
     comes out today. Days (the way it opens, computer and phone): what is still
     missing from last week, today with big covers, then each day that has
     something. Month: a page of the month with small covers; a day opens under
     its week. A cover is grey while Harbor still needs it and fills with colour
     as it downloads. HolyArrs's own Calendar stays at ?old=1. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { live } from '#lib/core/live.svelte.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import type { CalendarEntry, TitleView } from '#lib/core/types.ts';
	import { addDays, searchBody, ymd } from '#lib/discover/index.ts';
	import { libraryGrid } from '#lib/mediafiles/index.ts';
	import HarborTide from './HarborTide.svelte';
	import { createBoardData } from './board-data.svelte.ts';
	import { everyWhileVisible } from './while-visible.ts';
	import type { BookDate, MangaComing } from './media.ts';
	import { bookItems, calDays, calItems, calTitle, calUnder, mangaItems, monthGrid, readCalView, stillMissing, type CalChip, type CalDay, type CalItem, type Coming, type Usual } from './when.ts';

	const KINDS: { id: CalChip; label: string }[] = [
		{ id: 'all', label: 'Everything' },
		{ id: 'movies', label: 'Movies' },
		{ id: 'shows', label: 'Shows' },
		{ id: 'anime', label: 'Anime' },
		{ id: 'music', label: 'Music' },
		{ id: 'books', label: 'Books' },
		{ id: 'manga', label: 'Manga' }
	];
	const WEEKDAYS = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
	/** How far "Show two more weeks" and "Earlier days" go: half a year on, three months back. */
	const MOST = { on: 13, back: 12 };

	const params = $derived(page.url.searchParams);
	const view = $derived(readCalView(params.get('view')));
	const kind = $derived<CalChip>(KINDS.find((k) => k.id === params.get('only'))?.id ?? 'all');
	const manager = $derived(session.can('manage_library'));

	let now = $state(new Date());
	const today = $derived(ymd(now));
	// Follows the day, not the minute: a new Date each minute would read the whole calendar again.
	const midnight = $derived(new Date(`${today}T00:00:00`));

	// ---------- What is read ----------
	let usual = $state.raw(new Map<number, Usual>());
	let titles = $state.raw(new Map<number, TitleView>());
	let manga = $state.raw<MangaComing[]>([]);

	/** One stretch of days. An answer that is not the newest is thrown away, so a slow one never lands on another month. */
	function stretch() {
		let entries = $state.raw<CalendarEntry[]>([]);
		let books = $state.raw<BookDate[]>([]);
		let loaded = $state(false);
		let busy = $state(false);
		let failed = $state('');
		let turn = 0;
		return {
			get entries() { return entries; },
			get books() { return books; },
			get loaded() { return loaded; },
			get busy() { return busy; },
			get failed() { return failed; },
			async read(from: Date, end: Date) {
				const mine = ++turn;
				// A day more on both sides: an air time can fall on the day before or after, by time zone.
				const q = `from=${ymd(addDays(from, -1))}&to=${ymd(addDays(end, 1))}`;
				busy = true;
				try {
					const [c, b] = await Promise.all([api.get<{ dates: CalendarEntry[] | null }>(`/calendar?${q}`), api.get<{ dates: BookDate[] | null }>(`/harbor/media/calendar?${q}`).catch(() => ({ dates: null }))]);
					if (mine !== turn) return;
					entries = c.dates ?? [];
					books = b.dates ?? [];
					failed = '';
					loaded = true;
					void readUsual(entries);
				} catch (e) {
					if (mine === turn) failed = message(e);
				} finally {
					if (mine === turn) busy = false;
				}
			}
		};
	}
	async function readUsual(es: CalendarEntry[]) {
		const ids = [...new Set(es.filter((e) => e.kind === 'episode' && e.title_id).map((e) => e.title_id))].filter((id) => !usual.has(id));
		if (!ids.length) return;
		const u = await api.get<{ times: Usual[] | null }>(`/harbor/usual-times?titles=${ids.slice(0, 300).join(',')}`).catch(() => ({ times: null }));
		usual = new Map([...usual, ...(u.times ?? []).map((t) => [t.title_id, t] as const)]);
	}

	let on = $state(1);
	let back = $state(0);
	const near = stretch();
	const nearRange = $derived({ from: addDays(midnight, -7 * Math.max(1, back)), end: addDays(midnight, 14 * on) });
	const readNear = () => near.read(nearRange.from, nearRange.end);
	$effect(() => void readNear());

	/** Months from this one. */
	let shift = $state(0);
	const month = $derived(new Date(midnight.getFullYear(), midnight.getMonth() + shift, 1));
	const grid = $derived(monthGrid(month));
	const far = stretch();
	const readFar = () => (view === 'month' ? far.read(grid[0], addDays(grid.at(-1)!, 1)) : undefined);
	$effect(() => void readFar());

	const board = createBoardData();
	const coming = $derived(new Map<number, Coming>(board.cards.flatMap((c) => (c.lane === 'coming' && c.titleId ? [[c.titleId, c] as const] : []))));
	onMount(() => {
		void board.load();
		void libraryGrid().then((l) => (titles = new Map(l.map((t) => [t.id, t]))), () => {});
		void api.get<{ coming: MangaComing[] | null }>('/harbor/manga/coming').then((r) => (manga = r.coming ?? []), () => {});
		let soon: ReturnType<typeof setTimeout> | undefined;
		const later = () => {
			clearTimeout(soon);
			soon = setTimeout(() => {
				now = new Date();
				void readNear();
				void readFar();
			}, 1500);
		};
		const offs = [live.on('slot', later), live.on('title', later), live.on('resync', later)];
		// "Not here yet" and "Today" depend on the clock.
		const tick = everyWhileVisible(60_000, () => (now = new Date()));
		return () => (offs.forEach((o) => o()), clearTimeout(soon), tick());
	});

	// ---------- What is shown ----------
	const itemsOf = (es: CalendarEntry[], books: BookDate[], from: Date, end: Date): CalItem[] =>
		[...calItems(es, { titles, usual, coming, now }), ...bookItems(books), ...mangaItems(manga)].filter((i) => i.day >= ymd(from) && i.day < ymd(end) && (kind === 'all' || i.chip === kind));
	const items = $derived(itemsOf(near.entries, near.books, nearRange.from, nearRange.end));
	const days = $derived(calDays(items, ymd(addDays(midnight, -7 * back)), ymd(nearRange.end), now));
	const missing = $derived(stillMissing(items, now).filter((i) => i.day >= ymd(addDays(midnight, -7))));
	const what = $derived(kind === 'all' ? 'Nothing' : `No ${kind}`);

	const monthDays = $derived(view === 'month' ? new Map(calDays(itemsOf(far.entries, far.books, grid[0], addDays(grid.at(-1)!, 1)), ymd(grid[0]), ymd(addDays(grid.at(-1)!, 1)), now).map((d) => [d.key, d])) : new Map<string, CalDay>());
	const weeks = $derived(Array.from({ length: grid.length / 7 }, (_, i) => grid.slice(i * 7, i * 7 + 7)));
	let picked = $state(ymd(new Date()));
	const monthName = (d: Date) => d.toLocaleDateString('en-US', { month: 'long', year: 'numeric' });
	function go(n: number) {
		shift = n;
		picked = n ? '' : today;
	}

	function href(k: string, v: string | null): string {
		const u = new URL(page.url.href);
		if (v) u.searchParams.set(k, v);
		else u.searchParams.delete(k);
		return u.pathname + u.search;
	}

	// ---------- Look again ----------
	let looking = $state.raw(new Set<string>());
	const left = $derived(missing.filter((i) => !looking.has(i.key)));
	/** Starts a new search for what is missing; the cards say so at once. */
	async function look(list: CalItem[]) {
		looking = new Set([...looking, ...list.map((i) => i.key)]);
		const bad: { i: CalItem; why: string }[] = [];
		// One title after the other, so ten searches do not start in the same moment.
		for (const i of list) {
			try {
				for (const e of i.missing) await api.post(`/titles/${e.title_id}/search`, searchBody(e));
			} catch (e) {
				bad.push({ i, why: message(e) });
			}
		}
		if (bad.length) {
			looking = new Set([...looking].filter((k) => !bad.some((b) => b.i.key === k)));
			toasts.push(`Could not look for ${bad.length > 1 ? `${bad.length} titles` : bad[0].i.name}`, 'fail', { body: bad[0].why });
		} else toasts.push(list.length > 1 ? `Looking for all ${list.length} now` : `Looking for ${list[0].name} now`, 'ok');
	}
</script>

{#snippet when(i: CalItem)}
	{#if i.when}<span class="when {i.tone}">{#if i.tone === 'here'}<Icon name="check" size={14} />{/if}{i.when}</span>{/if}
{/snippet}

{#snippet big(i: CalItem)}
	<a class="big" href={to(i.href)} data-testid="harbor-cal-card">
		<HarborTide src={i.poster} name={i.name} width={140} dim={i.tone === 'late'} progress={i.tone === 'coming' ? (i.progress ?? 0) : null} />
		<b>{i.name}</b><small>{i.what}</small>{@render when(i)}
	</a>
{/snippet}

{#snippet small(i: CalItem)}
	<a class="small" href={to(i.href)} data-testid="harbor-cal-card">
		<span class="c"><HarborTide src={i.poster} name={i.name} width={52} dim={i.tone === 'late'} progress={i.tone === 'coming' ? (i.progress ?? 0) : null} /></span>
		<span class="g"><b>{i.name}</b><small>{i.what}</small>{@render when(i)}</span>
	</a>
{/snippet}

<svelte:head><title>Calendar · Harbor</title></svelte:head>

<section class="hc" data-testid="harbor-calendar">
	<header class="hb-head">
		<div><h1>{near.loaded ? calTitle(items, now) : 'Calendar'}</h1><p>{near.loaded ? calUnder(items, now) : 'What comes out, and when it is here'}</p></div>
		<nav class="hb-seg" aria-label="How to show it">
			<a href={href('view', null)} aria-current={view === 'days' ? 'page' : undefined} data-sveltekit-noscroll>Days</a>
			<a href={href('view', 'month')} aria-current={view === 'month' ? 'page' : undefined} data-sveltekit-noscroll>Month</a>
		</nav>
	</header>

	<nav class="hb-tabs" aria-label="Show">
		{#each KINDS as k (k.id)}<a href={href('only', k.id === 'all' ? null : k.id)} aria-current={kind === k.id ? 'page' : undefined} data-sveltekit-noscroll>{k.label}</a>{/each}
	</nav>

	{#if view === 'days'}
		{#if near.failed && !near.loaded}
			<div class="hb-empty"><b>Harbor could not read the calendar</b>{near.failed} <button type="button" class="hb-btn" onclick={() => void readNear()}>Try again</button></div>
		{:else if !near.loaded}
			<div class="hb-empty">Reading…</div>
		{:else}
			<div class="list" aria-busy={near.busy}>
				{#if missing.length}
					<section class="day" aria-labelledby="cal-missing">
						<header>
							<h2 id="cal-missing">Still missing</h2>
							<p>From the last week</p>
						</header>
						<div class="hb-deck" data-testid="harbor-cal-missing">
							{#each missing as i (i.key)}
								<div class="hb-row">
									<a class="c" href={to(i.href)} tabindex="-1" aria-hidden="true"><HarborTide src={i.poster} name={i.name} width={44} dim /></a>
									<div class="g"><a href={to(i.href)}><b>{i.name} <span>{i.what}</span></b></a><small>{i.when}, came out {new Date(`${i.day}T12:00:00`).toLocaleDateString('en-US', { weekday: 'long' })}</small></div>
									{#if manager}<button type="button" class="hb-btn" disabled={looking.has(i.key)} onclick={() => void look([i])}>{looking.has(i.key) ? 'Looking now' : 'Look again'}</button>{/if}
								</div>
							{/each}
							{#if manager && left.length > 1}<div class="hb-row all"><button type="button" class="hb-btn" onclick={() => void look(left)}><Icon name="search" size={16} />Look for all {left.length}</button></div>{/if}
						</div>
					</section>
				{/if}

				{#if back < MOST.back}<p class="earlier"><button type="button" class="hb-btn q" disabled={near.busy} onclick={() => back++}><Icon name="chevronUp" size={16} />{back ? 'A week earlier' : 'Earlier days'}</button></p>{/if}

				{#each days as d (d.key)}
					<section class="day" class:today={d.key === today} aria-labelledby="cal-{d.key}">
						<header><h2 id="cal-{d.key}">{d.name}</h2><p>{d.date}</p></header>
						{#if !d.items.length}
							<div class="hb-deck none">{what} today.</div>
						{:else if d.key === today}
							<div class="hb-deck bigs">{#each d.items as i (i.key)}{@render big(i)}{/each}</div>
						{:else}
							<div class="hb-deck smalls">{#each d.items as i (i.key)}{@render small(i)}{/each}</div>
						{/if}
					</section>
				{/each}
				<p class="end">
					{#if on < MOST.on}<button type="button" class="hb-btn" disabled={near.busy} onclick={() => on++}>{near.busy ? 'Reading…' : 'Show two more weeks'}</button>{/if}
				</p>
			</div>
		{/if}
	{:else}
		<div class="mhead">
			<h2 aria-live="polite">{monthName(month)}</h2>
			{#if shift}<button type="button" class="hb-btn q" onclick={() => go(0)}>Back to today</button>{/if}
			<button type="button" class="hb-ib" aria-label="The month before" onclick={() => go(shift - 1)}><Icon name="chevronLeft" size={20} /></button>
			<button type="button" class="hb-ib" aria-label="The next month" onclick={() => go(shift + 1)}><Icon name="chevronRight" size={20} /></button>
		</div>
		{#if far.failed}<div class="hb-empty"><b>Harbor could not read this month</b>{far.failed} <button type="button" class="hb-btn" onclick={() => void readFar()}>Try again</button></div>{/if}
		<div class="month" aria-busy={far.busy}>
			<div class="week names" aria-hidden="true">{#each WEEKDAYS as w (w)}<span>{w}</span>{/each}</div>
			{#each weeks as w (ymd(w[0]))}
				<div class="week" class:quiet={!w.some((d) => monthDays.get(ymd(d))?.items.length)}>
					{#each w as d (ymd(d))}
						{@const k = ymd(d)}
						{@const list = monthDays.get(k)?.items ?? []}
						<button type="button" class="cell" class:other={d.getMonth() !== month.getMonth()} class:now={k === today} disabled={!list.length} aria-expanded={list.length ? picked === k : undefined} aria-label="{d.toLocaleDateString('en-US', { weekday: 'long', month: 'long', day: 'numeric' })}, {list.length || 'nothing'}{list.length ? ` coming out: ${list.map((i) => i.name).join(', ')}` : ''}" onclick={() => (picked = picked === k ? '' : k)}>
							<span class="n">{d.getDate()}</span>
							{#if list.length}
								<span class="minis">
									{#each list.slice(0, 3) as i (i.key)}<span class="mini"><HarborTide src={i.poster} name={i.name} width={44} dim={i.tone === 'late'} progress={i.tone === 'coming' ? (i.progress ?? 0) : null} /></span>{/each}
									{#if list.length > 1}<span class="more phone">+{list.length - 1}</span>{/if}
									{#if list.length > 3}<span class="more pc">+{list.length - 3}</span>{/if}
								</span>
							{/if}
						</button>
					{/each}
				</div>
				{#if w.some((d) => ymd(d) === picked) && monthDays.get(picked)?.items.length}
					{@const d = monthDays.get(picked)!}
					<section class="hb-deck opened" aria-labelledby="cal-open">
						<div class="hb-dh"><h2 id="cal-open">{d.name}<small>{d.date}</small></h2><button type="button" class="hb-ib" aria-label="Close" onclick={() => (picked = '')}><Icon name="x" size={18} /></button></div>
						<div class="smalls">{#each d.items as i (i.key)}{@render small(i)}{/each}</div>
					</section>
				{/if}
			{/each}
		</div>
	{/if}
	<p class="old">To follow more shows or pick which movie dates count, <a href={to('/calendar?old=1')}>open the old Calendar</a>.</p>
</section>

<style>
	.hc { min-width: 0; padding-bottom: 64px; font-family: var(--font-ui); color: var(--text); }
	.hb-tabs { margin-bottom: 22px; }

	/* Days on the left, what comes out on the right, as on History. */
	.list { display: grid; grid-template-columns: minmax(0, 1fr); gap: 22px; }
	.day { display: grid; grid-template-columns: 158px minmax(0, 1fr); gap: 10px 22px; align-items: start; }
	.day > header { position: sticky; top: 20px; padding-top: 14px; }
	.day h2 { margin: 0; color: var(--text); font: 500 var(--fs-3)/1.35 var(--font-ui); }
	.day.today h2 { color: var(--accent-text); font-size: var(--fs-4); }
	.day header p { margin: 3px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.none { color: var(--text-muted); font: 400 var(--fs-3)/1.4 var(--font-ui); }
	.earlier { margin: -8px 0 -14px; padding-inline-start: 165px; }
	.end { display: grid; place-items: center; margin: 0; }
	.hb-row .c { width: 44px; }
	.hb-row.all { justify-content: flex-end; }

	b { display: block; color: var(--text); font: 500 var(--fs-3)/1.3 var(--font-ui); overflow-wrap: anywhere; }
	small { display: block; margin-top: 1px; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.when { display: flex; align-items: center; gap: 5px; margin-top: 2px; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.when.here, .when.coming { color: var(--accent-text); }
	.when.late { color: var(--wait-text); }

	.bigs { display: grid; grid-template-columns: repeat(auto-fill, minmax(132px, 1fr)); gap: 20px 18px; }
	.big { min-width: 0; max-width: 170px; color: inherit; text-decoration: none; border-radius: var(--r-cover); }
	.big b { margin-top: 10px; }
	.smalls { display: grid; grid-template-columns: repeat(auto-fill, minmax(250px, 1fr)); gap: 16px 24px; }
	.small { display: flex; align-items: center; gap: 13px; min-width: 0; color: inherit; text-decoration: none; border-radius: var(--r-cover); }
	.small .c { width: 52px; flex: none; }
	.small .g { min-width: 0; }
	.big:hover b, .small:hover b { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 3px; }
	.big:focus-visible, .small:focus-visible, .cell:focus-visible { outline: none; box-shadow: var(--focus-ring); }

	.mhead { display: flex; align-items: center; gap: 4px; min-height: 42px; margin-bottom: 10px; }
	.mhead .hb-ib:last-child { margin-inline-end: -11px; }
	.mhead h2 { flex: 1; margin: 0; font: 500 var(--fs-4)/1.3 var(--font-ui); }
	.month { display: grid; grid-template-columns: minmax(0, 1fr); gap: 6px; }
	.week { display: grid; grid-template-columns: repeat(7, minmax(0, 1fr)); gap: 6px; }
	.names span { padding: 0 10px 2px; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.cell { display: flex; flex-direction: column; gap: 8px; min-width: 0; min-height: 112px; padding: 9px 10px 11px; border: 0; border-radius: var(--r-b); background: var(--surface-1); color: var(--text); text-align: start; cursor: pointer; }
	.quiet .cell { min-height: 46px; }
	.cell:hover:not(:disabled) { background: var(--surface-2); }
	.cell:disabled { background: none; box-shadow: inset 0 0 0 1px var(--line); color: var(--text-muted); cursor: default; }
	.cell[aria-expanded='true'] { background: var(--surface-3); }
	.cell.other { opacity: 0.5; }
	.n { font: 400 var(--fs-2)/1.6 var(--font-ui); }
	.now .n { min-width: 22px; padding: 0 5px; align-self: flex-start; border-radius: var(--r-pill); background: var(--accent-fill); color: var(--accent-ink); font-weight: 500; text-align: center; }
	.minis { display: flex; align-items: center; gap: 5px; }
	.mini { width: 38px; min-width: 0; }
	.more { color: var(--text-muted); font: 400 var(--fs-2)/1 var(--font-ui); }
	.more.phone { display: none; }
	.opened h2 small { display: inline; margin-inline-start: 10px; }

	.old { margin: 26px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.old a { color: var(--accent-text); }

	@media (max-width: 1100px) {
		.day { grid-template-columns: minmax(0, 1fr); }
		.day > header { position: static; display: flex; align-items: baseline; gap: 10px; padding: 0; }
		.day header p { margin: 0; }
		.earlier { padding: 0; margin: -10px 0 -10px -15px; }
	}
	@media (max-width: 767px) {
		.bigs { grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px 12px; }
		.smalls { grid-template-columns: minmax(0, 1fr); gap: 14px; }
		.week, .month { gap: 4px; }
		.names span { padding: 0; text-align: center; }
		.cell { align-items: center; gap: 4px; min-height: 86px; padding: 5px 4px 7px; }
		.quiet .cell { min-height: 36px; }
		.now .n { align-self: center; }
		.minis { flex-direction: column; gap: 3px; }
		.mini { width: 28px; }
		.mini:nth-child(n + 2) { display: none; }
		.more.phone { display: block; }
		.more.pc { display: none; }
	}
</style>
