<!-- Harbor's Library pages (redesign 3, part 2; Ben approved batch 3 on
     2026-11-30). Movies, Shows, Anime, Music and Manga all work the same way:
     a plain header (find, sort, pictures or list, Add), quick filter chips,
     then pictures with a coloured line under each cover (green all here, blue
     coming in, amber some missing) or a list where several can be ticked for
     one bulk bar (quality rule, follow, look for missing, move, remove), which
     replaces Sonarr's and Radarr's Mass editor. Names stay under covers here.
     Extras Ben said yes to: the A to Z jump bar, space by kind, and each page
     remembering pictures or list. HolyArrs's own list (saved filters and the
     rest) stays one click away under "More filters". -->
<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import Icon from '#lib/ui/Icon.svelte';
	import Menu, { type MenuItem } from '#lib/ui/Menu.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { live } from '#lib/core/live.svelte.ts';
	import { sized } from '#lib/core/tmdb-image.ts';
	import type { TitleView } from '#lib/core/types.ts';
	import { deleteBody, libraryGrid, partsNow } from '#lib/mediafiles/index.ts';
	import type { MangaView } from './manga.ts';
	import HarborSongs from './HarborSongs.svelte';
	import HarborPlaylist from './HarborPlaylist.svelte';
	import { gb, matchesWords, onShelfOf, readShelf, shelvesFor, type ShelfId } from './shelves.ts';
	import {
		ADD_WORD, KIND_LOOK, KIND_NAME, LETTERS, LIB_SORT_NAME, chipCounts, chipName, chipsFor, countLine, coverLine, coverTag, hereOf, airedOf, hereWords,
		letterStarts, loadView, nextWords, passesChip, readChip, readLibSort, saveView, sortLibrary, spaceByKind, underLine, type LibSort, type LibView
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
	const look = $derived(KIND_LOOK[kind]);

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
	const starts = $derived(sort === 'name' ? letterStarts(shown) : new Map<string, number>());

	const mangaShelf = $derived((manga?.series ?? []).filter((s) => s.chapters > 0 || (s.volumes ?? 0) > 0));
	const mangaShown = $derived(mangaShelf.filter((s) => !q.trim() || matchesWords(s.series, q)).sort((a, b) => (sort === 'name' ? 0 : (b.new ?? 0) - (a.new ?? 0)) || a.series.localeCompare(b.series)));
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
		let again = false, running = false;
		const reload = async () => {
			if (running) return void (again = true);
			running = true;
			await load();
			running = false;
			if (again) ((again = false), void reload());
		};
		const offs = [live.on('title', reload), live.on('slot', reload), live.on('resync', reload)];
		return () => offs.forEach((off) => off());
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
	const addHref = $derived(kind === 'manga' ? to('/library/manga') : kind === 'artist' ? to('/explore?kind=music') : to('/explore'));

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

<section class="hl" data-testid="harbor-library" style:--kc={look.color}>
	<header class="hl-head">
		<span class="hl-ico" aria-hidden="true"><Icon name={look.icon} size={22} /></span>
		<h1>{KIND_NAME[kind]}</h1>
		<span class="hl-grow"></span>
		<label class="hl-find">
			<Icon name="search" size={17} />
			<input type="search" bind:value={q} placeholder="Find in {KIND_NAME[kind]}" aria-label="Find in {KIND_NAME[kind]}" data-testid="harbor-lib-find" />
		</label>
		{#if kind !== 'manga'}
			<div class="hl-menu">
				<Menu label="Sort" variant="button" items={sortItems} width={200}>
					{#snippet trigger()}<span>{LIB_SORT_NAME[sort]}</span><Icon name="chevronDown" size={15} />{/snippet}
				</Menu>
			</div>
			<div class="hl-seg" role="group" aria-label="Pictures or list">
				<button type="button" class:on={view === 'pictures'} aria-pressed={view === 'pictures'} title="Pictures" aria-label="Pictures" onclick={() => setView('pictures')} data-testid="harbor-lib-pictures"><Icon name="grid" size={17} /></button>
				<button type="button" class:on={view === 'list'} aria-pressed={view === 'list'} title="List" aria-label="List" onclick={() => setView('list')} data-testid="harbor-lib-list"><Icon name="list" size={17} /></button>
			</div>
		{/if}
		{#if manage && kind === 'artist'}
			<button type="button" class="btn" onclick={() => (songsOpen = true)} data-testid="harbor-just-song"><Icon name="music" size={16} /><span class="add-word">Just this song</span></button>
			<button type="button" class="btn" onclick={() => (playlistOpen = true)} data-testid="harbor-get-playlist"><Icon name="list" size={16} /><span class="add-word">Get a playlist</span></button>
		{/if}
		{#if manage}<a class="btn primary" href={addHref}><Icon name="plus" size={16} /><span class="add-word">{ADD_WORD[kind]}</span></a>{/if}
	</header>

	{#if kinds.length > 1}
		<nav class="hl-kinds" aria-label="Library kinds">
			{#each kinds as k (k)}<a href={to(`/library?kind=${k}`)} class:on={k === kind} aria-current={k === kind ? 'page' : undefined}>{KIND_NAME[k]}</a>{/each}
		</nav>
	{/if}

	{#if kind !== 'manga'}
		<div class="hl-chips">
			<div class="hl-chiprow" role="group" aria-label="Show only">
				{#each chipsFor(kind) as c (c)}
					{#if c === 'all' || counts[c] > 0 || chip === c}
						<a class="hl-chip" class:on={chip === c} href={href({ only: c === 'all' ? null : c })} data-testid="harbor-chip-{c}">{chipName(kind, c)}<b>{counts[c].toLocaleString('en-US')}</b></a>
					{/if}
				{/each}
				<a class="hl-chip hl-quiet" href={href({ list: '1', only: null, order: null })} title="HolyArrs's full list: saved filters, kept, asked by, collections">More filters</a>
			</div>
			<span class="hl-grow"></span>
			{#if loaded && !failed}<span class="hl-count">{countLine(kind, onKind.length, kindBytes)}</span>{/if}
		</div>
		{#if space.length > 1}
			<p class="hl-space" data-testid="harbor-space-by-kind">
				<span class="lbl">Space</span>
				{#each space as s (s.id)}<span class="sp" style:--c={KIND_LOOK[s.id].color}><i></i>{KIND_NAME[s.id]} <b>{gb(s.bytes)}</b></span>{/each}
			</p>
		{/if}
	{/if}

	{#if failed && !titles.length}
		<div class="hl-empty"><p>Harbor could not load the Library: {failed}</p><button type="button" class="btn" onclick={() => ((loaded = false), void load())}>Try again</button></div>
	{:else if kind === 'manga'}
		{#if manga && !mangaShown.length}
			<p class="hl-empty">{q ? `No manga matches "${q}".` : 'No manga yet. Press Add manga to find a series.'}</p>
		{/if}
		<ul class="hl-wall">
			{#each mangaShown as s (s.series)}
				<li class="hl-card">
					<a class="hl-po" href={to(`/library/manga/series?title=${encodeURIComponent(s.series)}`)} aria-label={s.series}>
						<span class="hl-po-name">{s.series}</span>
						<img src={mangaCover(s.series)} alt="" loading="lazy" decoding="async" onerror={(e) => ((e.currentTarget as HTMLImageElement).style.display = 'none')} />
						{#if (s.new ?? 0) > 0}<span class="hl-tag green"><i></i>{s.new} new</span>{:else if s.gaps?.length}<span class="hl-tag amber"><i></i>{s.gaps.length} missing</span>{/if}
					</a>
					<span class="hl-bar {s.gaps?.length ? 'amber' : 'green'}"><i style:width="100%"></i></span>
					<span class="hl-cap">{s.series}</span>
					<span class="hl-sub">{mangaLine(s.chapters, s.volumes)}</span>
				</li>
			{/each}
		</ul>
	{:else if loaded && !shown.length}
		<p class="hl-empty">{q ? `Nothing in ${KIND_NAME[kind]} matches "${q}".` : chip !== 'all' ? 'Nothing here right now.' : `${KIND_NAME[kind]} is empty so far. Press ${ADD_WORD[kind]} to find something.`}</p>
	{:else if shownView === 'pictures'}
		<ul class="hl-wall" class:hl-square={kind === 'artist'} data-testid="harbor-lib-wall">
			{#each shown.slice(0, limit) as t, i (t.id)}
				{@const tag = coverTag(t)}
				{@const line = coverLine(t)}
				<li class="hl-card" data-lib-i={i} data-title-id={t.id}>
					<a class="hl-po" href={to(`/library/${t.id}`)} aria-label={t.name}>
						<span class="hl-po-name">{t.name}</span>
						{#if t.artwork?.[0]}<img src={sized(t.artwork[0], 'poster', 340)} alt="" loading="lazy" decoding="async" />{/if}
						{#if tag}<span class="hl-tag {tag.tone}"><i></i>{tag.text}</span>{/if}
					</a>
					<span class="hl-bar {line.tone}" title={hereWords(t)}><i style:width="{line.pct}%"></i></span>
					<span class="hl-cap">{t.name}</span>
					<span class="hl-sub">{underLine(t)}</span>
				</li>
			{/each}
		</ul>
	{:else}
		<div class="hl-table" role="table" aria-label={KIND_NAME[kind]} data-testid="harbor-lib-table">
			<div class="tr th" role="row">
				{#if manage}<span class="c-tick" role="columnheader"><input type="checkbox" checked={allPicked} indeterminate={n > 0 && !allPicked} aria-label="Tick all" onchange={pickAll} /></span>{/if}
				<span class="c-art" role="columnheader"></span>
				<span class="c-name" role="columnheader">{kind === 'artist' ? 'Artist' : kind === 'movie' ? 'Movie' : 'Show'}</span>
				<span class="c-n" role="columnheader">{kind === 'movie' ? 'Year' : kind === 'artist' ? 'Albums' : 'Seasons'}</span>
				<span class="c-here" role="columnheader">{kind === 'movie' ? 'Here' : kind === 'artist' ? 'Songs here' : 'Episodes here'}</span>
				<span class="c-rule" role="columnheader">Quality rule</span>
				<span class="c-size" role="columnheader">Size</span>
				<span class="c-next" role="columnheader">Next</span>
			</div>
			{#each shown.slice(0, limit) as t, i (t.id)}
				{@const line = coverLine(t)}
				{@const nx = nextWords(t)}
				<div class="tr" role="row" class:on={picked.has(t.id)} data-lib-i={i} data-title-id={t.id}>
					{#if manage}<span class="c-tick" role="cell"><input type="checkbox" checked={picked.has(t.id)} aria-label="Tick {t.name}" onchange={() => toggle(t.id)} /></span>{/if}
					<span class="c-art" role="cell">{#if t.artwork?.[0]}<img src={sized(t.artwork[0], 'poster', 92)} alt="" loading="lazy" decoding="async" />{/if}</span>
					<a class="c-name" role="cell" href={to(`/library/${t.id}`)}>{t.name}</a>
					<span class="c-n" role="cell">{underLine(t) || '—'}</span>
					<span class="c-here" role="cell">{#if t.kind !== 'movie'}<span class="hl-bar {line.tone}"><i style:width="{line.pct}%"></i></span>{/if}<span>{t.kind === 'movie' ? hereWords(t) : `${hereOf(t)} of ${airedOf(t)}`}</span></span>
					<span class="c-rule" role="cell">{t.pick_rules_name ?? '—'}</span>
					<span class="c-size" role="cell">{gb(t.size_bytes) || '—'}</span>
					<span class="c-next {nx.tone}" role="cell"><i></i>{nx.text}</span>
				</div>
			{/each}
		</div>
	{/if}
	{#if kind !== 'manga' && shown.length > limit}<div class="hl-more" bind:this={more}><button type="button" class="btn" onclick={() => (limit += PAGE)}>Show more</button></div>{/if}

	{#if kind !== 'manga' && shown.length > 24}
		<nav class="hl-az" aria-label="Jump to a letter" data-testid="harbor-az">
			{#each LETTERS as l (l)}<button type="button" disabled={sort === 'name' && !starts.has(l)} onclick={() => void jump(l)}>{l}</button>{/each}
		</nav>
	{/if}

	{#if manage && shownView === 'list' && n > 0}
		<div class="hl-bulk" role="toolbar" aria-label="Change the ticked titles" data-testid="harbor-bulk">
			<b>{n.toLocaleString('en-US')} picked</b>
			<span class="hl-dot" aria-hidden="true">·</span>
			<div class="hl-menu"><Menu label="Quality rule" variant="button" placement="above" items={ruleItems.length ? ruleItems : [{ label: 'No rule fits all of these', disabled: true }]} width={240}>{#snippet trigger()}<Icon name="sliders" size={15} /><span>Quality rule</span>{/snippet}</Menu></div>
			<div class="hl-menu"><Menu label="Follow" variant="button" placement="above" items={followItems} width={200}>{#snippet trigger()}<Icon name="check" size={15} /><span>Follow</span>{/snippet}</Menu></div>
			<button type="button" class="btn sm" disabled={busy} onclick={lookForMissing}><Icon name="search" size={15} />Look for missing</button>
			<div class="hl-menu"><Menu label="Move" variant="button" placement="above" items={moveItems} width={300}>{#snippet trigger()}<Icon name="folderMove" size={15} /><span>Move</span>{/snippet}</Menu></div>
			<button type="button" class="btn sm danger" disabled={busy} onclick={() => void remove()} data-testid="harbor-bulk-remove">{confirmRemove ? `Remove ${things}? Files stay` : 'Remove'}</button>
			<button type="button" class="hl-x" aria-label="Untick all" onclick={() => ((picked = new Set()), (confirmRemove = false))}><Icon name="x" size={16} /></button>
		</div>
	{/if}
</section>

{#if kind === 'artist'}<HarborSongs bind:open={songsOpen} /><HarborPlaylist bind:open={playlistOpen} />{/if}

<style>
	.hl { position: relative; display: grid; grid-template-columns: minmax(0, 1fr); gap: 14px; min-width: 0; padding: 8px 28px 96px 0; }
	.hl-grow { flex: 1; }
	.hl-head { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
	.hl-ico { width: 44px; height: 44px; display: grid; place-items: center; border-radius: var(--r-b); background: color-mix(in srgb, var(--kc) 16%, transparent); color: var(--kc); }
	.hl-head h1 { margin: 0 6px 0 4px; font: 600 var(--fs-6)/1.15 var(--font-ui); letter-spacing: -0.01em; }
	.hl-find { display: flex; align-items: center; gap: 8px; height: 40px; width: clamp(180px, 20vw, 300px); padding: 0 12px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: var(--surface-1); color: var(--text-faint); }
	.hl-find:focus-within { border-color: var(--accent); }
	.hl-find input { flex: 1; min-width: 0; border: 0; background: none; color: var(--text); font: 400 var(--fs-2)/1 var(--font-ui); outline: none; }
	.hl-find input::placeholder { color: var(--text-faint); }
	.hl-menu { display: contents; }
	.hl-menu :global(button[aria-haspopup]) { display: inline-flex; align-items: center; gap: 8px; height: 40px; padding: 0 12px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: var(--surface-1); color: var(--text); font: 500 var(--fs-2)/1 var(--font-ui); cursor: pointer; white-space: nowrap; }
	.hl-menu :global(button[aria-haspopup]:hover) { background: var(--surface-2); }
	.hl-seg { display: flex; height: 40px; padding: 3px; gap: 2px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: var(--surface-1); }
	.hl-seg button { width: 38px; display: grid; place-items: center; border: 0; border-radius: var(--r-s); background: none; color: var(--text-faint); cursor: pointer; }
	.hl-seg button.on { background: var(--surface-3); color: var(--text); }
	.hl-seg button:focus-visible, .hl-chip:focus-visible, .hl-po:focus-visible, .hl-az button:focus-visible, .btn:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.btn { display: inline-flex; align-items: center; gap: 6px; height: 40px; padding: 0 16px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: var(--surface-2); color: var(--text); font: 500 var(--fs-2)/1 var(--font-ui); text-decoration: none; white-space: nowrap; cursor: pointer; }
	.btn:hover:not(:disabled) { background: var(--surface-3); }
	.btn:disabled { opacity: 0.5; cursor: default; }
	.btn.sm { height: 34px; padding: 0 12px; font-size: var(--fs-2); }
	.btn.primary { background: var(--accent-fill); border-color: transparent; color: var(--accent-ink); font-weight: 600; }
	.btn.primary:hover { background: var(--accent-fill-hover); }
	.btn.danger { color: var(--fail-text); }

	.hl-kinds { display: none; gap: 8px; overflow-x: auto; scrollbar-width: none; }
	.hl-kinds a { flex: none; height: 38px; padding: 0 16px; display: grid; place-items: center; border-radius: var(--r-b); border: 1px solid var(--line-strong); color: var(--text-muted); font: 500 var(--fs-2)/1 var(--font-ui); text-decoration: none; }
	.hl-kinds a.on { border-color: var(--accent); background: var(--accent-soft); color: var(--text); }

	.hl-chips { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
	.hl-chiprow { display: flex; gap: 8px; flex-wrap: wrap; min-width: 0; }
	.hl-chip { display: inline-flex; align-items: center; gap: 8px; height: 36px; padding: 0 14px; border-radius: var(--r-b); border: 1px solid var(--line-strong); color: var(--text); font: 500 var(--fs-2)/1 var(--font-ui); text-decoration: none; white-space: nowrap; }
	.hl-chip b { font-weight: 500; color: var(--text-faint); }
	.hl-chip:hover { background: var(--surface-2); }
	.hl-chip.on { border-color: var(--accent); background: var(--accent-soft); }
	.hl-chip.on b { color: var(--accent-text); }
	.hl-chip.hl-quiet { border-style: dashed; color: var(--text-faint); }
	.hl-count { color: var(--text-muted); font: 400 var(--fs-2)/1 var(--font-ui); white-space: nowrap; }
	.hl-space { display: flex; flex-wrap: wrap; align-items: center; gap: 6px 16px; margin: -4px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.2 var(--font-ui); }
	.hl-space .lbl { color: var(--text-faint); text-transform: uppercase; letter-spacing: 0.08em; font-size: var(--fs-1); font-weight: 600; }
	.hl-space .sp { display: inline-flex; align-items: center; gap: 6px; }
	.hl-space i { width: 8px; height: 8px; border-radius: 50%; background: var(--c); }
	.hl-space b { color: var(--text); font-weight: 500; }

	/* Pictures */
	.hl-wall { list-style: none; margin: 4px 0 0; padding: 0; display: grid; grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); gap: 24px 18px; }
	.hl-card { display: grid; gap: 4px; min-width: 0; scroll-margin-top: 24px; }
	.hl-po { position: relative; display: block; aspect-ratio: 2 / 3; border-radius: var(--r-b); overflow: hidden; background: var(--surface-2); color: var(--text); text-decoration: none; }
	.hl-square .hl-po { aspect-ratio: 1; }
	.hl-po img { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; }
	.hl-po-name { position: absolute; inset: auto 10px 14px; text-align: center; font: 600 var(--fs-2)/1.25 var(--font-ui); letter-spacing: 0.06em; text-transform: uppercase; color: var(--text-muted); }
	.hl-po:hover img { filter: brightness(1.08); }
	.hl-tag { position: absolute; top: 8px; left: 8px; display: inline-flex; align-items: center; gap: 6px; max-width: calc(100% - 16px); padding: 5px 9px; border-radius: var(--r-s); background: rgb(8 13 21 / 86%); font: 500 var(--fs-1)/1 var(--font-ui); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.hl-tag i { flex: none; width: 7px; height: 7px; border-radius: 50%; background: currentColor; }
	.hl-tag.green { color: var(--ok); }
	.hl-tag.blue { color: var(--info); }
	.hl-tag.amber { color: var(--wait); }
	.hl-bar { display: block; height: 3px; margin-top: 6px; border-radius: var(--r-s); background: var(--line); overflow: hidden; }
	.hl-bar i { display: block; height: 100%; border-radius: var(--r-s); background: var(--c, var(--ok)); }
	.hl-bar.green { --c: var(--ok); }
	.hl-bar.blue { --c: var(--info); }
	.hl-bar.amber { --c: var(--wait); }
	.hl-bar.grey { --c: var(--text-faint); }
	.hl-cap { margin-top: 4px; font: 500 var(--fs-3)/1.3 var(--font-ui); color: var(--text); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.hl-sub { font: 400 var(--fs-2)/1.3 var(--font-ui); color: var(--text-muted); }

	/* List */
	.hl-table { border: 1px solid var(--line); border-radius: var(--r-c); overflow: hidden; background: var(--surface-1); }
	.tr { display: grid; grid-template-columns: 44px 48px minmax(140px, 1.6fr) minmax(80px, 0.8fr) minmax(150px, 1.4fr) minmax(90px, 0.8fr) 80px minmax(120px, 1fr); align-items: center; gap: 12px; min-height: 64px; padding: 0 18px; border-top: 1px solid var(--line); font: 400 var(--fs-2)/1.3 var(--font-ui); color: var(--text-muted); scroll-margin-top: 24px; }
	.tr.th { min-height: 44px; border-top: 0; color: var(--text-faint); font-size: var(--fs-2); }
	.tr.on { background: var(--surface-2); }
	.tr:not(.th):hover { background: var(--surface-2); }
	.hl-table:not(:has(.c-tick)) .tr { grid-template-columns: 48px minmax(140px, 1.6fr) minmax(80px, 0.8fr) minmax(150px, 1.4fr) minmax(90px, 0.8fr) 80px minmax(120px, 1fr); }
	.c-tick input { width: 18px; height: 18px; accent-color: var(--accent); cursor: pointer; }
	.c-art img { width: 34px; height: 50px; object-fit: cover; border-radius: var(--r-s); display: block; }
	.c-name { color: var(--text); font-weight: 500; text-decoration: none; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
	.c-name:hover { text-decoration: underline; }
	.c-here { display: flex; align-items: center; gap: 12px; }
	.c-here .hl-bar { width: 110px; margin: 0; flex: none; }
	.c-here span:last-child { white-space: nowrap; color: var(--text); }
	.c-rule, .c-size { color: var(--text); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.c-next { display: inline-flex; align-items: center; gap: 8px; white-space: nowrap; }
	.c-next i { width: 7px; height: 7px; border-radius: 50%; background: currentColor; flex: none; }
	.c-next.green { color: var(--ok-text); }
	.c-next.blue { color: var(--info-text); }
	.c-next.amber { color: var(--wait-text); }
	.c-next.grey { color: var(--text-faint); }

	.hl-more { display: grid; place-items: center; padding: 12px; }
	.hl-empty { display: grid; justify-items: start; gap: 10px; margin: 24px 0; color: var(--text-muted); font: 400 var(--fs-3)/1.4 var(--font-ui); }

	/* A to Z jump bar down the right side */
	.hl-az { position: fixed; right: 6px; top: 50%; transform: translateY(-50%); z-index: 5; display: grid; gap: 0; padding: 6px 2px; border-radius: var(--r-b); background: color-mix(in srgb, var(--bg) 80%, transparent); }
	.hl-az button { width: 22px; height: 19px; border: 0; padding: 0; background: none; color: var(--text-muted); font: 600 var(--fs-1)/1 var(--font-ui); cursor: pointer; border-radius: var(--r-s); }
	.hl-az button:hover:not(:disabled) { color: var(--accent-text); background: var(--surface-2); }
	.hl-az button:disabled { color: var(--line-strong); cursor: default; }

	/* The bulk bar */
	.hl-bulk { position: fixed; left: var(--sidebar-expanded, 0px); right: 0; bottom: calc(20px + env(safe-area-inset-bottom)); z-index: 20; width: fit-content; max-width: calc(100vw - var(--sidebar-expanded, 0px) - 32px); margin: 0 auto; display: flex; align-items: center; gap: 8px; padding: 10px 12px 10px 18px; border-radius: var(--r-c); border: 1px solid var(--line-strong); background: var(--surface-1); box-shadow: var(--shadow-lift); font: 500 var(--fs-2)/1 var(--font-ui); flex-wrap: wrap; }
	.hl-bulk b { font-weight: 600; font-size: var(--fs-3); }
	.hl-bulk .hl-dot { color: var(--text-faint); }
	.hl-bulk .hl-menu :global(button[aria-haspopup]) { height: 34px; font-size: var(--fs-2); background: var(--surface-2); }
	.hl-bulk .hl-x { width: 32px; height: 32px; display: grid; place-items: center; border: 0; border-radius: var(--r-b); background: none; color: var(--text-muted); cursor: pointer; }

	@media (max-width: 1100px) {
		.tr, .hl-table:not(:has(.c-tick)) .tr { grid-template-columns: 40px 44px minmax(120px, 1.6fr) minmax(130px, 1.4fr) minmax(110px, 1fr); }
		.c-n, .c-rule, .c-size { display: none; }
		.hl-table:not(:has(.c-tick)) .tr { grid-template-columns: 44px minmax(120px, 1.6fr) minmax(130px, 1.4fr) minmax(110px, 1fr); }
	}
	@media (max-width: 767px) {
		.hl { padding: 4px 0 96px; gap: 12px; }
		.hl-ico, .hl-chiprow .hl-chip.hl-quiet { display: none; }
		.hl-head h1 { font-size: var(--fs-5); }
		.hl-head .btn.primary { order: 2; }
		.hl-find { order: 5; width: 100%; }
		.hl-seg { display: none; }
		.hl-count { order: -1; flex-basis: 100%; }
		.add-word { display: none; }
		.btn.primary { width: 40px; padding: 0; justify-content: center; }
		.hl-kinds { display: flex; }
		.hl-chiprow { flex-wrap: nowrap; overflow-x: auto; scrollbar-width: none; }
		.hl-wall { grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 18px 10px; }
		.hl-az { display: none; }
		.hl-bulk { left: 0; max-width: calc(100vw - 24px); bottom: calc(76px + env(safe-area-inset-bottom)); }
		.tr, .hl-table:not(:has(.c-tick)) .tr { grid-template-columns: 32px 40px minmax(0, 1fr) auto; gap: 10px; padding: 0 12px; }
		.c-here { display: none; }
	}
</style>
