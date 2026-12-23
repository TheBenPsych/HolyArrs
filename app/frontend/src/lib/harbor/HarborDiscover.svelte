<!-- Angler's Find (picked by Ben): every page of the Find menu, by ?show=.
     Search takes a title or what you are in the mood for, and the words Angler
     understood come back as chips you can take off; the other pages are walls of
     covers (popular, out soon by day, new on each service, like what you have),
     whole collections, people, and sentences to start from. A title opens in
     place under its own line (HarborTitleOpen). -->
<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { page } from '$app/state';
	import { replaceState } from '$app/navigation';
	import Icon from '#lib/ui/Icon.svelte';
	import HarborCovers from './HarborCovers.svelte';
	import HarborPeople from './HarborPeople.svelte';
	import HarborWhole from './HarborWhole.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import type { TitleView } from '#lib/core/types.ts';
	import { libraryBrief } from '#lib/mediafiles/index.ts';
	import type { SuggestAnswer, SuggestRow } from '#lib/discover/index.ts';
	import { createBoardData } from './board-data.svelte.ts';
	import type { BoardCard } from './board.ts';
	import { becauseSeeds, DKINDS, NEW_ON, parseDKind, type DItem, type DKind } from './discover.ts';
	import { didYouMean } from './explore.ts';
	import { coverKey, coverOf, coverOfBook, isAnime, moodOn, MOODS, soonWords, standing, tabOfCover, toggleMood, type Cover, type FoundBook } from './finding.ts';
	import { FIND_PAGES, IDEAS, kindFor, parseShow, sectionsOf, soonGroups, takeTurns, type Section } from './find-pages.ts';
	import { createGetting } from './getting.svelte.ts';
	import type { MangaSearch, MangaView } from './manga.ts';

	const HIDE_KEY = 'harbor.discover.hideHave';
	const SERVICE_KEY = 'harbor.discover.service';

	const data = createBoardData();
	const getting = createGetting(() => void data.load());

	const show = $derived(parseShow(page.url.searchParams.get('show')));
	const about = $derived(FIND_PAGES[show]);
	let kind = $state<DKind>(kindFor(parseShow(page.url.searchParams.get('show')), parseDKind(page.url.searchParams.get('kind'))));
	let term = $state(page.url.searchParams.get('q') ?? '');
	let input = $state<HTMLInputElement>();
	let hide = $state(false);
	let service = $state(NEW_ON[0].id);
	let open = $state('');
	let phone = $state(false);
	let mangaOn = $state(false);
	let now = $state(new Date());

	const words = $derived(term.trim());
	const box = $derived(show === 'ideas' ? 'What are you in the mood for?' : phone ? 'A title, or a mood' : 'A title, or a word like space or funny');
	const boxed = $derived(show === 'search' || show === 'ideas');

	const readKept = (k: string) => {
		try {
			return localStorage.getItem(k);
		} catch {
			return null; // Private windows: it lasts this visit.
		}
	};
	const keep = (k: string, v: string) => {
		try {
			localStorage.setItem(k, v);
		} catch {
			// It lasts this visit.
		}
	};

	onMount(() => {
		hide = readKept(HIDE_KEY) === '1';
		const s = Number(readKept(SERVICE_KEY));
		if (NEW_ON.some((x) => x.id === s)) service = s;
		void data.load();
		void readLibrary();
		if (getting.manager) void api.get<MangaView>('/harbor/manga').then((v) => (mangaOn = !!(v.on && v.engine)), () => {});
		const narrow = matchMedia('(max-width: 767px)');
		const size = () => (phone = narrow.matches);
		size();
		narrow.addEventListener('change', size);
		const key = (e: KeyboardEvent) => {
			const t = e.target;
			if (e.key === '/' && !e.ctrlKey && !e.metaKey && !(t instanceof HTMLInputElement || t instanceof HTMLTextAreaElement || t instanceof HTMLSelectElement)) {
				e.preventDefault();
				e.stopPropagation(); // Elsewhere this key opens Find or ask.
				input?.focus();
			}
		};
		addEventListener('keydown', key, true);
		const tick = setInterval(() => (now = new Date()), 60_000);
		return () => {
			narrow.removeEventListener('change', size);
			removeEventListener('keydown', key, true);
			clearInterval(tick);
		};
	});

	// ---------- What is already here ----------
	/** Library movies: whether their file is there. */
	let whole = $state.raw(new Map<number, boolean>());
	let artists = $state.raw(new Map<string, number>());
	let because = $state.raw<{ id: number; name: string; kind: string }[]>([]);
	const hasFile = new Set(['in_library', 'no_hardlink']);
	async function readLibrary() {
		try {
			const ts = (await libraryBrief()) as TitleView[];
			whole = new Map(ts.filter((t) => t.kind === 'movie').map((t) => [t.id, t.slots.some((s) => hasFile.has(s.state))]));
			artists = new Map(ts.filter((t) => t.kind === 'artist').map((t) => [t.name.toLowerCase(), t.id]));
			// Only what is really here: "Because you have" a movie that never came is odd.
			because = becauseSeeds(ts.filter((t) => t.kind !== 'movie' || whole.get(t.id)), 8);
		} catch {
			// The rows work without it.
		}
	}

	// ---------- Where each title is now ----------
	const byTitle = $derived.by(() => {
		const m = new Map<number, BoardCard>();
		// A request's card says more than one of its downloads, and the liveliest one speaks for the rest.
		for (const c of data.cards) if (c.titleId && (!m.has(c.titleId) || (c.askId != null && m.get(c.titleId)!.askId == null))) m.set(c.titleId, c);
		return m;
	});
	const askByTmdb = $derived(new Map(data.asks.filter((a) => a.state === 'asked' || a.state === 'approved').map((a) => [a.kind === 'artist' ? coverKey('artist', a.artist_id) : coverKey(a.kind, a.tmdb_id), a])));
	const cardByAsk = $derived(new Map(data.cards.filter((c) => c.askId != null).map((c) => [c.askId!, c])));
	function stateOf(c: Cover) {
		const ask = askByTmdb.get(c.key);
		const id = c.titleId ?? getting.ids.get(c.key) ?? ask?.title_id;
		const live = (ask && cardByAsk.get(ask.id)) || (id ? byTitle.get(id) : undefined);
		return standing(c, { live, ask, mine: getting.mine.get(c.key), approver: data.approver, whole: id && c.kind === 'movie' ? whole.get(id) : undefined });
	}
	const answer = (askId: number, yes: boolean) => data.answerSoon(askId, yes);
	const shown = (cs: Cover[]) => cs.filter((c) => (kind === 'all' || tabOfCover(c) === kind) && !(hide && stateOf(c).at === 'here'));

	// ---------- Walls and lines of covers ----------
	const plan = $derived(sectionsOf(show, kind, service, because));
	let rows = $state<Record<string, Cover[] | 'loading' | 'failed'>>({});
	type Trend = { mbid: string; name: string };
	const artistCover = (mbid: string, name: string, art?: string): Cover => {
		const id = artists.get(name.toLowerCase());
		return { key: coverKey('artist', mbid), kind: 'artist', name, mbid, art: art ?? to(`/api/v1/music-trending/art/artist/${mbid}`), titleId: id, was: id ? 'here' : 'new' };
	};
	function loadRow(path: string) {
		rows[path] = 'loading';
		api.get<{ items: unknown[] | null }>(path).then(
			(a) => (rows[path] = path.startsWith('/music') ? ((a.items ?? []) as Trend[]).map((t) => artistCover(t.mbid, t.name)) : ((a.items ?? []) as DItem[]).map(coverOf)),
			() => (rows[path] = 'failed')
		);
	}
	// Each list loads on its own, so a slow one never holds up the rest.
	$effect(() => {
		if (words) return;
		for (const x of plan) for (const p of x.paths) if (untrack(() => rows[p]) === undefined) loadRow(p);
	});
	/** What a section shows so far; "loading" until its first list is in, "failed" when none came. */
	const got = (x: Section): Cover[] | 'loading' | 'failed' => {
		const lists = x.paths.map((p) => rows[p] ?? 'loading');
		const inNow = lists.filter((l): l is Cover[] => typeof l !== 'string');
		// The lists take turns, so all of them have to be in, or covers would jump around.
		if (lists.includes('loading')) return 'loading';
		if (!inNow.length) return 'failed';
		return shown(takeTurns(inNow));
	};
	const again = (x: Section) => x.paths.forEach(loadRow);

	// ---------- Search ----------
	interface Chip { label: string; without: string; fixed?: boolean }
	type Plain = { titles?: TitleView[]; more?: DItem[]; chips?: Chip[]; note?: string };
	let found = $state.raw<Cover[] | null>(null);
	let chips = $state.raw<Chip[]>([]);
	let named = $state.raw<Cover[]>([]);
	let fixed = $state('');
	let note = $state('');
	let mangaFound = $state.raw<Cover[]>([]);
	let booksFound = $state.raw<Cover[]>([]);
	/** The searches that ask outside sites and answer later than the rest. */
	let asking = $state(0);
	let looking = $state(false);
	let names: string[] | null = null;

	function suggested(r: SuggestRow): Cover | null {
		if (r.kind === 'person' || r.kind === 'song' || r.kind === 'album') return null;
		const was = r.title_id || r.state === 'have' || r.state === 'missing' || r.state === 'following' ? 'here' : r.state === 'asked' ? 'asked' : 'new';
		const year = Number(/\b(19|20)\d{2}\b/.exec(r.sub ?? '')?.[0]) || undefined;
		if (r.kind === 'artist') return r.mbid ? { ...artistCover(r.mbid, r.name, r.art), titleId: r.title_id, was } : null;
		return { key: coverKey(r.kind, r.tmdb ?? `t${r.title_id}`), kind: r.kind, name: r.name, year, art: r.art, tmdb: r.tmdb, titleId: r.title_id, anime: (r as SuggestRow & { anime?: boolean }).anime, was };
	}
	const inLibrary = (t: TitleView): Cover => ({
		key: coverKey(t.kind, t.ids?.tmdb ?? t.ids?.musicbrainz ?? `t${t.id}`), kind: t.kind as Cover['kind'], name: t.name, year: t.year, art: t.artwork?.[0], wide: t.backdrop, story: t.overview, genres: t.genres,
		anime: isAnime(t), tmdb: t.ids?.tmdb, titleId: t.id, was: 'here'
	});
	const once = (cs: (Cover | null)[]) => {
		const seen = new Set<string>();
		return cs.filter((c): c is Cover => !!c && !seen.has(c.key) && !!seen.add(c.key));
	};
	async function suggest(q: string, signal: AbortSignal): Promise<Cover[]> {
		const a = await api.get<SuggestAnswer>(`/search/suggest?q=${encodeURIComponent(q)}`, signal);
		return once((a.items ?? []).map(suggested));
	}
	async function look(q: string, signal: AbortSignal) {
		const [byName, plain] = await Promise.all([suggest(q, signal), api.get<Plain>(`/search?q=${encodeURIComponent(q)}`, signal).catch(() => ({}) as Plain)]);
		if (signal.aborted) return;
		const read = plain.chips ?? [];
		if (read.length) {
			const list = once([...(plain.more ?? []).map(coverOf), ...(plain.titles ?? []).map(inLibrary)]);
			chips = read;
			fixed = '';
			note = plain.note ?? '';
			found = list;
			// A mood word can be a name too ("space" and Space Jam): those come after.
			const had = new Set(list.map((c) => c.key));
			named = byName.filter((c) => !had.has(c.key)).slice(0, 12);
			return;
		}
		let list = byName;
		let to = '';
		if (!list.length) {
			names ??= await api.get<{ names: string[] }>('/harbor/names', signal).then((r) => r.names ?? [], () => []);
			const known = [...names, ...Object.values(rows).flatMap((r) => (typeof r === 'string' ? [] : r.map((c) => c.name)))];
			const near = didYouMean(q, known);
			if (near) {
				list = await suggest(near, signal);
				if (list.length) to = near;
			}
		}
		if (signal.aborted) return;
		chips = [];
		named = [];
		note = '';
		fixed = to;
		found = list;
	}
	// 250 ms after the last key, names and plain words together.
	$effect(() => {
		const q = words;
		if ([...q].length < 2) {
			found = null;
			chips = [];
			named = [];
			looking = false;
			return;
		}
		looking = true;
		const ctl = new AbortController();
		const wait = setTimeout(async () => {
			try {
				await look(q, ctl.signal);
			} catch {
				if (!ctl.signal.aborted) {
					found = [];
					note = 'Search did not answer. Try again in a moment.';
				}
			} finally {
				if (!ctl.signal.aborted) looking = false;
			}
		}, 250);
		return () => {
			clearTimeout(wait);
			ctl.abort();
		};
	});
	function askLater(ms: number, run: () => Promise<unknown>) {
		untrack(() => (asking += 1));
		let done = false;
		const end = () => {
			if (!done) asking -= 1;
			done = true;
		};
		const wait = setTimeout(() => void run().finally(end), ms);
		return () => {
			clearTimeout(wait);
			untrack(end);
		};
	}
	// Manga asks every manga site, so it waits a little longer.
	$effect(() => {
		const q = words;
		mangaFound = [];
		if (!mangaOn || q.length < 3 || (kind !== 'all' && kind !== 'manga')) return;
		return askLater(1000, () =>
			api.get<MangaSearch>(`/harbor/manga/search?q=${encodeURIComponent(q)}`).then(
				(r) => {
					if (words !== q) return;
					mangaFound = r.hits.slice(0, 12).map((h) => ({ key: coverKey('manga', h.key), kind: 'manga' as const, name: h.title, art: h.cover ? to(h.cover) : undefined, was: 'new' as const, on: h.on, story: `On ${h.on.length} ${h.on.length === 1 ? 'site' : 'sites'}${h.official ? ', the official one among them' : ''}.` }));
				},
				() => {}
			)
		);
	});
	// Books come from Glowfin's helper on Tower: the ones on the shelf say so.
	$effect(() => {
		const q = words;
		booksFound = [];
		if (!getting.manager || q.length < 3 || (kind !== 'all' && kind !== 'book')) return;
		return askLater(500, () =>
			api.get<{ books: FoundBook[] }>(`/harbor/media/books/search?q=${encodeURIComponent(q)}`).then(
				(r) => void (words === q && (booksFound = (r.books ?? []).slice(0, kind === 'book' ? 20 : 6).map(coverOfBook))),
				(e) => void (words === q && kind === 'book' && (note = message(e)))
			)
		);
	});

	const results = $derived(found ? shown(chips.length ? found : [...found, ...booksFound, ...mangaFound]) : null);
	const others = $derived(chips.length ? shown([...named, ...booksFound, ...mangaFound]) : []);
	// The only match opens itself, when there is room beside the box.
	$effect(() => {
		if (phone || looking || asking || chips.length || results?.length !== 1) return;
		const only = results[0].key;
		untrack(() => (open = `found ${only}`));
	});

	// ---------- The box, the tabs and the address ----------
	function type() {
		open = '';
		if (scrollY > 0) scrollTo({ top: 0 });
	}
	function mood(w: string) {
		term = toggleMood(term, w);
		type();
	}
	function clear() {
		term = '';
		open = '';
		input?.focus();
	}
	// The menu leads from one page of Find to another: each starts fresh, from its address.
	let last = page.url.href;
	$effect(() => {
		const u = page.url;
		untrack(() => {
			if (u.href === last) return;
			last = u.href;
			kind = kindFor(show, parseDKind(u.searchParams.get('kind')));
			term = u.searchParams.get('q') ?? '';
			open = '';
		});
	});
	function setKind(k: DKind) {
		kind = k;
		open = '';
	}
	function setService(id: number) {
		service = id;
		open = '';
		keep(SERVICE_KEY, String(id));
	}
	function setHide() {
		hide = !hide;
		keep(HIDE_KEY, hide ? '1' : '0');
	}
	$effect(() => {
		const q = words;
		const k = kind;
		const wait = setTimeout(() => {
			const u = new URL(location.href);
			if (k === 'all') u.searchParams.delete('kind');
			else u.searchParams.set('kind', k);
			if (q) u.searchParams.set('q', q);
			else u.searchParams.delete('q');
			if (u.href !== location.href) replaceState(u, page.state);
		}, 500);
		return () => clearTimeout(wait);
	});
	const moods = $derived(MOODS.filter((m) => !m.only || m.only.includes(kind)));
	const tabHref = (k: DKind) => {
		const q = new URLSearchParams({ ...(show === 'search' ? {} : { show }), ...(k === 'all' ? {} : { kind: k }) }).toString();
		return to(q ? `/discover?${q}` : '/discover');
	};
	const tabs = $derived(DKINDS.filter((k) => about.kinds.includes(k.id) && (k.id !== 'manga' || mangaOn) && (k.id !== 'book' || getting.manager)));
	const shared = $derived({ phone, now, stateOf, getting, onanswer: answer });
