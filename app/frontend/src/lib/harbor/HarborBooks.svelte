<!-- Harbor: the Books page in the Library. Ebooks and audiobooks on one page,
     one cover per book, with a small sign for reading and one for listening.
     Glowfin's helper on Tower answers (Chaptarr does the work until the
     switch-over). -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { askTrouble, BOOK_CHIPS, bookCounts, booksState, booksTitle, bookWords, readBookChip } from './books.ts';
	import { bookCover, bookMatches, type BookShelf } from './media.ts';
	import HarborAudioChecks from './HarborAudioChecks.svelte';
	import HarborTide from './HarborTide.svelte';
	import HarborWall, { type WallItem } from './HarborWall.svelte';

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
			<p>{shelf ? booksState(shelf) : 'To read and to listen to'}</p>
		</div>
		<a class="hb-btn y" href={to('/discover?kind=book')}><Icon name="plus" size={17} />Add a book</a>
	</header>

	<nav class="hb-chips" aria-label="Show only">
		{#each chips as c (c.id)}
			<a href={href(c.id)} aria-current={chip === c.id ? 'page' : undefined} data-sveltekit-noscroll>{c.name}{#if counts}<em class:bad={c.id === 'missing'}>{counts[c.id].toLocaleString('en-US')}</em>{/if}</a>
		{/each}
		<a href={to('/following?show=authors')}>Who you follow</a>
	</nav>

	<div class="tools">
		<label class="hb-find"><Icon name="search" size={17} /><input type="search" bind:value={q} placeholder="Find a book or author" aria-label="Find in Books" /></label>
		<button type="button" class="hb-btn" onclick={() => (checksOpen = true)} data-testid="harbor-audio-checks-open">Audiobook checks</button>
	</div>

	{#if failed}
		<div class="hb-empty"><b>Angler could not reach the books on Tower</b>{failed}<p><button type="button" class="hb-btn" onclick={() => void load()}>Try again</button></p></div>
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
		{:else}<div class="hb-empty"><b>Nothing asked for right now</b>Press Add a book to find one.</div>{/if}
	{:else if !shown.length}
		<div class="hb-empty"><b>{q ? `No book matches “${q}”` : shelf.chaptarr ? 'No books here yet' : 'Chaptarr is not connected on Tower yet'}</b>{q ? 'Press Add a book to look outside your shelf.' : shelf.chaptarr ? 'Press Add a book to find one.' : 'Books show up here once it is.'}</div>
	{:else}
		<HarborWall items={wall} testid="harbor-books-wall" />
		{#if shown.length > limit}<div class="more"><button type="button" class="hb-btn" onclick={() => (limit += PAGE)}>Show more</button></div>{/if}
	{/if}
</section>

<HarborAudioChecks bind:open={checksOpen} onchange={() => void load()} />

<style>
	.books { min-width: 0; padding-bottom: 64px; font-family: var(--font-ui); color: var(--text); }
	.tools { display: flex; align-items: center; gap: 10px; margin: 14px 0 20px; }
	.tools .hb-btn { min-height: 42px; }
	.hb-row .c { cursor: default; }
	.more { display: grid; place-items: center; padding: 28px 0 0; }
	.hb-empty p { margin: 14px 0 0; }
	@media (max-width: 767px) {
		.hb-head > .hb-btn { width: 100%; }
		.tools { margin-block: 12px 16px; }
		.tools .hb-find { flex: 1; min-width: 0; }
	}
</style>
