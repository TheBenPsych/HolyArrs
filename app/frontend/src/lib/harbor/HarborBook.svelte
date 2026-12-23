<!-- Harbor: one book (Ben 2026-11-30; redrawn in redesign 4, batch 5). The same
     top as every title. Under it the ebook and the audiobook, each with "Choose
     a copy", what the book is about, and the rest of its series with the gaps. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import Sheet from '#lib/ui/Sheet.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { bookLine, bookSay, commas, formatLine, runLine, runWords, toAsk, type Format } from './books.ts';
	import { bookCover, copyLine, type BookCopy, type BookPage } from './media.ts';
	import HarborTide from './HarborTide.svelte';
	import HarborTop from './HarborTop.svelte';

	let { id }: { id: string } = $props();

	let book = $state<BookPage | null>(null);
	let failed = $state('');
	let busy = $state('');
	let copyOpen = $state(false);
	let copyFmt = $state<Format>('ebook');
	let copyList = $state<BookCopy[] | null>(null);
	let copyFailed = $state('');
	let all = $state(false);

	const FORMATS = [
		{ id: 'ebook' as const, name: 'Ebook', icon: 'book' as const },
		{ id: 'audiobook' as const, name: 'Audiobook', icon: 'sound' as const }
	];
	const say = $derived(book ? bookSay(book) : null);
	const ask = $derived(book ? toAsk(book) : []);

	async function load() {
		failed = '';
		try {
			book = await api.get<BookPage>(`/harbor/media/book/${encodeURIComponent(id)}`);
		} catch (e) {
			failed = message(e);
		}
	}
	onMount(() => {
		void load().then(() => {
			const want = page.url.searchParams.get('copy');
			if (want === 'ebook' || want === 'audiobook') void openCopies(want);
		});
	});

	async function getIt(fmt: Format) {
		if (!book) return;
		busy = fmt;
		try {
			const r = await api.post<{ words: string }>('/harbor/media/book/get', { id: book.id, format: fmt, name: book.name, author: book.author });
			toasts.push(r.words || 'Asked for.', 'ok');
			await load();
		} catch (e) {
			toasts.push(message(e), 'fail');
		} finally {
			busy = '';
		}
	}

	async function openCopies(fmt: Format) {
		if (!book) return;
		copyFmt = fmt;
		copyList = null;
		copyFailed = '';
		copyOpen = true;
		try {
			const r = await api.get<{ copies: BookCopy[] }>(`/harbor/media/copies?id=${encodeURIComponent(book.id)}&format=${fmt}&name=${encodeURIComponent(book.name)}&author=${encodeURIComponent(book.author)}`);
			copyList = r.copies;
		} catch (e) {
			copyFailed = message(e);
		}
	}
	async function take(c: BookCopy) {
		busy = c.guid;
		try {
			const r = await api.post<{ words: string }>('/harbor/media/copy', { guid: c.guid, indexerId: c.indexerId, bookId: c.bookId, name: c.name });
			toasts.push(r.words, 'ok');
			copyOpen = false;
		} catch (e) {
			toasts.push(message(e), 'fail');
		} finally {
			busy = '';
		}
	}
</script>

