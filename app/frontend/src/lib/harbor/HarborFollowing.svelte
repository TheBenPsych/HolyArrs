<!-- Harbor: who you follow (Ben 2026-11-30; redrawn in redesign 4, batch 5).
     Followed artists, authors and manga get new albums, books and chapters by
     themselves; they show on Home with Undo. Turning one off stops anything
     new coming in, and what is here stays. -->
<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { page } from '$app/state';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import type { FollowArtist, FollowAuthor, FollowingView } from './media.ts';
	import HarborFollowNews from './HarborFollowNews.svelte';
	import { pageHead } from './page-head.svelte.ts';

	type Tab = 'artists' | 'authors' | 'manga';
	const TABS: { id: Tab; name: string; row: 'music' | 'books' | 'manga' }[] = [
		{ id: 'artists', name: 'Artists', row: 'music' },
		{ id: 'authors', name: 'Authors', row: 'books' },
		{ id: 'manga', name: 'Manga', row: 'manga' }
	];

	let view = $state<FollowingView | null>(null);
	let failed = $state('');
	let q = $state('');
	let limit = $state(200);
	const tab = $derived(TABS.find((t) => t.id === page.url.searchParams.get('show')) ?? TABS[0]);

	// It belongs to Music, Books and Manga alike: the side menu lights the one whose tab is open.
	$effect(() => {
		const r = tab.row;
		untrack(() => ((pageHead.own = r), (pageHead.heads += 1)));
		return () => untrack(() => ((pageHead.own = null), (pageHead.heads -= 1)));
	});

	async function load() {
		failed = '';
		try {
			view = await api.get<FollowingView>('/harbor/following');
		} catch (e) {
			failed = message(e);
		}
	}
	onMount(() => void load());

	interface Line { key: string; name: string; under: string; on: boolean; href?: string; press: () => void }
	const things = (x: number, one: string) => `${x.toLocaleString('en-US')} ${x === 1 ? one : `${one}s`}`;
	const lines = $derived.by<Line[]>(() => {
		if (!view) return [];
		const all: Line[] =
			tab.id === 'artists' ? (view.artists ?? []).map((a) => ({ key: `a${a.id}`, name: a.name, under: things(a.albums, 'album'), on: a.following, href: to(`/library/${a.id}`), press: () => void artist(a) }))
			: tab.id === 'authors' ? (view.authors ?? []).map((a) => ({ key: a.name, name: a.name, under: things(a.books, 'book'), on: a.following, press: () => void author(a) }))
			: (view.manga ?? []).map((m) => ({ key: m, name: m, under: 'New chapters four times a day', on: true, href: to(`/library/manga/series?title=${encodeURIComponent(m)}`), press: () => void unfollowManga(m) }));
		const w = q.trim().toLowerCase();
		return all.filter((l) => !w || l.name.toLowerCase().includes(w)).sort((a, b) => Number(b.on) - Number(a.on) || a.name.localeCompare(b.name));
	});
	const counts = $derived({ artists: (view?.artists ?? []).filter((a) => a.following).length, authors: (view?.authors ?? []).filter((a) => a.following).length, manga: view?.manga?.length ?? 0 });
	const total = $derived(counts.artists + counts.authors + counts.manga);
	const none = $derived(tab.id === 'artists' ? 'No artists in Music yet' : tab.id === 'authors' ? view?.authors_error || 'No authors in Books yet' : 'You do not follow any manga yet');

	async function artist(a: FollowArtist) {
		try {
			const r = await api.post<{ artists: FollowArtist[] }>('/harbor/following/artist', { id: a.id, on: !a.following });
			if (view) view.artists = r.artists;
			toasts.push(a.following ? `Stopped following ${a.name}.` : `Following ${a.name}: new albums come in by themselves.`, 'ok');
		} catch (e) {
			toasts.push(message(e), 'fail');
		}
	}
	async function author(a: FollowAuthor) {
		try {
			const r = await api.post<{ words: string; authors: FollowAuthor[] }>('/harbor/media/authors/follow', { name: a.name, on: !a.following });
			if (view) view.authors = r.authors;
			toasts.push(r.words, 'ok');
		} catch (e) {
			toasts.push(message(e), 'fail');
		}
	}
	async function unfollowManga(title: string) {
		try {
			const r = await api.post<{ manga: string[] }>('/harbor/following/manga', { title });
			if (view) view.manga = r.manga;
			toasts.push(`Stopped following ${title}.`, 'ok');
		} catch (e) {
			toasts.push(message(e), 'fail');
		}
	}
</script>

<section class="fo" data-testid="harbor-following">
	<header class="hb-head">
		<div>
			<h1>{view && total ? `You follow ${total.toLocaleString('en-US')}` : 'Who you follow'}</h1>
			<p>New albums, books and chapters come in by themselves. Each shows on Home with Undo.</p>
		</div>
		<label class="hb-find"><Icon name="search" size={17} /><input type="search" bind:value={q} placeholder="Find a name" aria-label="Find a name" /></label>
	</header>

	<HarborFollowNews here />

	<nav class="hb-tabs" aria-label="Kind">
		{#each TABS as t (t.id)}<a href={to(t.id === 'artists' ? '/following' : `/following?show=${t.id}`)} aria-current={tab.id === t.id ? 'page' : undefined} data-sveltekit-noscroll>{t.name}{#if view}<span class="n">{counts[t.id].toLocaleString('en-US')}</span>{/if}</a>{/each}
	</nav>

	{#if failed}
		<div class="hb-empty"><b>Harbor could not read who you follow</b>{failed}</div>
	{:else if !view}
		<p class="hb-empty" aria-busy="true">Loading…</p>
	{:else if !lines.length}
		<div class="hb-empty"><b>{q ? `Nobody matches “${q}”` : none}</b>{q || tab.id !== 'manga' ? '' : 'Get a series on Discover and Harbor follows it from then on.'}</div>
	{:else}
		<div class="hb-deck">
			{#each lines.slice(0, limit) as l (l.key)}
				<div class="hb-row">
					<div class="g">{#if l.href}<a href={l.href}><b>{l.name}</b></a>{:else}<b>{l.name}</b>{/if}<small>{l.under}</small></div>
					<button type="button" class="hb-btn" class:on={l.on} aria-pressed={l.on} aria-label="{l.on ? 'Stop following' : 'Follow'} {l.name}" onclick={l.press}>{#if l.on}<Icon name="check" size={16} />Following{:else}Follow{/if}</button>
				</div>
			{/each}
		</div>
		{#if lines.length > limit}<p class="more"><button type="button" class="hb-btn" onclick={() => (limit += 200)}>Show more</button></p>{/if}
	{/if}
</section>

<style>
	.fo { min-width: 0; padding-bottom: 64px; font-family: var(--font-ui); color: var(--text); }
	.hb-tabs { margin: 24px 0 18px; }
	.n { margin-inline-start: 7px; color: var(--text-muted); font-size: var(--fs-2); font-weight: 400; }
	.hb-btn { min-width: 118px; }
	.on { background: none; color: var(--accent-text); }
	.more { display: grid; place-items: center; margin: 24px 0 0; }
	@media (max-width: 767px) { .hb-find { width: 100%; } }
</style>