</script>

<svelte:head><title>{about.title} · Angler</title></svelte:head>

<section class="hd" data-testid="harbor-discover">
	<header class="hb-head"><div><h1>{about.title}</h1>{#if about.sub}<p>{about.sub}</p>{/if}</div></header>

	{#if boxed}
		<label class="box" data-testid="discover-search">
			<Icon name="search" size={20} />
			<input bind:this={input} bind:value={term} oninput={type} type="text" enterkeyhint="search" placeholder={box} aria-label={box} autocomplete="off" spellcheck="false" />
			{#if term}<button type="button" class="hb-ib" onclick={clear} aria-label="Clear"><Icon name="x" size={18} /></button>{/if}
		</label>
	{/if}

	{#if show === 'services'}
		<nav class="hb-tabs services" aria-label="Streaming service">
			{#each NEW_ON as s (s.id)}<button type="button" aria-pressed={service === s.id} onclick={() => setService(s.id)}>{s.name}</button>{/each}
		</nav>
	{/if}

	{#if tabs.length}
		<div class="kinds" class:plain={show === 'services'}>
			<nav class={show === 'services' ? 'hb-seg' : 'hb-tabs'} aria-label="Kinds">
				{#each tabs as k (k.id)}
					<a href={tabHref(k.id)} aria-current={kind === k.id ? 'page' : undefined} onclick={(e) => { if (e.ctrlKey || e.metaKey || e.shiftKey) return; e.preventDefault(); setKind(k.id); }}>{k.label}</a>
				{/each}
			</nav>
			<button type="button" class="hide" role="switch" aria-checked={hide} onclick={setHide}><i></i>Hide what I have</button>
		</div>
	{/if}

	{#if show === 'search' && kind !== 'music' && kind !== 'manga' && kind !== 'book'}
		<div class="moods" role="group" aria-label="In the mood for">
			{#each moods as m (m.words)}<button type="button" aria-pressed={moodOn(term, m.words)} onclick={() => mood(m.words)}>{m.name}</button>{/each}
		</div>
	{/if}

	{#if show === 'collections'}
		<HarborWhole {getting} />
	{:else if show === 'people'}
		<HarborPeople />
	{:else if boxed && words.length > 1}
		<div aria-live="polite">
			{#if chips.length}
				<p class="read" data-testid="discover-read">Angler read that as {#each chips as c, i (c.label)}{#if c.fixed}<span class="word">{c.label}</span>{:else}<button type="button" class="word" onclick={() => { term = c.without; type(); }} aria-label="Take off {c.label}">{c.label}<Icon name="x" size={13} /></button>{/if}{i < chips.length - 1 ? ' ' : ''}{/each}</p>
			{:else if fixed}
				<p class="read">Showing <b>{fixed}</b>. Nothing is called “{words}”.</p>
			{/if}
			<h2 class="hb-sect">{results == null || ((looking || asking) && !results.length) ? 'Looking…' : results.length ? `${results.length} found` : 'Nothing found'}</h2>
		</div>
		{#if results?.length}
			<HarborCovers id="found" wrap kinds={kind === 'all'} covers={results} bind:open label="What Angler found" {...shared} />
		{:else if results && !looking && !asking}
			<p class="none">{note || (hide ? 'You may have it already: turn off “Hide what I have” to see it.' : chips.length ? 'Take off one of the words above.' : 'Try fewer letters, or say what you are in the mood for, like “funny movies from the 90s”.')}</p>
		{/if}
		{#if others.length}
			<h2 class="hb-sect">With those words in the name</h2>
			<HarborCovers id="named" wrap kinds={kind === 'all'} covers={others} bind:open label="Names with those words" {...shared} />
		{/if}
	{:else if show === 'ideas'}
		<div class="ideas" data-testid="find-ideas">
			{#each IDEAS as g (g.name)}
				<section class="hb-deck">
					<h2>{g.name}</h2>
					{#each g.tries as t (t)}<button type="button" onclick={() => { term = t; type(); }}>{t.charAt(0).toUpperCase() + t.slice(1)}<Icon name="chevronRight" size={16} /></button>{/each}
				</section>
			{/each}
		</div>
	{:else}
		{#each plan as x (x.id)}
			{@const v = got(x)}
			{#if v === 'loading' || v === 'failed' || v.length || !x.line}
				<section class="sec" data-testid="discover-row-{x.id}">
					{#if x.title}<h2 class="hb-sect">{x.title}</h2>{/if}
					{#if v === 'loading'}
						<div class="ghost" class:wall={!x.line} aria-hidden="true">{#each Array(x.line ? 8 : 16) as _, i (i)}<span></span>{/each}</div>
					{:else if v === 'failed'}
						<p class="none">This list did not load. <button type="button" class="hb-btn" onclick={() => again(x)}>Try again</button></p>
					{:else if !v.length}
						<p class="none">{hide ? 'You have everything in this list. Turn off “Hide what I have” to see it.' : show === 'services' ? `Nothing new on ${NEW_ON.find((s) => s.id === service)?.name} for this tab.` : 'Nothing in this list right now.'}</p>
					{:else if x.dated}
						{#each soonGroups(v, now) as g (g.name)}
							<h2 class="hb-sect">{g.name}</h2>
							<HarborCovers id="{x.id}-{g.name}" wrap kinds={kind === 'all'} covers={g.covers} bind:open label={g.name} over={(c) => soonWords(c.out ?? '', now)} {...shared} />
						{/each}
					{:else}
						<HarborCovers id={x.id} wrap={!x.line} kinds={kind === 'all'} covers={v} bind:open label={x.title ?? about.title} {...shared} />
					{/if}
				</section>
			{/if}
		{:else}
			{#if kind === 'manga'}<p class="none">Type the name of a series above. Angler asks every manga site at once, then gets every chapter it can find.</p>
			{:else if kind === 'book'}<p class="none">Type a book or an author above. Angler gets the ebook, the audiobook, or both.</p>
			{:else}<p class="none">Nothing to go on yet. Once there are movies or shows on Glowfin, titles like them show up here.</p>{/if}
		{/each}
	{/if}
</section>

<style>
	.hd { min-width: 0; padding-bottom: 64px; font-family: var(--font-ui); }
	.box { display: flex; align-items: center; gap: 13px; height: 48px; margin-bottom: 10px; padding: 0 16px; border-radius: var(--r-c); background: var(--surface-1); color: var(--text-muted); cursor: text; }
	.box:focus-within { box-shadow: var(--focus-ring); }
	.box input { flex: 1; min-width: 0; height: 100%; border: 0; background: none; color: var(--text); font: 400 var(--fs-3)/1.2 var(--font-ui); outline: none; }
	.box input::placeholder { color: var(--text-muted); opacity: 1; }
	.box .hb-ib { margin-inline-end: -10px; }
	.moods { display: flex; gap: 7px; margin-bottom: 18px; overflow-x: auto; scrollbar-width: none; }
	.moods::-webkit-scrollbar { display: none; }
	.moods button { flex: none; height: 36px; padding: 0 13px; border: 0; border-radius: var(--r-b); background: var(--surface-1); color: var(--text); font: 400 var(--fs-2)/1 var(--font-ui); white-space: nowrap; cursor: pointer; }
	.moods button:hover { background: var(--surface-2); }
	.moods button[aria-pressed='true'] { background: var(--accent-fill); color: var(--accent-ink); font-weight: 500; }
	.kinds { display: flex; flex-wrap: wrap; align-items: flex-end; justify-content: space-between; gap: 0 24px; margin-bottom: 18px; border-bottom: 1px solid var(--line); }
	.kinds.plain { align-items: center; border: 0; }
	.kinds .hb-tabs { border: 0; }
	.hide { display: inline-flex; align-items: center; gap: 10px; min-height: 42px; padding: 0; border: 0; background: none; color: var(--text-muted); font: 400 var(--fs-2)/1.2 var(--font-ui); cursor: pointer; }
	.hide:hover { color: var(--text); }
	.hide i { width: 36px; height: 21px; padding: 3px; border-radius: var(--r-pill); background: var(--surface-3); box-shadow: inset 0 0 0 1px var(--text-muted); }
	.hide i::after { content: ''; display: block; width: 15px; height: 15px; border-radius: 50%; background: var(--text-muted); transition: transform var(--speed-in); }
	.hide[aria-checked='true'] i { background: var(--accent); box-shadow: none; }
	.hide[aria-checked='true'] i::after { transform: translateX(15px); background: var(--surface-1); }
	.services { margin-bottom: 14px; }
	.services button { flex: none; padding: 8px 0 11px; margin-bottom: -1px; border: 0; border-bottom: 2px solid transparent; background: none; color: var(--text-muted); font: 400 var(--fs-3)/1.2 var(--font-ui); white-space: nowrap; cursor: pointer; }
	.services button:hover { color: var(--text); }
	.services button[aria-pressed='true'] { border-bottom-color: var(--accent); color: var(--text); font-weight: 500; }
	.sec > :global(.hb-sect:first-child) { margin-top: 0; }
	.sec + .sec { margin-top: 28px; }
	.ideas { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 320px), 1fr)); gap: 12px; margin-top: 18px; }
	.ideas h2 { margin: 0 0 6px; color: var(--text); font: 500 var(--fs-4)/1.3 var(--font-ui); letter-spacing: 0; }
	.ideas button { display: flex; align-items: center; justify-content: space-between; gap: 12px; width: 100%; min-height: 46px; padding: 8px 0; border: 0; border-radius: 0; background: none; color: var(--text); font: 400 var(--fs-3)/1.35 var(--font-ui); text-align: start; cursor: pointer; }
	.ideas button + button { border-top: 1px solid var(--line); }
	.ideas button:hover { color: var(--accent-text); }
	.ideas button :global(svg) { flex: none; color: var(--text-muted); }
	.read { margin: 20px 0 0; color: var(--text); font: 400 var(--fs-3)/2.1 var(--font-ui); }
	.read b { font-weight: 500; }
	.read + .hb-sect { margin-top: 14px; }
	.word { display: inline-flex; align-items: center; gap: 6px; min-height: 32px; margin-inline-start: 4px; padding: 0 12px; border: 0; border-radius: var(--r-pill); background: var(--accent-soft); color: var(--text); font: 400 var(--fs-3)/1.2 var(--font-ui); vertical-align: middle; }
	button.word { cursor: pointer; }
	button.word:hover { background: var(--surface-3); }
	.none { max-width: 60ch; margin: 20px 0 0; color: var(--text-muted); font: 400 var(--fs-3)/1.5 var(--font-ui); }
	.sec .none { margin-top: 0; }
	.none .hb-btn { margin-inline-start: 8px; }
	.ghost { display: flex; gap: clamp(12px, 1.25vw, 18px); overflow: hidden; }
	.ghost.wall { display: grid; grid-template-columns: repeat(auto-fill, minmax(clamp(118px, 11vw, 148px), 1fr)); }
	.ghost span { flex: 0 0 clamp(118px, 11.6vw, 160px); aspect-ratio: 2 / 3.55; border-radius: var(--r-cover); background: linear-gradient(var(--surface-1) 84%, transparent 0); }
	.moods button:focus-visible, .services button:focus-visible, .ideas button:focus-visible, .word:focus-visible, .hide:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	@media (max-width: 767px) {
		.box { height: 50px; padding-inline: 15px; }
		.box input { font-size: var(--fs-3); }
		.moods { margin-inline: -16px; padding-inline: 16px; }
		.moods button { height: 42px; }
		.kinds { border: 0; }
		.kinds .hb-tabs { width: 100%; gap: 20px; border-bottom: 1px solid var(--line); }
	}
	@media (prefers-reduced-motion: reduce) { .hide i::after { transition: none; } }
</style>
