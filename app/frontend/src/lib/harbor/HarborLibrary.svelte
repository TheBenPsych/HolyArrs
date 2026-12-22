<!-- Harbor's Library pages (redesign 3, part 2; redrawn in redesign 4, batch 4,
     Ben 2026-12-21). Movies, Shows, Anime, Music and Manga all work the same
     way. The page's name says how things are, the filters are tabs under it,
     and every cover is in colour only as far as it is here, so what is missing
     or on its way shows by itself; one line under the name says what is going
     on. The list is for changing several at once (quality rule, follow, look
     for missing, move, remove), which replaces Sonarr's and Radarr's Mass
     editor. Extras Ben said yes to: the A to Z jump bar, space by kind, and
     each page remembering pictures or list. HolyArrs's own list (saved filters
     and the rest) stays one click away under "More filters". -->
<script lang="ts">
	import HarborEmpty from './HarborEmpty.svelte';
	import HarborTide from './HarborTide.svelte';
	import { onMount, tick, untrack } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import Icon from '#lib/ui/Icon.svelte';
	import Menu, { type MenuItem } from '#lib/ui/Menu.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { live } from '#lib/core/live.svelte.ts';
	import type { TitleView } from '#lib/core/types.ts';
	import { deleteBody, libraryGrid, partsNow } from '#lib/mediafiles/index.ts';
	import type { MangaView } from './manga.ts';
	import HarborSongs from './HarborSongs.svelte';
	import HarborPlaylist from './HarborPlaylist.svelte';
	import { pageHead } from './page-head.svelte.ts';
	import { gb, matchesWords, onShelfOf, readShelf, shelvesFor, type ShelfId } from './shelves.ts';
	import {
		ADD_WORD, FIND_WORD, KIND_NAME, LETTERS, LIB_SORT_NAME, chipCounts, chipName, chipsFor, coverWords, hereWords, letterStarts, libTitle, loadView, nextWords,
		passesChip, readChip, readLibSort, saveView, sortLibrary, spaceByKind, tideOf, underLine, type LibSort, type LibView
	} from './library.ts';

	const PAGE = 120;

	let titles = $state<TitleView[]>([]);
	let loaded = $state(false);
	let failed = $state('');
	let manga = $state<MangaView | null>(null);
	let songsOpen = $state(false);
	let playlistOpen = $state(false);
	let rules = $state<{ id: number; name: string; kinds: string[] }[]>([]);
	let folders = $state<{ id: number; path: string; kind: string; label: string }[]>([]);
	let limit = $state(PAGE);
	let q = $state('');
	let more = $state<HTMLElement | null>(null);
	let picked = $state(new Set<number>());
	let busy = $state(false);
	let confirmRemove = $state(false);

	const manage = $derived(session.can('manage_library') && !session.kid);
	const partOn = (part: string) => partsNow.answer?.parts.find((p) => p.part === part)?.on !== false;
	const kinds = $derived(shelvesFor({ kid: !!session.kid, manage, music: partOn('music'), movies: partOn('movies'), shows: partOn('shows') }));
	const params = $derived(page.url.searchParams);
	const kind = $derived<ShelfId>(readShelf(params.get('kind'), kinds));
	const chip = $derived(readChip(params.get('only'), kind));
	const sort = $derived<LibSort>(readLibSort(params.get('order')));

	// Pictures or list, remembered per page (Ben 2026-11-30).
	let view = $state<LibView>('pictures');
	$effect(() => {
		view = kind === 'manga' ? 'pictures' : loadView(kind);
	});
	// Phones always get pictures (the approved phone Library); the list is for bigger screens.
	let phone = $state(false);
	onMount(() => {
		const mq = window.matchMedia('(max-width: 767px)');
		const set = () => (phone = mq.matches);
		set();
		mq.addEventListener('change', set);
		return () => mq.removeEventListener('change', set);
	});
	const shownView = $derived<LibView>(phone ? 'pictures' : view);
	function setView(v: LibView) {
		view = v;
		saveView(kind, v);
		picked = new Set();
	}

	const onKind = $derived(kind === 'manga' ? [] : onShelfOf(titles, kind));
	const counts = $derived(chipCounts(onKind, kind));
	const shown = $derived(sortLibrary(onKind.filter((t) => passesChip(t, chip) && (!q.trim() || matchesWords(t.name, q))), sort));
	const kindBytes = $derived(onKind.reduce((n, t) => n + (t.size_bytes ?? 0), 0));
	const space = $derived(manage ? spaceByKind(titles) : []);
	const allBytes = $derived(space.reduce((n, s) => n + s.bytes, 0));
	let spaceOpen = $state(false);
	const chips = $derived(chipsFor(kind).filter((c) => c === 'all' || counts[c] > 0 || chip === c));

	// This page draws its own tabs, so the thin bar on top does not repeat them; the row's other pages (Stats, Tidy) stand at their end.
	$effect(() => {
		untrack(() => (pageHead.heads += 1));
		return () => untrack(() => (pageHead.heads -= 1));
	});
	const others = $derived((pageHead.row?.tabs ?? []).filter((x) => !x.href.startsWith('/library?')).map((x) => ({ label: x.label, href: pageHead.link(x.href) })));
	const starts = $derived(sort === 'name' ? letterStarts(shown) : new Map<string, number>());

	const mangaShelf = $derived((manga?.series ?? []).filter((s) => s.chapters > 0 || (s.volumes ?? 0) > 0));
	const mangaShown = $derived(mangaShelf.filter((s) => !q.trim() || matchesWords(s.series, q)).sort((a, b) => (sort === 'name' ? 0 : (b.new ?? 0) - (a.new ?? 0)) || a.series.localeCompare(b.series)));
	const mangaWords = (s: MangaView['series'][number]) => ((s.new ?? 0) > 0 ? { text: `${s.new} new`, tone: 'here' } : s.gaps?.length ? { text: `${s.gaps.length} missing`, tone: 'wait' } : { text: mangaLine(s.chapters, s.volumes), tone: '' });
	const mangaMissing = $derived(mangaShelf.filter((s) => s.gaps?.length).length);
	const title = $derived(!loaded || (kind === 'manga' && !manga) ? KIND_NAME[kind] : kind === 'manga' ? (mangaShelf.length ? `${mangaShelf.length.toLocaleString('en-US')} manga series${mangaMissing ? `, ${mangaMissing} with gaps` : ''}` : 'No manga yet') : libTitle(kind, onKind));
	const mangaCover = (series: string) => to(`/api/v1/harbor/manga/shelf-cover?series=${encodeURIComponent(series)}`);
	const mangaLine = (n: number, v?: number) => (n ? `${n.toLocaleString('en-US')} ${n === 1 ? 'chapter' : 'chapters'}` : `${(v ?? 0).toLocaleString('en-US')} ${v === 1 ? 'volume' : 'volumes'}`);

	async function load() {
		try {
			titles = await libraryGrid();
			failed = '';
		} catch (e) {
			failed = message(e);
		} finally {
			loaded = true;
		}
	}

	onMount(() => {
		void load();
		if (manage) {
			void api.get<MangaView>('/harbor/manga').then((m) => (manga = m), () => {});
			void api.get<{ pick_rules: typeof rules }>('/pick-rules').then((r) => (rules = r.pick_rules ?? []), () => {});
			void api.get<{ library_folders: typeof folders }>('/library-folders').then((r) => (folders = r.library_folders ?? []), () => {});
		}
		// One reload a couple of seconds after the last change, and none while
		// the tab is hidden (gap check round 2: every change used to reload the
		// whole library back to back).
		let soon: ReturnType<typeof setTimeout> | undefined;
		let running = false, again = false, missed = false;
		const run = async () => {
			if (document.visibilityState !== 'visible') return void (missed = true);
			if (running) return void (again = true);
			running = true;
			await load();
			running = false;
			if (again) ((again = false), reload());
		};
		const reload = () => {
			clearTimeout(soon);
			soon = setTimeout(() => void run(), 2000);
		};
		const back = () => {
			if (document.visibilityState === 'visible' && missed) ((missed = false), reload());
		};
		document.addEventListener('visibilitychange', back);
		const offs = [live.on('title', reload), live.on('slot', reload), live.on('resync', reload)];
		return () => (offs.forEach((off) => off()), clearTimeout(soon), document.removeEventListener('visibilitychange', back));
	});

	// Show more as the page scrolls (2,700 movies stay quick).
	$effect(() => {
		const el = more;
		if (!el) return;
		const io = new IntersectionObserver((es) => es.some((e) => e.isIntersecting) && (limit += PAGE), { rootMargin: '900px' });
		io.observe(el);
		return () => io.disconnect();
	});
	let lastKey = '';
	$effect(() => {
		const key = `${kind}|${chip}|${sort}|${q}|${view}`;
		if (key !== lastKey) {
			lastKey = key;
			limit = PAGE;
			picked = new Set();
			confirmRemove = false;
		}
	});

	function href(set: Record<string, string | null>): string {
		const u = new URL(page.url.href);
		for (const [k, v] of Object.entries(set)) {
			if (v) u.searchParams.set(k, v);
			else u.searchParams.delete(k);
		}
		return u.pathname + u.search;
	}
	const sortItems = $derived<MenuItem[]>((Object.keys(LIB_SORT_NAME) as LibSort[]).map((s) => ({ label: LIB_SORT_NAME[s], checked: s === sort, onselect: () => goto(href({ order: s === 'added' ? null : s }), { reset: false }) })));
	const moreItems = $derived<MenuItem[]>([
		...others.map((o) => ({ label: o.label, href: o.href })),
		...(kind === 'manga' ? [] : [{ label: 'More filters', sub: 'Saved filters, kept, asked by, collections', href: href({ list: '1', only: null, order: null }) }])
	]);
	// A phone has room for one button: which ones to show, their order, then the other pages.
	const phoneItems = $derived<MenuItem[]>([
		{ kind: 'heading', label: 'Show' },
		...chips.map((c) => ({ label: chipName(c), hint: counts[c].toLocaleString('en-US'), checked: chip === c, onselect: () => void goto(href({ only: c === 'all' ? null : c }), { reset: false }) })),
		{ kind: 'heading', label: 'Order' },
		...sortItems,
		{ kind: 'separator' },
		...moreItems
	]);
	const addHref = $derived(kind === 'manga' ? to('/discover?kind=manga') : kind === 'artist' ? to('/discover?kind=music') : to(kind === 'movie' || kind === 'show' || kind === 'anime' ? `/discover?kind=${kind}` : '/discover'));

	// The A to Z jump bar: sorts A to Z if needed, then goes to the first title of that letter.
	async function jump(letter: string) {
		if (sort !== 'name') {
			await goto(href({ order: 'name' }), { reset: false });
			await tick();
		}
		const i = letterStarts(shown).get(letter);
		if (i == null) return;
		if (i >= limit) limit = i + PAGE;
		await tick();
		document.querySelector<HTMLElement>(`[data-lib-i="${i}"]`)?.scrollIntoView({ block: 'start', behavior: 'smooth' });
	}

	// ---------- Ticking several (list) ----------
	const pickedTitles = $derived(shown.filter((t) => picked.has(t.id)));
	const allPicked = $derived(shown.length > 0 && pickedTitles.length === shown.length);
	function toggle(id: number) {
		const n = new Set(picked);
		if (n.has(id)) n.delete(id);
		else n.add(id);
		picked = n;
		confirmRemove = false;
	}
	function pickAll() {
		picked = allPicked ? new Set() : new Set(shown.map((t) => t.id));
	}
	async function each(run: (id: number) => Promise<unknown>): Promise<number> {
		let bad = 0;
		for (const t of pickedTitles) await run(t.id).catch(() => bad++);
		return bad;
	}
	async function bulk(what: string, run: (id: number) => Promise<unknown>, done: string, reload = true) {
		const n = pickedTitles.length;
		if (!n || busy) return;
		busy = true;
		const bad = await each(run);
		busy = false;
		toasts.push(bad ? `${what}: ${n - bad} of ${n} done. ${bad} did not work.` : done, bad ? 'fail' : 'ok');
		if (reload) await load();
	}
	const n = $derived(pickedTitles.length);
	const things = $derived(n === 1 ? '1 title' : `${n} titles`);
	const ruleItems = $derived.by<MenuItem[]>(() => {
		const need = new Set(pickedTitles.map((t) => (t.kind === 'artist' ? 'music' : t.kind)));
		return rules
			.filter((r) => !r.kinds.length || [...need].every((k) => r.kinds.includes(k)))
			.map((r) => ({ label: r.name, onselect: () => bulk('Quality rule', (id) => api.put(`/titles/${id}`, { pick_rules_id: r.id }), `${things} now use ${r.name}.`) }));
	});
	const followItems = $derived<MenuItem[]>([
		{ label: 'Follow', icon: 'check', onselect: () => bulk('Follow', (id) => api.put(`/titles/${id}`, { keep_up_to_date: true }), `Harbor now follows ${things}.`) },
		{ label: 'Stop following', icon: 'x', onselect: () => bulk('Stop following', (id) => api.put(`/titles/${id}`, { keep_up_to_date: false }), `Harbor stopped following ${things}.`) }
	]);
	const moveItems = $derived.by<MenuItem[]>(() => {
		const ks = new Set(pickedTitles.map((t) => (t.kind === 'artist' ? 'music' : t.kind)));
		if (ks.size !== 1) return [{ label: 'Pick one kind to move', disabled: true }];
		const k = [...ks][0];
		const list = folders.filter((f) => f.kind === k);
		return list.length > 1 ? list.map((f) => ({ label: f.label || f.path, sub: f.path, onselect: () => bulk('Move', (id) => api.post(`/titles/${id}/move`, { library_folder_id: f.id, apply: true }), `Moving ${things} to ${f.label || f.path}.`) })) : [{ label: 'There is only one folder for these', disabled: true }];
	});
	function lookForMissing() {
		void bulk('Look for missing', (id) => api.post(`/titles/${id}/search`, {}), `Harbor is looking for what is missing in ${things}.`, false);
	}
	async function remove() {
		if (!confirmRemove) return void (confirmRemove = true);
		confirmRemove = false;
		await bulk('Remove', (id) => api.post(`/titles/${id}/delete`, deleteBody({}, false, false, true)), `Removed ${things} from Harbor. The files stay on Tower.`);
		picked = new Set();
	}
