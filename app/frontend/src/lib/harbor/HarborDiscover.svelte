<!-- Harbor's Discover (redesign 4, batch 2, Ben 2026-12-21: "go with what you
     think is best"). One page for finding anything: it replaces the old
     Discover, Explore, New & Popular and Search. One big box takes a title or
     what you are in the mood for; the words Harbor understood come back as
     chips you can take off. Under it: popular now, what is out soon by day, one
     "New on" row for the service you pick, and titles like the ones you have.
     A title opens in place under its row (HarborTitleOpen). -->
<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { page } from '$app/state';
	import { replaceState } from '$app/navigation';
	import Icon from '#lib/ui/Icon.svelte';
	import HarborCovers from './HarborCovers.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import type { TitleView } from '#lib/core/types.ts';
	import { libraryBrief } from '#lib/mediafiles/index.ts';
	import type { SuggestAnswer, SuggestRow } from '#lib/discover/index.ts';
	import { createBoardData } from './board-data.svelte.ts';
	import type { BoardCard } from './board.ts';
	import { becauseSeeds, DKINDS, kindLook, NEW_ON, parseDKind, type DItem, type DKind } from './discover.ts';
	import { didYouMean } from './explore.ts';
	import { coverKey, coverOf, coverOfBook, isAnime, moodOn, MOODS, soonWords, standing, tabOfCover, toggleMood, type Cover, type FoundBook } from './finding.ts';
	import { createGetting } from './getting.svelte.ts';
	import type { MangaSearch, MangaView } from './manga.ts';

	const HIDE_KEY = 'harbor.discover.hideHave';
	const SERVICE_KEY = 'harbor.discover.service';

	const data = createBoardData();
	const getting = createGetting(() => void data.load());

	let kind = $state<DKind>(parseDKind(page.url.searchParams.get('kind')));
	let term = $state(page.url.searchParams.get('q') ?? '');
	let input = $state<HTMLInputElement>();
	let hide = $state(false);
	let service = $state(NEW_ON[0].id);
	let open = $state('');
	let phone = $state(false);
	let mangaOn = $state(false);
	let now = $state(new Date());

	const words = $derived(term.trim());
	const box = $derived(phone ? 'A title, or a mood' : 'A title, or what you are in the mood for');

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
			because = becauseSeeds(ts.filter((t) => t.kind !== 'movie' || whole.get(t.id)));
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

	// ---------- Rows ----------
	interface Row { id: string; title: string; path: string; dated?: boolean; services?: boolean; quiet?: boolean }
	const plan = $derived.by<Row[]>(() => {
		if (kind === 'manga' || kind === 'book') return [];
		if (kind === 'music') return [{ id: 'music', title: 'Most played this week', path: '/music-trending?kind=artist&region=global' }];
		const anime: Row = { id: 'anime', title: 'Anime this season', path: '/discover?row=harbor_anime_season&kind=show' };
		if (kind === 'anime') return [anime];
		const k = kind === 'all' ? '' : `&kind=${kind}`;
		const like = because.filter((t) => kind === 'all' || t.kind === kind).map((t) => ({ id: `like-${t.id}`, title: `Because you have ${t.name}`, path: `/discover?row=similar&id=${t.id}`, quiet: true }));
		return [
			{ id: 'popular', title: 'Popular right now', path: `/discover?row=trending${k}` },
			{ id: 'soon', title: 'Out soon', path: `/harbor/soon${kind === 'all' ? '' : `?kind=${kind}`}`, dated: true },
			{ id: 'on', title: 'New on', path: `/discover?row=harbor_new_on&services=${service}&region=US${k}`, services: true },
			...like.slice(0, 1),
			...(kind === 'all' ? [anime] : []),
			...like.slice(1)
		];
	});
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
	// Each row loads on its own, so a slow one never holds up the rest.
	$effect(() => {
		if (words) return;
		for (const r of plan) if (untrack(() => rows[r.path]) === undefined) loadRow(r.path);
	});
	const rowOf = (r: Row): Cover[] | 'loading' | 'failed' => {
		const v = rows[r.path] ?? 'loading';
		return typeof v === 'string' ? v : shown(v);
	};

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
	const tabHref = (k: DKind) => to(k === 'all' ? '/discover' : `/discover?kind=${k}`);
	const shared = $derived({ phone, now, stateOf, getting, onanswer: answer });
</script>

<svelte:head><title>Discover · Harbor</title></svelte:head>

