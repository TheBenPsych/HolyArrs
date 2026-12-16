<!-- Harbor: one book, both formats (Ben 2026-11-30). The ebook and the
     audiobook are two rows on one page, each with "Get it for me" and
     "Choose a copy", then the rest of its run of books with the gaps shown. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import Sheet from '#lib/ui/Sheet.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { bookCover, copyLine, type BookCopy, type BookFormat, type BookPage } from './media.ts';

	let { id }: { id: string } = $props();

	let book = $state<BookPage | null>(null);
	let failed = $state('');
	let busy = $state('');
	let copyOpen = $state(false);
	let copyFmt = $state<'ebook' | 'audiobook'>('ebook');
	let copyList = $state<BookCopy[] | null>(null);
	let copyFailed = $state('');

	const FORMATS = [
		{ id: 'ebook' as const, name: 'Ebook', icon: 'library' as const, verb: 'Read' },
		{ id: 'audiobook' as const, name: 'Audiobook', icon: 'sound' as const, verb: 'Listen' }
	];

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

	function formatLine(f: BookFormat | null, fmt: 'ebook' | 'audiobook'): string {
		if (f) return f.words || 'Here';
		const r = book?.request;
		if (r && r.types.includes(fmt)) return r.problem || r.words || 'Asked for';
		return 'Not here yet';
	}
	const askedFor = (fmt: string) => !!book?.request && book.request.types.includes(fmt) && book.request.state !== 'done';

	async function getIt(fmt: 'ebook' | 'audiobook') {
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

	async function openCopies(fmt: 'ebook' | 'audiobook') {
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

<section class="hm-page" data-testid="harbor-book" style:--hm-c="var(--sea-books)">
	<nav><a class="hm-link hm-small" href={to('/books')}><Icon name="chevronLeft" size={14} /> Books</a></nav>
	{#if failed}
		<div class="hm-card"><p class="hm-empty">{failed}</p></div>
	{:else if !book}
		<p class="hm-note">Opening the book…</p>
	{:else}
		<div class="bk-top">
			<div class="bk-cover"><span>{book.name}</span><img src={bookCover(book.id, 480)} alt="" onerror={(e) => ((e.currentTarget as HTMLImageElement).style.display = 'none')} /></div>
			<div class="bk-words">
				<h1>{book.name}</h1>
				<p class="bk-by">{book.author}{book.year ? ` · ${book.year}` : ''}{book.series ? ` · ${book.series}${book.seriesIndex !== null ? `, book ${book.seriesIndex}` : ''}` : ''}</p>
				{#if book.story}<p class="hm-note bk-story">{book.story}</p>{/if}
				{#if book.desc}<p class="bk-desc">{book.desc}</p>{/if}
			</div>
		</div>

		<div class="bk-fmts">
			{#each FORMATS as f (f.id)}
				{@const have = book[f.id]}
				<div class="hm-fmt" data-testid="harbor-book-{f.id}">
					<span class="hm-big"><Icon name={f.icon} size={20} /></span>
					<span class="hm-t">
						<b>{f.name}</b>
						<span>{formatLine(have, f.id)}</span>
						{#if f.id === 'audiobook' && have?.narrator}<span>Read by {have.narrator}</span>{/if}
						{#if f.id === 'audiobook' && have?.missing}<span class="hm-st amber"><i></i>{have.missing} {have.missing === 1 ? 'chapter' : 'chapters'} missing</span>{/if}
					</span>
					<span class="hm-end">
						{#if have}
							<span class="hm-st"><i></i>{f.verb} it in Glowfin</span>
						{:else}
							<button type="button" class="hm-btn sm primary" disabled={!!busy || askedFor(f.id)} onclick={() => void getIt(f.id)}><Icon name="download" size={15} />{askedFor(f.id) ? 'Asked for' : 'Get it for me'}</button>
						{/if}
						<button type="button" class="hm-btn sm" onclick={() => void openCopies(f.id)}><Icon name="list" size={15} />Choose a copy</button>
					</span>
				</div>
			{/each}
		</div>

		{#if book.series_books.length > 1}
			<div class="hm-card">
				<div class="hm-card-h"><span class="hm-hic"><Icon name="library" size={16} /></span><h2>{book.series}</h2><span class="hm-muted hm-small" style="margin-inline-start:auto">{book.series_books.filter((s) => s.gap).length || 'No'} gaps</span></div>
				<div class="hm-rows">
					{#each book.series_books as s, i (i)}
						<div class="hm-row" class:bk-here={s.id === book.id}>
							<span class="bk-n">{s.index ?? '·'}</span>
							<span class="hm-t">
								{#if s.id && s.id !== book.id}<a class="hm-link" href={to(`/books/${s.id}`)}><b>{s.name}</b></a>{:else}<b>{s.name}</b>{/if}
							</span>
							<span class="hm-end">
								{#if s.gap}
									<span class="hm-st amber"><i></i>Not here</span>
								{:else}
									<span class="hm-fm" class:no={!s.ebook}>Read</span>
									<span class="hm-fm" class:no={!s.audiobook}>Listen</span>
								{/if}
							</span>
						</div>
					{/each}
				</div>
			</div>
		{/if}
	{/if}
</section>

<Sheet bind:open={copyOpen} title="Choose a copy" description={book ? `${book.name}, ${copyFmt === 'audiobook' ? 'audiobook' : 'ebook'}. The best copy is first.` : ''} placement="right" size="lg">
	<div class="hm-drawer" data-testid="harbor-book-copies">
		{#if copyFailed}
			<p class="hm-bad">{copyFailed}</p>
		{:else if !copyList}
			<p class="hm-note">Asking every book site… this takes a few seconds.</p>
		{:else if !copyList.length}
			<p class="hm-note">No copies found on any site right now. Harbor keeps looking.</p>
		{:else}
			<div class="hm-list">
				{#each copyList as c (c.guid)}
					<div class="hm-row">
						<span class="hm-t">
							<b title={c.name}>{c.name}</b>
							<span>{copyLine(c)}{c.narrator ? ` · read by ${c.narrator}` : ''}</span>
							{#if c.why.length}<span class:bk-no={!c.ok}>{c.why.join(' · ')}</span>{/if}
						</span>
						<span class="hm-end"><button type="button" class="hm-btn sm" class:primary={c.ok} disabled={!!busy} onclick={() => void take(c)}>Take this one</button></span>
					</div>
				{/each}
			</div>
		{/if}
	</div>
</Sheet>

<style>
	.bk-top { display: flex; gap: 26px; align-items: flex-start; }
	.bk-cover { position: relative; width: 200px; flex: none; aspect-ratio: 2 / 3; border-radius: var(--r-b); overflow: hidden; background: var(--surface-3); display: grid; place-items: center; text-align: center; padding: 12px; color: var(--text-muted); }
	.bk-cover img { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; }
	.bk-words { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 10px; }
	.bk-words h1 { margin: 0; font: 600 var(--fs-6)/1.15 var(--font-ui); }
	.bk-by { margin: 0; color: var(--text-muted); font-size: var(--fs-3); }
	.bk-desc { margin: 0; font-size: var(--fs-3); line-height: 1.55; max-width: 60rem; display: -webkit-box; -webkit-line-clamp: 6; line-clamp: 6; -webkit-box-orient: vertical; overflow: hidden; }
	.bk-fmts { display: grid; gap: 12px; }
	.bk-n { width: 28px; text-align: center; color: var(--text-muted); font-weight: 600; flex: none; }
	.bk-here { background: color-mix(in srgb, var(--sea-books) 8%, transparent); }
	.bk-no { color: var(--wait) !important; }
	@media (max-width: 767px) {
		.bk-top { flex-direction: column; align-items: center; text-align: center; }
		.bk-cover { width: 150px; }
		.bk-words h1 { font-size: var(--fs-5); }
	}
</style>
