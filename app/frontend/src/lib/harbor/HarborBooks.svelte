<!-- Harbor: the Books place (Ben 2026-11-30: between Music and Manga in the
     side menu). Ebooks and audiobooks on one page, one cover per book with a
     Read mark (ebook here) and a Listen mark (audiobook here). Glowfin's
     helper on Tower answers (Chaptarr does the work until the switch-over). -->
<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { bookCover, bookMatches, sizeWords, type BookChip, type BookShelf } from './media.ts';
	import HarborAudioChecks from './HarborAudioChecks.svelte';

	let shelf = $state<BookShelf | null>(null);
	let failed = $state('');
	let chip = $state<BookChip>('all');
	let q = $state('');
	let checksOpen = $state(false);
	let limit = $state(120);

	const CHIPS: { id: BookChip; name: string }[] = [
		{ id: 'all', name: 'All' },
		{ id: 'ebooks', name: 'Ebooks' },
		{ id: 'audiobooks', name: 'Audiobooks' },
		{ id: 'both', name: 'Both' },
		{ id: 'asked', name: 'Asked for' }
	];

	const shown = $derived((shelf?.books ?? []).filter((b) => bookMatches(b, chip, q)));
	const asked = $derived((shelf?.asked ?? []).filter((a) => !q.trim() || `${a.name} ${a.author}`.toLowerCase().includes(q.trim().toLowerCase())));
	const missing = $derived((shelf?.books ?? []).filter((b) => b.flag === 'missing').length);

	async function load() {
		failed = '';
		try {
			shelf = await api.get<BookShelf>('/harbor/media/books');
		} catch (e) {
			failed = message(e);
		}
	}
	onMount(() => void load());
</script>

<section class="hm-page" data-testid="harbor-books" style:--hm-c="var(--sea-books)">
	<header class="hm-top">
		<span class="hm-ico" aria-hidden="true"><Icon name="library" size={22} /></span>
		<div class="hm-grow">
			<h1>Books</h1>
			{#if shelf}<span class="hm-sub">{shelf.counts.all.toLocaleString('en-US')} books · {shelf.counts.ebooks} to read · {shelf.counts.audiobooks} to listen to · {sizeWords(shelf.bytes)}</span>{/if}
		</div>
		<label class="hm-find">
			<Icon name="search" size={17} />
			<input type="search" bind:value={q} placeholder="Find a book or author" aria-label="Find in Books" />
		</label>
		<button type="button" class="hm-btn" onclick={() => (checksOpen = true)} data-testid="harbor-audio-checks-open">
			<Icon name="sound" size={16} />Audiobook checks{#if missing}<b class="hm-count">{missing}</b>{/if}
		</button>
		<a class="hm-btn" href={to('/following')}><Icon name="heart" size={16} />Who you follow</a>
	</header>

	<div class="hm-chips" role="group" aria-label="Show only">
		{#each CHIPS as c (c.id)}
			<button type="button" class="hm-chip" class:on={chip === c.id} aria-pressed={chip === c.id} onclick={() => (chip = c.id)}>
				{c.name}{#if shelf}<b>{shelf.counts[c.id]}</b>{/if}
			</button>
		{/each}
	</div>

	{#if failed}
		<div class="hm-card">
			<p class="hm-empty">Harbor couldn't reach the books on Tower: {failed}</p>
			<div class="hm-foot" style="padding: 0 18px 16px"><button type="button" class="hm-btn sm" onclick={() => void load()}>Try again</button></div>
		</div>
	{:else if !shelf}
		<p class="hm-note">Reading the shelf…</p>
	{:else if chip === 'asked'}
		<div class="hm-card">
			{#if !asked.length}<p class="hm-empty">Nothing asked for right now.</p>{/if}
			<div class="hm-rows">
				{#each asked as a (a.id)}
					<div class="hm-row">
						{#if a.cover}<img class="hm-thumb" src={a.cover} alt="" loading="lazy" />{:else}<span class="hm-thumb"></span>{/if}
						<span class="hm-t"><b>{a.name}</b><span>{a.author} · {a.types.map((t) => (t === 'audiobook' ? 'Audiobook' : 'Ebook')).join(' and ')}</span></span>
						<span class="hm-end"><span class="hm-st" class:amber={a.state !== 'done'} class:red={a.state === 'failed'}><i></i>{a.words}</span></span>
					</div>
				{/each}
			</div>
		</div>
	{:else if !shown.length}
		<div class="hm-card"><p class="hm-empty">{q ? `No book matches "${q}".` : shelf.chaptarr ? 'No books here yet.' : 'Chaptarr isn\'t connected on Tower yet, so there are no books to show.'}</p></div>
	{:else}
		<ul class="hm-wall" data-testid="harbor-books-wall">
			{#each shown.slice(0, limit) as b (b.id)}
				<li class="hm-book">
					<a class="hm-po" href={to(`/books/${b.id}`)} aria-label={b.name}>
						<span class="hm-po-name">{b.name}</span>
						<img src={bookCover(b.id)} alt="" loading="lazy" decoding="async" onerror={(e) => ((e.currentTarget as HTMLImageElement).style.display = 'none')} />
						{#if b.flag === 'missing'}<span class="hm-flag"><i></i>Chapters missing</span>{/if}
					</a>
					<span class="hm-cap">{b.name}</span>
					<span class="hm-by">{b.author}{b.series ? ` · ${b.series}${b.seriesIndex !== null ? ` ${b.seriesIndex}` : ''}` : ''}</span>
					<span class="hm-marks">
						<span class="hm-fm" class:no={!b.ebook} title={b.ebook ? 'The ebook is here' : 'No ebook yet'}><Icon name="library" size={12} />Read</span>
						<span class="hm-fm" class:no={!b.audiobook} title={b.audiobook ? 'The audiobook is here' : 'No audiobook yet'}><Icon name="sound" size={12} />Listen</span>
					</span>
				</li>
			{/each}
		</ul>
		{#if shown.length > limit}<div class="hm-foot" style="justify-content:center"><button type="button" class="hm-btn" onclick={() => (limit += 120)}>Show more</button></div>{/if}
	{/if}
</section>

<HarborAudioChecks bind:open={checksOpen} onchange={() => void load()} />

<style>
	.hm-count { margin-inline-start: 2px; min-width: 20px; height: 20px; padding: 0 6px; border-radius: var(--r-b); display: inline-grid; place-items: center; background: var(--wait); color: #1a1205; font-size: var(--fs-1); }
</style>