{#snippet by()}<p class="by">{book?.author}</p>{/snippet}
{#snippet does()}
	{#each ask as f, i (f)}<button type="button" class="hb-btn" class:y={i === 0} disabled={!!busy} onclick={() => void getIt(f)}><Icon name={f === 'ebook' ? 'book' : 'sound'} size={17} />Get the {f}</button>{/each}
	{#if book?.audiobook?.missing}<button type="button" class="hb-btn" class:y={!ask.length} onclick={() => void openCopies('audiobook')}><Icon name="search" size={17} />Find a full audiobook</button>{/if}
{/snippet}

<div class="one" data-testid="harbor-book">
	{#if failed}
		<div class="hb-empty"><b>Angler could not open this book</b>{failed}<p><a class="hb-btn" href={to('/books')}>All books</a></p></div>
	{:else if !book || !say}
		<p class="hb-empty" aria-busy="true">Opening the book…</p>
	{:else}
		<HarborTop name={book.name} row="books" crumbs={[{ href: to('/books'), label: 'Books' }]} cover={bookCover(book.id, 480)} tide={{ p: null, dim: !book.ebook && !book.audiobook, still: true }} line={bookLine(book)} under={by} sentence={say.sentence} tone={say.tone} actions={does} testid="harbor-book-top" />

		<section class="hb-deck forms" aria-label="To read and to listen to">
			{#each FORMATS as f (f.id)}
				{@const w = formatLine(book, f.id)}
				<div class="hb-row" data-testid="harbor-book-{f.id}">
					<span class="hb-sq" class:gone={!book[f.id]}><Icon name={f.icon} size={21} /></span>
					<div class="g"><b>{f.name}</b><small class={w.tone}>{w.text}</small></div>
					<button type="button" class="hb-btn q" onclick={() => void openCopies(f.id)}>Choose a copy</button>
				</div>
			{/each}
		</section>

		{#if book.desc}
			<h2 class="hb-sect">What it is about</h2>
			<p class="desc" class:all>{book.desc}</p>
			{#if book.desc.length > 420}<button type="button" class="readmore" onclick={() => (all = !all)}>{all ? 'Show less' : 'Read more'}</button>{/if}
		{/if}

		{#if book.series_books.length > 1}
			<h2 class="hb-sect">{book.series}<small>{runLine(book.series_books)}</small></h2>
			<div class="hb-deck">
				{#each book.series_books as s, i (i)}
					{@const w = runWords(s)}
					{@const here = s.id === book.id}
					<div class="hb-row">
						<span class="c"><HarborTide src={s.id ? bookCover(s.id, 100) : undefined} name={s.name} dim={!!w.tone} width={50} /></span>
						<div class="g">
							{#if s.id && !here}<a href={to(`/books/${s.id}`)}><b>{s.name}</b></a>{:else}<b>{s.name}</b>{/if}
							<small class={w.tone}>{s.index != null ? `Book ${s.index}. ` : ''}{here ? 'This book' : w.text}</small>
						</div>
						{#if w.tone}<a class="hb-btn" href={to(`/discover?kind=book&q=${encodeURIComponent(`${s.name} ${book.author}`)}`)}>Find it</a>{/if}
					</div>
				{/each}
			</div>
		{/if}
	{/if}
</div>

<Sheet bind:open={copyOpen} title="Choose a copy" description={book ? `${book.name}, ${copyFmt}. The best copy is first.` : ''} placement="right" size="lg">
	<div class="hm-drawer" data-testid="harbor-book-copies">
		{#if copyFailed}
			<p class="hm-bad">{copyFailed}</p>
		{:else if !copyList}
			<p class="hm-note">Asking every book site. This takes a few seconds.</p>
		{:else if !copyList.length}
			<p class="hm-note">No copies found on any site right now. Angler keeps looking.</p>
		{:else}
			<div class="hm-list">
				{#each copyList as c, i (c.guid)}
					<div class="hm-row copy">
						<span class="hm-t">
							<b>{c.name}</b>
							<span>{commas(copyLine(c))}{c.narrator ? `, read by ${c.narrator}` : ''}</span>
							{#if c.why.length}<span class:wait={!c.ok}>{c.why.join(', ')}</span>{/if}
						</span>
						<span class="hm-end"><button type="button" class="hb-btn" class:y={i === 0 && c.ok} disabled={!!busy} onclick={() => void take(c)}>Take this one</button></span>
					</div>
				{/each}
			</div>
		{/if}
	</div>
</Sheet>

<style>
	.one { min-width: 0; padding-bottom: 64px; font-family: var(--font-ui); color: var(--text); }
	.by { margin: 4px 0 0; color: var(--text); font: 400 var(--fs-3)/1.4 var(--font-ui); }
	.forms { margin-top: 34px; }
	.forms .hb-sq { background: var(--accent-soft); color: var(--accent-text); }
	.forms .hb-sq.gone { background: var(--surface-2); color: var(--text-muted); }
	.hb-row .c { cursor: default; }
	small.wait, .copy .wait { color: var(--wait-text); }
	small.here { color: var(--accent-text); }
	.desc { max-width: 72ch; margin: 0; font: 400 var(--fs-3)/1.6 var(--font-ui); white-space: pre-line; }
	.desc:not(.all) { display: -webkit-box; -webkit-line-clamp: 5; line-clamp: 5; -webkit-box-orient: vertical; overflow: hidden; }
	.readmore { min-height: 40px; padding: 0; border: 0; background: none; color: var(--accent-text); font: 500 var(--fs-2)/1.2 var(--font-ui); cursor: pointer; }
	.readmore:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.copy b { white-space: normal; overflow-wrap: anywhere; }
	.hb-empty p { margin: 14px 0 0; }
	@media (max-width: 767px) { .forms { margin-top: 24px; } .copy { flex-wrap: wrap; } .copy .hm-end, .copy .hm-end .hb-btn { width: 100%; } }
</style>
