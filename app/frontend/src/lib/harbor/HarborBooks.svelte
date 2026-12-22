<!-- Harbor: the Books page (Ben 2026-11-30: between Music and Manga in the side
     menu; redrawn in redesign 4, batch 5). Ebooks and audiobooks on one page,
     one cover per book, with a small sign for reading and one for listening.
     Glowfin's helper on Tower answers (Chaptarr does the work until the
     switch-over). -->
<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { page } from '$app/state';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { askTrouble, BOOK_CHIPS, bookCounts, booksTitle, bookWords, readBookChip } from './books.ts';
	import { bookCover, bookMatches, sizeWords, type BookShelf } from './media.ts';
	import HarborAudioChecks from './HarborAudioChecks.svelte';
	import HarborTide from './HarborTide.svelte';
	import HarborWall, { type WallItem } from './HarborWall.svelte';
	import { pageHead } from './page-head.svelte.ts';

	const PAGE = 120;
	let shelf = $state<BookShelf | null>(null);
	let failed = $state('');
	let q = $state('');
	let checksOpen = $state(false);
	let limit = $state(PAGE);

	const chip = $derived(readBookChip(page.url.searchParams.get('only')));
	const counts = $derived(shelf ? bookCounts(shelf) : null);
	const chips = $derived(BOOK_CHIPS.filter((c) => c.id === 'all' || c.id === chip || (counts && counts[c.id] > 0)));
	const has = (s: string) => !q.trim() || s.toLowerCase().includes(q.trim().toLowerCase());
	const shown = $derived((shelf?.books ?? []).filter((b) => bookMatches(b, chip, q)));
	const asked = $derived((shelf?.asked ?? []).filter((a) => has(`${a.name} ${a.author}`)));
	const wall = $derived<WallItem[]>(
		shown.slice(0, limit).map((b) => ({
			key: b.id, href: to(`/books/${b.id}`), name: b.name, src: bookCover(b.id), ...bookWords(b),
			signs: [...(b.ebook ? [{ icon: 'book' as const, label: 'To read' }] : []), ...(b.audiobook ? [{ icon: 'sound' as const, label: 'To listen to' }] : [])]
		}))
	);
	const kinds = (types: string[]) => types.map((t) => (t === 'audiobook' ? 'audiobook' : 'ebook')).join(' and ');

	// This page draws its own tabs, so the thin bar on top does not repeat them.
	$effect(() => {
		untrack(() => (pageHead.heads += 1));
		return () => untrack(() => (pageHead.heads -= 1));
	});
	$effect(() => {
		void `${chip}${q}`;
		limit = PAGE;
	});

	async function load() {
		failed = '';
		try {
			shelf = await api.get<BookShelf>('/harbor/media/books');
		} catch (e) {
			failed = message(e);
		}
	}
	onMount(() => void load());
	const href = (c: string) => to(c === 'all' ? '/books' : `/books?only=${c}`);
</script>

<section class="books" data-testid="harbor-books">
	<header class="hb-head">
		<div>
			<h1>{shelf ? booksTitle(shelf) : 'Books'}</h1>
			<p>{shelf?.books.length ? `${sizeWords(shelf.bytes)} to read and to listen to` : 'To read and to listen to'}</p>
		</div>
		<div class="tools">
			<label class="hb-find"><Icon name="search" size={17} /><input type="search" bind:value={q} placeholder="Find a book or author" aria-label="Find in Books" /></label>
			<a class="hb-btn y" href={to('/discover?kind=book')} aria-label="Add books"><Icon name="plus" size={17} /><span class="wide">Add books</span></a>
		</div>
	</header>

	<nav class="hb-tabs" aria-label="Show only">
		{#each chips as c (c.id)}
			<a href={href(c.id)} aria-current={chip === c.id ? 'page' : undefined} data-sveltekit-noscroll>{c.name}{#if counts && c.id !== 'all'}<span class="n" class:wait={c.id === 'missing'}>{counts[c.id].toLocaleString('en-US')}</span>{/if}</a>
		{/each}
		<span class="rest">
			<button type="button" onclick={() => (checksOpen = true)} data-testid="harbor-audio-checks-open">Audiobook checks</button>
			<a href={to('/following?show=authors')}>Who you follow</a>
		</span>
	</nav>

	{#if failed}
		<div class="hb-empty"><b>Harbor could not reach the books on Tower</b>{failed}<p><button type="button" class="hb-btn" onclick={() => void load()}>Try again</button></p></div>
	{:else if !shelf}
		<p class="hb-empty" aria-busy="true">Reading the shelf…</p>
	{:else if chip === 'asked'}
		{#if asked.length}
			<div class="hb-deck">
				{#each asked as a (a.id)}
					<div class="hb-row">
						<span class="c"><HarborTide src={a.cover ?? undefined} name={a.name} dim width={50} /></span>
						<div class="g"><b>{a.name}</b><small>{a.author}, {kinds(a.types)}</small><small class:bad={askTrouble(a)}>{a.words}</small></div>
					</div>
				{/each}
			</div>
		{:else}<div class="hb-empty"><b>Nothing asked for right now</b>Press Add books to find one.</div>{/if}
	{:else if !shown.length}
		<div class="hb-empty"><b>{q ? `No book matches “${q}”` : shelf.chaptarr ? 'No books here yet' : 'Chaptarr is not connected on Tower yet'}</b>{q ? 'Press Add books to look outside your shelf.' : shelf.chaptarr ? 'Press Add books to find one.' : 'Books show up here once it is.'}</div>
	{:else}
		<HarborWall items={wall} testid="harbor-books-wall" />
		{#if shown.length > limit}<div class="more"><button type="button" class="hb-btn" onclick={() => (limit += PAGE)}>Show more</button></div>{/if}
	{/if}
</section>

<HarborAudioChecks bind:open={checksOpen} onchange={() => void load()} />

<style>
	.books { min-width: 0; padding-bottom: 64px; font-family: var(--font-ui); color: var(--text); }
	.tools { display: flex; align-items: center; gap: 8px; }
	.tools .hb-btn { min-height: 42px; }
	.hb-tabs { margin-bottom: 24px; }
	.n { margin-inline-start: 7px; color: var(--text-muted); font-size: var(--fs-2); font-weight: 400; }
	.n.wait { color: var(--wait-text); }
	.rest { display: flex; gap: 22px; margin-inline-start: auto; }
	.rest button { flex: none; padding: 8px 0 11px; border: 0; background: none; color: var(--text-muted); font: 400 var(--fs-3)/1.2 var(--font-ui); white-space: nowrap; cursor: pointer; }
	.rest button:hover { color: var(--text); }
	.rest button:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.hb-row .c { cursor: default; }
	.more { display: grid; place-items: center; padding: 28px 0 0; }
	.hb-empty p { margin: 14px 0 0; }
	@media (max-width: 767px) {
		.hb-head { margin-bottom: 14px; }
		.tools { width: 100%; }
		.hb-find { flex: 1; min-width: 0; width: auto; }
		.wide { display: none; }
		.tools .hb-btn { min-width: 46px; min-height: 46px; padding: 0; }
		.hb-tabs { margin-bottom: 18px; }
		.rest { margin-inline-start: 0; }
	}
</style>
