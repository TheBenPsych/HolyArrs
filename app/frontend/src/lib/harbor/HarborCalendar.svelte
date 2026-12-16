<!-- Harbor's Calendar (redesign 3, part 4; Ben approved batch 5 on
     2026-11-30). Week, Month and List. Each card says if it is here
     already, or when Harbor usually gets it ("Gets it at 9 PM"), worked out
     from when the last episodes of that show arrived. Cinema and disc dates
     are "Just so you know". Phones get the List. HolyArrs's own Calendar
     stays at ?old=1. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { live } from '#lib/core/live.svelte.ts';
	import { sized } from '#lib/core/tmdb-image.ts';
	import type { CalendarEntry, TitleView } from '#lib/core/types.ts';
	import { addDays, entryDay, entryHref, entryKey, weekStart, ymd } from '#lib/discover/index.ts';
	import { libraryGrid } from '#lib/mediafiles/index.ts';
	import { calChipOf, cardStatus, monthGrid, readCalView, weekDays, type CalChip, type CalView, type Usual } from './activity.ts';
	import type { BookDate, MangaComing } from './media.ts';

	// Books, audiobooks and manga chapters (the music and books pick page,
	// 2026-11-30) ride along as extra entries: books from Chaptarr through
	// Glowfin's helper, manga from when each followed title's chapters usually come.
	type Extra = { key: string; chip: CalChip; what: string; when: string; tone: string; href: string };
	type CalEntry = CalendarEntry & { extra?: Extra };
	function bookEntries(list: BookDate[]): CalEntry[] {
		return list.filter((b) => b.date).map((b, i) => ({
			title_id: 0, kind: 'digital', name: b.name, date: b.date,
			extra: { key: `b${i}${b.date}${b.name}`, chip: 'books', what: `${b.author} · ${b.format === 'audiobook' ? 'audiobook' : 'ebook'}`, when: b.here ? 'Here' : 'Gets it that day', tone: b.here ? 'here' : 'soon', href: to('/books') }
		}));
	}
	function mangaEntries(list: MangaComing[]): CalEntry[] {
		return list.map((m) => ({
			title_id: 0, kind: 'digital', name: m.title, date: m.date,
			extra: { key: `m${m.title}${m.date}`, chip: 'manga', what: `Chapter ${m.chapter}`, when: m.usual ? `Expected (${m.usual})` : 'Expected', tone: 'soon', href: to(`/library/manga/series?title=${encodeURIComponent(m.title)}`) }
		}));
	}
	const chipOf = (e: CalEntry, titles: Map<number, TitleView>): CalChip => e.extra?.chip ?? calChipOf(e, titles);
	const statusOf = (e: CalEntry, u: Usual | undefined) => (e.extra ? { what: e.extra.what, when: e.extra.when, tone: e.extra.tone } : cardStatus(e, u));
	const hrefOf = (e: CalEntry) => e.extra?.href ?? to(entryHref(e));
	const keyOf = (e: CalEntry) => (e.extra ? `x${e.extra.key}` : entryKey(e));

	const CHIPS: { id: CalChip; label: string }[] = [
		{ id: 'all', label: 'Everything I follow' },
		{ id: 'movies', label: 'Movies' },
		{ id: 'shows', label: 'Shows' },
		{ id: 'anime', label: 'Anime' },
		{ id: 'music', label: 'Music' },
		{ id: 'books', label: 'Books' },
		{ id: 'manga', label: 'Manga' }
	];
	const CHIP_COLOR: Record<CalChip, string> = { all: 'var(--sea-calendar)', movies: 'var(--sea-movies)', shows: 'var(--sea-shows)', anime: 'var(--sea-anime)', music: 'var(--sea-music)', books: 'var(--sea-books)', manga: 'var(--sea-manga)' };

	let phone = $state(false);
	const params = $derived(page.url.searchParams);
	const view = $derived<CalView>(readCalView(params.get('view'), phone));
	const chip = $derived<CalChip>((CHIPS.find((c) => c.id === params.get('only'))?.id ?? 'all') as CalChip);
	const today = new Date();
	let anchor = $state(new Date(today.getFullYear(), today.getMonth(), today.getDate()));

	let entries = $state<CalEntry[]>([]);
	let usual = $state(new Map<number, Usual>());
	let titles = $state(new Map<number, TitleView>());
	let loaded = $state(false);
	let failed = $state('');

	const range = $derived.by(() => {
		if (view === 'week') {
			const s = weekStart(anchor);
			return { from: s, to: addDays(s, 7) };
		}
		if (view === 'month') {
			const g = monthGrid(anchor);
			return { from: g[0], to: addDays(g[41], 1) };
		}
		return { from: anchor, to: addDays(anchor, 35) };
	});

	async function load(from: Date, to: Date) {
		try {
			const [c, ts, bk, mg] = await Promise.all([
				api.get<{ dates: CalendarEntry[] | null }>(`/calendar?from=${ymd(addDays(from, -1))}&to=${ymd(addDays(to, 1))}`),
				titles.size ? Promise.resolve(null) : libraryGrid().catch(() => [] as TitleView[]),
				api.get<{ dates: BookDate[] }>(`/harbor/media/calendar?from=${ymd(addDays(from, -1))}&to=${ymd(addDays(to, 1))}`).catch(() => ({ dates: [] as BookDate[] })),
				api.get<{ coming: MangaComing[] }>('/harbor/manga/coming').catch(() => ({ coming: [] as MangaComing[] }))
			]);
			entries = [...(c.dates ?? []), ...bookEntries(bk.dates ?? []), ...mangaEntries(mg.coming ?? [])];
			if (ts) titles = new Map(ts.map((t) => [t.id, t]));
			failed = '';
			const ids = [...new Set(entries.filter((e) => e.kind === 'episode' && !e.extra).map((e) => e.title_id))].filter((id) => !usual.has(id));
			if (ids.length) {
				const u = await api.get<{ times: Usual[] }>(`/harbor/usual-times?titles=${ids.slice(0, 300).join(',')}`).catch(() => ({ times: [] as Usual[] }));
				const m = new Map(usual);
				for (const t of u.times ?? []) m.set(t.title_id, t);
				usual = m;
			}
		} catch (e) {
			failed = message(e);
		} finally {
			loaded = true;
		}
	}
	$effect(() => {
		void load(range.from, range.to);
	});
	onMount(() => {
		const mq = window.matchMedia('(max-width: 767px)');
		phone = mq.matches;
		const on = () => (phone = mq.matches);
		mq.addEventListener('change', on);
		let soon: ReturnType<typeof setTimeout> | undefined;
		const later = () => {
			clearTimeout(soon);
			soon = setTimeout(() => void load(range.from, range.to), 1500);
		};
		const offs = [live.on('slot', later), live.on('title', later)];
		return () => (mq.removeEventListener('change', on), offs.forEach((o) => o()), clearTimeout(soon));
	});

	const shown = $derived(entries.filter((e) => chip === 'all' || chipOf(e, titles) === chip));
	const byDayMap = $derived.by(() => {
		const m = new Map<string, CalEntry[]>();
		for (const e of shown) {
			const k = entryDay(e);
			m.set(k, [...(m.get(k) ?? []), e]);
		}
		for (const list of m.values()) list.sort((a, b) => Date.parse(a.date) - Date.parse(b.date));
		return m;
	});
	const todayKey = ymd(today);

	function step(n: number) {
		anchor = view === 'month' ? new Date(anchor.getFullYear(), anchor.getMonth() + n, 1) : addDays(anchor, view === 'week' ? 7 * n : 35 * n);
	}
	function goToday() {
		anchor = new Date(today.getFullYear(), today.getMonth(), today.getDate());
	}
	function setHref(k: string, v: string | null): string {
		const u = new URL(page.url.href);
		if (v) u.searchParams.set(k, v);
		else u.searchParams.delete(k);
		return u.pathname + u.search;
	}
	const fmt = (d: Date, o: Intl.DateTimeFormatOptions) => d.toLocaleDateString('en-US', o);
	const rangeWords = $derived(
		view === 'month' ? fmt(anchor, { month: 'long', year: 'numeric' }) : `${fmt(range.from, { month: 'short', day: 'numeric' })} to ${fmt(addDays(range.to, -1), { month: 'short', day: 'numeric' })}`
	);
	const colorOf = (e: CalEntry) => CHIP_COLOR[chipOf(e, titles)];
	const artOf = (e: CalEntry) => e.still || e.backdrop || e.poster;
	const listDays = $derived([...byDayMap.keys()].filter((k) => k >= ymd(range.from) && k < ymd(range.to)).sort());
	const dayLabel = (k: string) => {
		const d = new Date(`${k}T12:00:00`);
		if (k === todayKey) return `Today · ${fmt(d, { weekday: 'long', month: 'short', day: 'numeric' })}`;
		if (k === ymd(addDays(today, 1))) return `Tomorrow · ${fmt(d, { weekday: 'long', month: 'short', day: 'numeric' })}`;
		return fmt(d, { weekday: 'long', month: 'short', day: 'numeric' });
	};