<section class="hd" data-testid="harbor-discover">
	<header class="hb-head"><h1>Discover</h1></header>

	<label class="box" data-testid="discover-search">
		<Icon name="search" size={21} />
		<input bind:this={input} bind:value={term} oninput={type} type="text" enterkeyhint="search" placeholder={box} aria-label={box} autocomplete="off" spellcheck="false" />
		{#if term}<button type="button" class="hb-ib" onclick={clear} aria-label="Clear"><Icon name="x" size={18} /></button>{/if}
	</label>

	{#if kind !== 'music' && kind !== 'manga' && kind !== 'book'}
		<div class="moods" role="group" aria-label="In the mood for">
			{#each moods as m (m.words)}<button type="button" aria-pressed={moodOn(term, m.words)} onclick={() => mood(m.words)}>{m.name}</button>{/each}
		</div>
	{/if}

	<div class="kinds">
		<nav class="hb-tabs" aria-label="Kinds">
			{#each DKINDS.filter((k) => (k.id !== 'manga' || mangaOn) && (k.id !== 'book' || getting.manager)) as k (k.id)}
				<a href={tabHref(k.id)} aria-current={kind === k.id ? 'page' : undefined} onclick={(e) => { if (e.ctrlKey || e.metaKey || e.shiftKey) return; e.preventDefault(); setKind(k.id); }}>{k.label}</a>
			{/each}
		</nav>
		<button type="button" class="hide" role="switch" aria-checked={hide} onclick={setHide}><i></i>Hide what I have</button>
	</div>

	{#if words.length > 1}
		<div aria-live="polite">
			{#if chips.length}
				<p class="read" data-testid="discover-read">Harbor read that as {#each chips as c, i (c.label)}{#if c.fixed}<span class="word">{c.label}</span>{:else}<button type="button" class="word" onclick={() => { term = c.without; type(); }} aria-label="Take off {c.label}">{c.label}<Icon name="x" size={13} /></button>{/if}{i < chips.length - 1 ? ' ' : ''}{/each}</p>
			{:else if fixed}
				<p class="read">Showing <b>{fixed}</b>. Nothing is called “{words}”.</p>
			{/if}
			<h2 class="hb-sect">{results == null || ((looking || asking) && !results.length) ? 'Looking…' : results.length ? `${results.length} found` : 'Nothing found'}</h2>
		</div>
		{#if results?.length}
			<HarborCovers id="found" wrap kinds={kind === 'all'} covers={results} bind:open label="What Harbor found" {...shared} />
		{:else if results && !looking && !asking}
			<p class="none">{note || (hide ? 'You may have it already: turn off “Hide what I have” to see it.' : chips.length ? 'Take off one of the words above.' : 'Try fewer letters, or say what you are in the mood for, like “funny movies from the 90s”.')}</p>
		{/if}
		{#if others.length}
			<h2 class="hb-sect">With those words in the name</h2>
			<HarborCovers id="named" wrap kinds={kind === 'all'} covers={others} bind:open label="Names with those words" {...shared} />
		{/if}
	{:else}
		{#each plan as r (r.id)}
			{@const v = rowOf(r)}
			{#if v === 'loading' || v === 'failed' || v.length || r.services}
				<section class="line" data-testid="discover-row-{r.id}">
					<div class="rowh">
						<h2 class="hb-sect">{r.title}</h2>
						{#if r.services}
							<div class="svc" role="group" aria-label="Streaming service">
								{#each NEW_ON as s (s.id)}<button type="button" aria-pressed={service === s.id} onclick={() => setService(s.id)}>{s.name}</button>{/each}
							</div>
						{/if}
					</div>
					{#if v === 'loading'}
						<div class="ghost" aria-hidden="true">{#each [1, 2, 3, 4, 5, 6, 7, 8] as i (i)}<span></span>{/each}</div>
					{:else if v === 'failed'}
						<p class="none">This row did not load. <button type="button" class="hb-btn" onclick={() => loadRow(r.path)}>Try again</button></p>
					{:else if v.length}
						<HarborCovers id={r.id} kinds={kind === 'all' && r.id !== 'anime'} covers={v} bind:open label={r.title} over={r.dated ? (c) => soonWords(c.out ?? '', now) : undefined} {...shared} />
					{:else}
						<p class="none">{hide ? 'You have everything new there.' : `Nothing new on ${NEW_ON.find((s) => s.id === service)?.name} for this tab.`}</p>
					{/if}
				</section>
			{/if}
		{/each}
		{#if kind === 'manga'}<p class="none">Type the name of a series above. Harbor asks every manga site at once, then gets every chapter it can find.</p>{/if}
		{#if kind === 'book'}<p class="none">Type a book or an author above. Harbor gets the ebook, the audiobook, or both.</p>{/if}
		{#if kind === 'music'}<p class="none">Looking for something else? Type an artist above.</p>{/if}
	{/if}
</section>

<style>
	.hd { min-width: 0; padding-bottom: 64px; font-family: var(--font-ui); }
	.box { display: flex; align-items: center; gap: 13px; height: 58px; padding: 0 18px; border-radius: var(--r-c); background: var(--surface-1); color: var(--text-muted); cursor: text; }
	.box:focus-within { box-shadow: var(--focus-ring); }
	.box input { flex: 1; min-width: 0; height: 100%; border: 0; background: none; color: var(--text); font: 400 var(--fs-4)/1.2 var(--font-ui); outline: none; }
	.box input::placeholder { color: var(--text-muted); opacity: 1; }
	.box .hb-ib { margin-inline-end: -10px; }
	.moods, .svc { display: flex; gap: 7px; overflow-x: auto; scrollbar-width: none; }
	.moods::-webkit-scrollbar, .svc::-webkit-scrollbar { display: none; }
	.moods { margin-top: 14px; }
	.moods button { flex: none; height: 38px; padding: 0 15px; border: 0; border-radius: var(--r-pill); background: var(--surface-1); color: var(--text-muted); font: 400 var(--fs-2)/1 var(--font-ui); white-space: nowrap; cursor: pointer; }
	.moods button:hover { color: var(--text); }
	.moods button[aria-pressed='true'] { background: var(--accent-soft); color: var(--text); }
	.kinds { display: flex; flex-wrap: wrap; align-items: flex-end; justify-content: space-between; gap: 0 24px; margin-top: 12px; border-bottom: 1px solid var(--line); }
	.kinds .hb-tabs { border: 0; }
	.hide { display: inline-flex; align-items: center; gap: 10px; min-height: 42px; padding: 0; border: 0; background: none; color: var(--text-muted); font: 400 var(--fs-2)/1.2 var(--font-ui); cursor: pointer; }
	.hide:hover { color: var(--text); }
	.hide i { width: 36px; height: 21px; padding: 3px; border-radius: var(--r-pill); background: var(--surface-3); box-shadow: inset 0 0 0 1px var(--text-muted); }
	.hide i::after { content: ''; display: block; width: 15px; height: 15px; border-radius: 50%; background: var(--text-muted); transition: transform var(--speed-in); }
	.hide[aria-checked='true'] i { background: var(--accent); box-shadow: none; }
	.hide[aria-checked='true'] i::after { transform: translateX(15px); background: var(--surface-1); }
	.rowh { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 12px; margin: 26px 0 12px; }
	.rowh .hb-sect { margin: 0; }
	.svc { gap: 2px; }
	.svc button { flex: none; height: 36px; padding: 0 12px; border: 0; border-radius: var(--r-b); background: none; color: var(--text-muted); font: 400 var(--fs-3)/1 var(--font-ui); white-space: nowrap; cursor: pointer; }
	.svc button:hover { color: var(--text); }
	.svc button[aria-pressed='true'] { background: var(--surface-2); color: var(--text); }
	.read { margin: 20px 0 0; color: var(--text); font: 400 var(--fs-3)/2.1 var(--font-ui); }
	.read b { font-weight: 500; }
	.read + .hb-sect { margin-top: 14px; }
	.word { display: inline-flex; align-items: center; gap: 6px; min-height: 32px; margin-inline-start: 4px; padding: 0 12px; border: 0; border-radius: var(--r-pill); background: var(--accent-soft); color: var(--text); font: 400 var(--fs-3)/1.2 var(--font-ui); vertical-align: middle; }
	button.word { cursor: pointer; }
	button.word:hover { background: var(--surface-3); }
	.none { max-width: 60ch; margin: 20px 0 0; color: var(--text-muted); font: 400 var(--fs-3)/1.5 var(--font-ui); }
	.line .none { margin-top: 0; }
	.none .hb-btn { margin-inline-start: 8px; }
	.ghost { display: flex; gap: clamp(12px, 1.25vw, 18px); overflow: hidden; }
	.ghost span { flex: 0 0 clamp(118px, 11.6vw, 160px); aspect-ratio: 2 / 3.55; border-radius: var(--r-cover); background: linear-gradient(var(--surface-1) 84%, transparent 0); }
	.moods button:focus-visible, .svc button:focus-visible, .word:focus-visible, .hide:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	@media (max-width: 767px) {
		.box { height: 54px; padding-inline: 15px; }
		.box input { font-size: var(--fs-3); }
		.moods, .svc { margin-inline: -16px; padding-inline: 16px; }
		.svc { flex-basis: calc(100% + 32px); }
		.svc button { height: 42px; }
		.moods button { height: 42px; }
		.kinds { border: 0; }
		.kinds .hb-tabs { width: 100%; gap: 20px; border-bottom: 1px solid var(--line); }
		.rowh { margin-top: 22px; }
	}
	@media (prefers-reduced-motion: reduce) { .hide i::after { transition: none; } }
</style>