</script>

{#snippet cover(name: string, link: string, src: string | undefined, tide: { p: number | null; dim: boolean; still: boolean }, words: { text: string; tone: string }, square = false)}
	<a class="cov" href={link}>
		<HarborTide {src} {name} progress={tide.p} dim={tide.dim} still={tide.still} {square} width={190} />
		<b>{name}</b>
		{#if words.text}<small class={words.tone}>{words.text}</small>{/if}
	</a>
{/snippet}

{#snippet head(label: string, by: LibSort)}
	<span role="columnheader" aria-sort={sort === by ? (by === 'name' ? 'ascending' : 'descending') : undefined}><a href={href({ order: by === 'added' || sort === by ? null : by })} data-sveltekit-noscroll>{label}{#if sort === by}<Icon name={by === 'name' ? 'chevronUp' : 'chevronDown'} size={14} />{/if}</a></span>
{/snippet}

<section class="hl" data-testid="harbor-library">
	<header class="hb-head">
		<div>
			<h1>{title}</h1>
			{#if kind !== 'manga' && loaded && kindBytes}
				<p class="sizes"><span>{gb(kindBytes)}{#if space.length > 1}{' '}of the {gb(allBytes)} in Harbor{/if}</span>{#if space.length > 1}<button type="button" class="ask" aria-expanded={spaceOpen} onclick={() => (spaceOpen = !spaceOpen)} data-testid="harbor-space-open">{spaceOpen ? 'Hide' : 'Space by kind'}</button>{/if}</p>
			{:else if kind === 'manga'}<p>Every chapter and volume on Tower</p>{/if}
		</div>
		<div class="tools">
			<label class="hb-find">
				<Icon name="search" size={17} />
				<input type="search" bind:value={q} placeholder={FIND_WORD[kind]} aria-label="Find in {KIND_NAME[kind]}" data-testid="harbor-lib-find" />
			</label>
			{#if kind !== 'manga'}
				<div class="hb-menu only-phone"><Menu label="Filter and order" variant="button" items={phoneItems} width={260}>{#snippet trigger()}<Icon name="sliders" size={18} />{/snippet}</Menu></div>
				<div class="hb-menu only-pc"><Menu label="Order" variant="button" items={sortItems} width={200}>{#snippet trigger()}<span>{LIB_SORT_NAME[sort]}</span><Icon name="chevronDown" size={15} />{/snippet}</Menu></div>
				<div class="hb-seg only-pc" role="group" aria-label="Pictures or list">
					<button type="button" aria-pressed={view === 'pictures'} title="Pictures" aria-label="Pictures" onclick={() => setView('pictures')} data-testid="harbor-lib-pictures"><Icon name="grid" size={17} /></button>
					<button type="button" aria-pressed={view === 'list'} title="List" aria-label="List" onclick={() => setView('list')} data-testid="harbor-lib-list"><Icon name="list" size={17} /></button>
				</div>
			{/if}
			{#if manage}<a class="hb-btn y" href={addHref} aria-label={ADD_WORD[kind]}><Icon name="plus" size={17} /><span class="only-pc">{ADD_WORD[kind]}</span></a>{/if}
		</div>
	</header>

	{#if spaceOpen && space.length > 1}
		<div class="hb-deck space" data-testid="harbor-space-by-kind">
			{#each space as s (s.id)}<a href={to(`/library?kind=${s.id}&order=size`)}><span>{KIND_NAME[s.id]}</span><i style:--w="{Math.max(1, (s.bytes / space[0].bytes) * 100)}%"></i><b>{gb(s.bytes)}</b></a>{/each}
		</div>
	{/if}

	{#if kinds.length > 1}
		<nav class="hb-tabs only-phone" aria-label="Library kinds">
			{#each kinds as k (k)}<a href={to(`/library?kind=${k}`)} aria-current={k === kind ? 'page' : undefined}>{KIND_NAME[k]}</a>{/each}
		</nav>
	{/if}
	{#if kind !== 'manga' || others.length}
		<nav class="hb-tabs only-pc" aria-label="Show only">
			{#each kind === 'manga' ? [] : chips as c (c)}
				<a href={href({ only: c === 'all' ? null : c })} aria-current={chip === c ? 'page' : undefined} data-sveltekit-noscroll data-testid="harbor-chip-{c}">{chipName(c)}{#if c !== 'all'}<span class="n" class:wait={c === 'missing'}>{counts[c].toLocaleString('en-US')}</span>{/if}</a>
			{/each}
			<span class="rest">
				{#each others as o (o.href)}<a href={o.href}>{o.label}</a>{/each}
				{#if kind !== 'manga'}<a href={href({ list: '1', only: null, order: null })} title="HolyArrs's full list: saved filters, kept, asked by, collections">More filters</a>{/if}
			</span>
		</nav>
	{/if}
	{#if chip !== 'all'}<p class="now only-phone">Showing: {chipName(chip).toLowerCase()} <a href={href({ only: null })}>Show all</a></p>{/if}

	{#if manage && kind === 'artist'}
		<p class="extra">
			<button type="button" class="hb-btn" onclick={() => (songsOpen = true)} data-testid="harbor-just-song"><Icon name="music" size={16} />Get just one song</button>
			<button type="button" class="hb-btn" onclick={() => (playlistOpen = true)} data-testid="harbor-get-playlist"><Icon name="list" size={16} />Get a playlist</button>
		</p>
	{/if}

	{#if failed && !titles.length}
		<div class="hb-empty"><b>Harbor could not load the Library</b>{failed} <button type="button" class="hb-btn" onclick={() => ((loaded = false), void load())}>Try again</button></div>
	{:else if kind === 'manga'}
		{#if manga && !mangaShown.length}
			<div class="hb-empty"><b>{q ? `No manga matches “${q}”` : 'No manga yet'}</b>{q ? 'Try fewer letters, or press Add manga to look on every site.' : 'Press Add manga to find a series.'}</div>
		{/if}
		<ul class="wall">
			{#each mangaShown as s (s.series)}
				<li>{@render cover(s.series, to(`/library/manga/series?title=${encodeURIComponent(s.series)}`), mangaCover(s.series), { p: null, dim: false, still: true }, mangaWords(s))}</li>
			{/each}
		</ul>
	{:else if loaded && !shown.length}
		<div class="hb-empty"><b>{q ? `Nothing in ${KIND_NAME[kind]} matches “${q}”` : chip !== 'all' ? 'Nothing here right now' : `${KIND_NAME[kind]} is empty so far`}</b>{q ? `Press ${ADD_WORD[kind]} to look outside your library.` : chip !== 'all' ? '' : `Press ${ADD_WORD[kind]} to find something.`}</div>
	{:else if shownView === 'pictures'}
		<ul class="wall" class:square={kind === 'artist'} data-testid="harbor-lib-wall">
			{#each shown.slice(0, limit) as t, i (t.id)}
				<li data-lib-i={i} data-title-id={t.id}>{@render cover(t.name, to(`/library/${t.id}`), t.artwork?.[0], tideOf(t), coverWords(t), kind === 'artist')}</li>
			{/each}
		</ul>
	{:else}
		<div class="hb-deck table" class:ticks={manage} role="table" aria-label={KIND_NAME[kind]} data-testid="harbor-lib-table">
			<div class="line th" role="row">
				{#if manage}<span class="tick" role="columnheader"><input type="checkbox" checked={allPicked} indeterminate={n > 0 && !allPicked} aria-label="Tick all" onchange={pickAll} /></span>{/if}
				<span role="columnheader"></span>
				{@render head(kind === 'artist' ? 'Artist' : kind === 'movie' ? 'Movie' : 'Show', 'name')}
				{#if kind === 'movie'}{@render head('Year', 'year')}{:else}<span role="columnheader">{kind === 'artist' ? 'Songs here' : 'Episodes here'}</span>{/if}
				<span class="c-rule" role="columnheader">Quality rule</span>
				{@render head('Size', 'size')}
				<span class="c-next" role="columnheader">How it is</span>
			</div>
			{#each shown.slice(0, limit) as t, i (t.id)}
				{@const nx = nextWords(t)}
				{@const td = tideOf(t)}
				<div class="line" role="row" class:on={picked.has(t.id)} data-lib-i={i} data-title-id={t.id}>
					{#if manage}<span class="tick" role="cell"><input type="checkbox" checked={picked.has(t.id)} aria-label="Tick {t.name}" onchange={() => toggle(t.id)} /></span>{/if}
					<span class="c" role="cell"><HarborTide src={t.artwork?.[0]} name={t.name} progress={td.p} dim={td.dim} still={td.still} square={kind === 'artist'} width={36} /></span>
					<a class="name" role="cell" href={to(`/library/${t.id}`)}>{t.name}{#if kind !== 'movie' && underLine(t)}<small>{underLine(t)}</small>{/if}</a>
					<span role="cell">{kind === 'movie' ? (t.year ?? '') : hereWords(t).replace(/ songs?$/, '')}</span>
					<span class="c-rule" role="cell">{t.pick_rules_name ?? ''}</span>
					<span role="cell">{gb(t.size_bytes)}</span>
					<span class="c-next {nx.tone}" role="cell">{nx.text}</span>
				</div>
			{/each}
		</div>
	{/if}
	{#if kind !== 'manga' && shown.length > limit}<div class="more" bind:this={more}><button type="button" class="hb-btn" onclick={() => (limit += PAGE)}>Show more</button></div>{/if}

	{#if kind !== 'manga' && shown.length > 24}
		<nav class="az" aria-label="Jump to a letter" data-testid="harbor-az">
			{#each LETTERS as l (l)}<button type="button" disabled={sort === 'name' && !starts.has(l)} onclick={() => void jump(l)}>{l}</button>{/each}
		</nav>
	{/if}

	{#if manage && shownView === 'list' && n > 0}
		<div class="bulk" role="toolbar" aria-label="Change the ticked titles" data-testid="harbor-bulk">
			<b>{n.toLocaleString('en-US')} picked</b>
			<div class="hb-menu"><Menu label="Quality rule" variant="button" placement="above" items={ruleItems.length ? ruleItems : [{ label: 'No rule fits all of these', disabled: true }]} width={240}>{#snippet trigger()}<span>Quality rule</span><Icon name="chevronUp" size={14} />{/snippet}</Menu></div>
			<div class="hb-menu"><Menu label="Follow" variant="button" placement="above" items={followItems} width={200}>{#snippet trigger()}<span>Follow</span><Icon name="chevronUp" size={14} />{/snippet}</Menu></div>
			<div class="hb-menu"><Menu label="Move" variant="button" placement="above" items={moveItems} width={300}>{#snippet trigger()}<span>Move</span><Icon name="chevronUp" size={14} />{/snippet}</Menu></div>
			<button type="button" class="hb-btn" disabled={busy} onclick={lookForMissing}>Look for missing</button>
			<button type="button" class="hb-btn drop" disabled={busy} onclick={() => void remove()} data-testid="harbor-bulk-remove">{confirmRemove ? `Remove ${things}? The files stay` : 'Remove'}</button>
			<button type="button" class="hb-ib" aria-label="Untick all" title="Untick all" onclick={() => ((picked = new Set()), (confirmRemove = false))}><Icon name="x" size={17} /></button>
		</div>
	{/if}
</section>

{#if kind === 'artist'}<HarborSongs bind:open={songsOpen} /><HarborPlaylist bind:open={playlistOpen} />{/if}

<style>
	.hl { position: relative; min-width: 0; padding-bottom: 96px; font-family: var(--font-ui); color: var(--text); }
	.only-phone { display: none !important; }
	.tools { display: flex; align-items: center; gap: 8px; }
	.tools .hb-btn { min-height: 42px; }
	.hb-head { flex-wrap: nowrap; }
	.hb-head > div:first-child { flex: 1 0 auto; max-width: 50%; }
	.tools { flex: 0 1 auto; min-width: 0; justify-content: flex-end; }
	.hb-find { flex: 0 1 250px; width: auto; min-width: 168px; }
	.hb-seg button { width: 42px; padding: 0; }
	.sizes { display: flex; flex-wrap: wrap; gap: 2px 10px; }
	.ask { padding: 0; border: 0; border-bottom: 1px solid var(--line-strong); border-radius: 0; background: none; color: inherit; font: inherit; cursor: pointer; }
	.ask:hover { color: var(--text); border-color: currentColor; }

	.space { display: grid; gap: 2px; max-width: 640px; margin: -4px 0 20px; padding-block: 12px; }
	.space a { display: grid; grid-template-columns: 76px minmax(0, 1fr) 72px; align-items: center; gap: 14px; min-height: 34px; color: var(--text-muted); font: 400 var(--fs-2)/1.2 var(--font-ui); text-decoration: none; border-radius: var(--r-s); }
	.space a:hover { color: var(--text); }
	.space i { width: var(--w); height: 8px; border-radius: var(--r-s); background: var(--accent); opacity: 0.75; }
	.space a:hover i { opacity: 1; }
	.space b { color: var(--text); font-weight: 400; text-align: end; font-variant-numeric: tabular-nums; }

	.hb-tabs { margin-bottom: 24px; }
	.hb-tabs .n { margin-inline-start: 7px; color: var(--text-muted); font-size: var(--fs-2); font-weight: 400; }
	.hb-tabs .n.wait { color: var(--wait-text); }
	.rest { display: flex; gap: 22px; margin-inline-start: auto; }
	.now { margin: -8px 0 16px; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.now a { margin-inline-start: 8px; color: var(--accent-text); }
	.extra { display: flex; flex-wrap: wrap; gap: 8px; margin: -6px 0 22px; }

	/* Pictures */
	.wall { display: grid; grid-template-columns: repeat(auto-fill, minmax(148px, 1fr)); gap: 28px 20px; margin: 0; padding: 0; list-style: none; }
	.wall li { min-width: 0; scroll-margin-top: 24px; content-visibility: auto; contain-intrinsic-size: auto 290px; }
	.cov { display: block; border-radius: var(--r-cover); color: inherit; text-decoration: none; }
	.cov b { display: -webkit-box; margin-top: 10px; overflow: hidden; font: 500 var(--fs-3)/1.3 var(--font-ui); overflow-wrap: anywhere; -webkit-line-clamp: 2; line-clamp: 2; -webkit-box-orient: vertical; }
	.cov small { display: block; margin-top: 2px; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.cov:hover b, .name:hover { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 3px; }
	:is(.here, .coming):is(small, .c-next) { color: var(--accent-text); }
	.wait:is(small, .c-next) { color: var(--wait-text); }
	.cov:focus-visible, .ask:focus-visible, .space a:focus-visible, .line a:focus-visible, .az button:focus-visible { outline: none; box-shadow: var(--focus-ring); }

	/* List */
	.table { padding: 4px 20px 8px; }
	.line { display: grid; grid-template-columns: 36px minmax(150px, 2fr) minmax(90px, 0.7fr) minmax(90px, 0.8fr) 84px minmax(130px, 1fr); align-items: center; gap: 16px; min-height: 68px; color: var(--text-muted); font: 400 var(--fs-2)/1.35 var(--font-ui); scroll-margin-top: 24px; font-variant-numeric: tabular-nums; }
	.ticks .line { grid-template-columns: 20px 36px minmax(150px, 2fr) minmax(90px, 0.7fr) minmax(90px, 0.8fr) 84px minmax(130px, 1fr); }
	.line + .line { border-top: 1px solid var(--line); }
	.line.th { min-height: 46px; }
	.th a { display: inline-flex; align-items: center; gap: 5px; color: inherit; text-decoration: none; border-radius: var(--r-s); }
	.th a:hover, .th [aria-sort] a { color: var(--text); }
	.line.on { margin-inline: -20px; padding-inline: 20px; background: var(--accent-soft); }
	.tick { display: grid; }
	.tick input { width: 18px; height: 18px; margin: 0; accent-color: var(--accent); cursor: pointer; }
	.name { min-width: 0; color: var(--text); font: 500 var(--fs-3)/1.3 var(--font-ui); text-decoration: none; overflow-wrap: anywhere; border-radius: var(--r-s); }
	.name small { display: block; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.more { display: grid; place-items: center; padding: 28px 0 0; }

	/* A to Z jump bar down the right side */
	.az { position: fixed; right: 4px; top: 50%; translate: 0 -50%; z-index: 5; display: grid; }
	.az button { width: 24px; height: 20px; padding: 0; border: 0; border-radius: var(--r-s); background: none; color: var(--text-muted); font: 400 var(--fs-1)/1 var(--font-ui); cursor: pointer; }
	.az button:hover:not(:disabled) { color: var(--text); background: var(--surface-2); }
	.az button:disabled { opacity: 0.35; cursor: default; }

	/* What to do with the ticked ones */
	.bulk { position: fixed; left: var(--sidebar-expanded, 0px); right: 0; bottom: calc(20px + env(safe-area-inset-bottom)); z-index: 20; width: fit-content; max-width: calc(100vw - var(--sidebar-expanded, 0px) - 32px); margin: 0 auto; display: flex; flex-wrap: wrap; align-items: center; gap: 8px; padding: 10px 10px 10px 20px; border-radius: var(--r-c); background: var(--surface-1); box-shadow: 0 0 0 1px var(--line-strong), var(--shadow-lift); }
	.bulk b { margin-inline-end: 8px; font: 500 var(--fs-3)/1 var(--font-ui); }
	.bulk .drop { color: var(--fail-text); }

	@media (max-width: 1180px) and (min-width: 768px) {
		.hb-head { flex-wrap: wrap; }
		.hb-head > div:first-child { max-width: none; }
	}
	@media (max-width: 1280px) {
		.line { grid-template-columns: 36px minmax(150px, 2fr) 100px 84px minmax(120px, 1fr); }
		.ticks .line { grid-template-columns: 20px 36px minmax(150px, 2fr) 100px 84px minmax(120px, 1fr); }
		.c-rule { display: none; }
	}
	@media (max-width: 767px) {
		.only-pc { display: none !important; }
		.only-phone { display: flex !important; }
		.hb-menu.only-phone { display: contents !important; }
		.now.only-phone { display: block !important; }
		.hl { padding-bottom: 32px; }
		.hb-head { flex-wrap: wrap; margin-bottom: 14px; }
		.hb-head > div:first-child { flex: 1 1 100%; max-width: none; }
		.tools { flex: 1 1 100%; min-width: 0; }
		.hb-find { flex: 1; min-width: 0; }
		.tools .hb-btn { min-width: 46px; min-height: 46px; padding: 0; }
		.hb-tabs { margin-bottom: 18px; }
		.wall { grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 20px 12px; }
		.wall li { contain-intrinsic-size: auto 220px; }
		.cov b { margin-top: 8px; font-size: var(--fs-2); }
		.az { display: none; }
	}
</style>