</script>

{#snippet card(e: CalEntry, big: boolean)}
	{@const st = statusOf(e, usual.get(e.title_id))}
	<a class="cc" class:big href={hrefOf(e)} style:--c={colorOf(e)} data-testid="harbor-cal-card">
		{#if big}
			{#if artOf(e)}<img src={sized(artOf(e)!, 'backdrop', 300)} alt="" loading="lazy" decoding="async" />{:else}<span class="blank"></span>{/if}
		{/if}
		<b>{e.name}</b>
		<span class="what">{st.what}</span>
		<span class="when {st.tone}"><i></i>{st.when}</span>
	</a>
{/snippet}

<svelte:head><title>Calendar · Harbor</title></svelte:head>

<section class="hc" data-testid="harbor-calendar">
	<header class="hc-head">
		<span class="hc-ico" aria-hidden="true"><Icon name="calendar" size={22} /></span>
		<h1>Calendar</h1>
		<span class="range">{rangeWords}</span>
		<span class="grow"></span>
		<button type="button" class="ib" aria-label="Back" onclick={() => step(-1)}><Icon name="chevronLeft" size={18} /></button>
		<button type="button" class="btn" onclick={goToday}>Today</button>
		<button type="button" class="ib" aria-label="Next" onclick={() => step(1)}><Icon name="chevronRight" size={18} /></button>
		{#if !phone}
			<div class="seg" role="group" aria-label="View">
				{#each ['week', 'month', 'list'] as CalView[] as v (v)}<a href={setHref('view', v === 'week' ? null : v)} class:on={view === v}>{v[0].toUpperCase() + v.slice(1)}</a>{/each}
			</div>
		{/if}
	</header>

	<div class="hx-bar">
		<div class="chips" role="group" aria-label="Show">
			{#each CHIPS as c (c.id)}<a class="hx-chip" class:on={chip === c.id} style:--c={CHIP_COLOR[c.id]} href={setHref('only', c.id === 'all' ? null : c.id)}>{c.label}</a>{/each}
		</div>
		<span class="grow"></span>
		<span class="note">Times are when Harbor usually gets it</span>
	</div>

	{#if failed && !entries.length}
		<div class="empty"><p>Harbor could not read the calendar: {failed}</p><button type="button" class="btn" onclick={() => void load(range.from, range.to)}>Try again</button></div>
	{:else if view === 'week'}
		<div class="week">
			{#each weekDays(weekStart(anchor)) as d (ymd(d))}
				{@const k = ymd(d)}
				<div class="col" class:today={k === todayKey}>
					<h2><b>{fmt(d, { weekday: 'short' })}</b> {k === todayKey ? 'Today' : fmt(d, { month: 'short', day: 'numeric' })}</h2>
					{#each byDayMap.get(k) ?? [] as e (keyOf(e))}{@render card(e, true)}{/each}
				</div>
			{/each}
		</div>
		{#if loaded && !shown.length}<p class="empty">Nothing Harbor follows comes out this week.</p>{/if}
	{:else if view === 'month'}
		<div class="month">
			{#each ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'] as w (w)}<span class="wd">{w}</span>{/each}
			{#each monthGrid(anchor) as d (ymd(d))}
				{@const k = ymd(d)}
				{@const items = byDayMap.get(k) ?? []}
				<div class="mday" class:other={d.getMonth() !== anchor.getMonth()} class:today={k === todayKey}>
					<span class="dn">{d.getDate()}</span>
					{#each items.slice(0, 3) as e (keyOf(e))}{@const st = statusOf(e, usual.get(e.title_id))}<a class="mi" href={hrefOf(e)} style:--c={colorOf(e)} title="{e.name} · {st.what} · {st.when}"><i class={st.tone}></i>{e.name}</a>{/each}
					{#if items.length > 3}<a class="mmore" href={setHref('view', 'list')}>+{items.length - 3} more</a>{/if}
				</div>
			{/each}
		</div>
	{:else}
		{#if loaded && !listDays.length}<p class="empty">Nothing Harbor follows comes out in the next five weeks.</p>{/if}
		{#each listDays as k (k)}
			<h2 class="sec" class:today={k === todayKey}>{dayLabel(k)}</h2>
			<div class="box">
				{#each byDayMap.get(k) ?? [] as e (keyOf(e))}
					{@const st = statusOf(e, usual.get(e.title_id))}
					<a class="lrow" href={hrefOf(e)} style:--c={colorOf(e)}>
						{#if e.poster}<img src={sized(e.poster, 'poster', 92)} alt="" loading="lazy" decoding="async" />{:else}<span class="pblank"></span>{/if}
						<span class="lmain"><b>{e.name}</b><span class="muted">{st.what}</span></span>
						<span class="when {st.tone}"><i></i>{st.when}</span>
					</a>
				{/each}
			</div>
		{/each}
	{/if}
	<p class="old"><a href={to('/calendar?old=1')}>Open the old Calendar</a> for following, filters and more.</p>
</section>

<style>
	.hc { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; min-width: 0; padding: 8px 0 64px; font-family: var(--font-ui); color: var(--text); }
	.grow { flex: 1; }
	.hc-head { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
	.hc-ico { width: 44px; height: 44px; display: grid; place-items: center; border-radius: var(--r-b); background: color-mix(in srgb, var(--sea-calendar) 16%, transparent); color: var(--sea-calendar); }
	.hc-head h1 { margin: 0; font: 600 var(--fs-6)/1.15 var(--font-ui); letter-spacing: -0.01em; }
	.range { color: var(--text-muted); font-size: var(--fs-3); }
	.btn { display: inline-flex; align-items: center; gap: 7px; height: 40px; padding: 0 16px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: var(--surface-2); color: var(--text); font: 500 var(--fs-2)/1 var(--font-ui); text-decoration: none; white-space: nowrap; cursor: pointer; }
	.btn:hover { background: var(--surface-3); }
	.ib { width: 36px; height: 36px; display: grid; place-items: center; border: 0; border-radius: var(--r-b); background: transparent; color: var(--text-muted); cursor: pointer; }
	.ib:hover { background: var(--surface-2); color: var(--text); }
	.btn:focus-visible, .ib:focus-visible, .hx-chip:focus-visible, .seg a:focus-visible, .cc:focus-visible, .lrow:focus-visible, .mi:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.seg { display: flex; padding: 3px; border: 1px solid var(--line-strong); border-radius: var(--r-b); }
	.seg a { padding: 9px 16px; border-radius: var(--r-s); color: var(--text-muted); font: 500 var(--fs-3)/1 var(--font-ui); text-decoration: none; }
	.seg a.on { background: var(--surface-3); color: var(--text); }
	.hx-bar { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
	.chips { display: flex; gap: 10px; overflow-x: auto; scrollbar-width: none; }
	.hx-chip { flex: none; display: inline-flex; align-items: center; height: 40px; padding: 0 18px; border-radius: var(--r-pill); border: 1px solid var(--line-strong); color: var(--text); font: 500 var(--fs-3)/1 var(--font-ui); text-decoration: none; }
	.hx-chip:hover { background: var(--surface-2); }
	.hx-chip.on { border-color: var(--c); background: color-mix(in srgb, var(--c) 16%, transparent); }
	.note { color: var(--text-muted); font-size: var(--fs-3); }
	.week { display: grid; grid-template-columns: repeat(7, minmax(0, 1fr)); gap: 14px; }
	.col { display: grid; align-content: start; gap: 12px; min-width: 0; }
	.col h2 { margin: 0; padding-bottom: 10px; border-bottom: 2px solid var(--line); color: var(--text-muted); font: 400 var(--fs-3)/1 var(--font-ui); white-space: nowrap; }
	.col h2 b { color: var(--text); font-weight: 600; }
	.col.today h2 { border-bottom-color: var(--sea-calendar); }
	.col.today h2 b { color: var(--sea-calendar); }
	.cc { display: grid; gap: 6px; padding: 10px 10px 12px 12px; border: 1px solid var(--line); border-left: 3px solid var(--c); border-radius: var(--r-b); background: var(--surface-1); color: var(--text); text-decoration: none; min-width: 0; }
	.cc:hover { background: var(--surface-2); }
	.cc img, .cc .blank { width: 100%; aspect-ratio: 16 / 10; object-fit: cover; border-radius: var(--r-s); background: var(--surface-3); margin-bottom: 6px; }
	.cc b { font-weight: 500; font-size: var(--fs-3); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.what { color: var(--text-muted); font-size: var(--fs-2); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.when { display: inline-flex; align-items: center; gap: 7px; color: var(--text-muted); font-size: var(--fs-2); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.cc .when { white-space: normal; align-items: flex-start; line-height: 1.3; }
	.cc .when i { margin-top: 5px; }
	.when i { width: 7px; height: 7px; flex: none; border-radius: 50%; background: var(--text-faint); }
	.when.here { color: var(--ok-text); }
	.when.here i { background: var(--ok); }
	.when.getting { color: var(--sea-downloads); }
	.when.getting i { background: var(--sea-downloads); }
	.when.late { color: var(--wait-text); }
	.when.late i { background: var(--wait); }
	.month { display: grid; grid-template-columns: repeat(7, minmax(0, 1fr)); border-top: 1px solid var(--line); border-left: 1px solid var(--line); }
	.wd { padding: 10px; color: var(--text-muted); font-size: var(--fs-2); border-right: 1px solid var(--line); border-bottom: 1px solid var(--line); }
	.mday { min-height: 112px; padding: 8px; display: grid; align-content: start; gap: 4px; border-right: 1px solid var(--line); border-bottom: 1px solid var(--line); min-width: 0; }
	.mday.other { opacity: 0.45; }
	.dn { color: var(--text-muted); font-size: var(--fs-2); }
	.mday.today .dn { color: var(--sea-calendar); font-weight: 600; }
	.mi { display: flex; align-items: center; gap: 6px; padding: 3px 6px; border-radius: var(--r-s); background: color-mix(in srgb, var(--c) 12%, transparent); color: var(--text); font-size: var(--fs-2); text-decoration: none; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.mi i { width: 6px; height: 6px; flex: none; border-radius: 50%; background: var(--c); }
	.mi i.here { background: var(--ok); }
	.mmore { color: var(--text-muted); font-size: var(--fs-1); text-decoration: none; }
	.sec { margin: 8px 0 -4px; color: var(--text-muted); font: 600 var(--fs-2)/1 var(--font-ui); letter-spacing: 0.12em; text-transform: uppercase; }
	.sec.today { color: var(--sea-calendar); }
	.box { border: 1px solid var(--line); border-radius: var(--r-c); overflow: hidden; background: var(--surface-1); }
	.box > * + * { border-top: 1px solid var(--line); }
	.lrow { display: flex; align-items: center; gap: 14px; padding: 12px 16px; border-left: 3px solid var(--c); color: var(--text); text-decoration: none; }
	.lrow:hover { background: var(--surface-2); }
	.lrow img, .pblank { width: 40px; height: 60px; border-radius: var(--r-s); object-fit: cover; background: var(--surface-3); flex: none; }
	.lmain { flex: 1; min-width: 0; display: grid; gap: 4px; }
	.lmain b { font-weight: 500; font-size: var(--fs-3); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.muted { color: var(--text-muted); font-size: var(--fs-2); }
	.empty { display: grid; justify-items: start; gap: 10px; margin: 8px 0; color: var(--text-muted); font-size: var(--fs-3); }
	.old { margin: 12px 0 0; color: var(--text-faint); font-size: var(--fs-2); }
	.old a { color: var(--sea-home); }
	@media (max-width: 1100px) {
		.week { grid-template-columns: repeat(4, minmax(0, 1fr)); }
	}
	@media (max-width: 767px) {
		.hc-ico, .range, .note { display: none; }
		.hc-head h1 { font-size: var(--fs-5); }
		.lrow { flex-wrap: wrap; }
		.lrow .when { width: 100%; padding-left: 54px; }
	}
</style>
