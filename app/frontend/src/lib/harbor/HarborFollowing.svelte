<!-- Harbor: who you follow (Ben 2026-11-30). Followed artists, authors and
     manga get new albums, books and chapters by themselves; they show on Home
     with Undo. Turning one off stops anything new coming in. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import type { FollowArtist, FollowAuthor, FollowingView } from './media.ts';
	import HarborFollowNews from './HarborFollowNews.svelte';

	let view = $state<FollowingView | null>(null);
	let failed = $state('');
	let q = $state('');
	let tab = $state<'artists' | 'authors' | 'manga'>('artists');

	async function load() {
		failed = '';
		try {
			view = await api.get<FollowingView>('/harbor/following');
		} catch (e) {
			failed = message(e);
		}
	}
	onMount(() => void load());

	const has = (name: string) => !q.trim() || name.toLowerCase().includes(q.trim().toLowerCase());
	const sorted = <T extends { name: string; following: boolean }>(xs: T[]) => xs.filter((x) => has(x.name)).sort((a, b) => Number(b.following) - Number(a.following) || a.name.localeCompare(b.name));
	const artists = $derived(sorted(view?.artists ?? []));
	const authors = $derived(sorted(view?.authors ?? []));
	const manga = $derived((view?.manga ?? []).filter(has));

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

<section class="hm-page" data-testid="harbor-following" style:--hm-c="var(--sea-music)">
	<header class="hm-top">
		<span class="hm-ico" aria-hidden="true"><Icon name="heart" size={22} /></span>
		<div class="hm-grow"><h1>Who you follow</h1><span class="hm-sub">New albums, books and chapters come in by themselves. Each shows on Home with Undo.</span></div>
		<label class="hm-find"><Icon name="search" size={17} /><input type="search" bind:value={q} placeholder="Find a name" aria-label="Find a name" /></label>
	</header>

	<HarborFollowNews />

	<div class="hm-chips" role="group" aria-label="Kind">
		<button type="button" class="hm-chip" class:on={tab === 'artists'} onclick={() => (tab = 'artists')}>Artists{#if view}<b>{view.artists.filter((a) => a.following).length}</b>{/if}</button>
		<button type="button" class="hm-chip" class:on={tab === 'authors'} onclick={() => (tab = 'authors')}>Authors{#if view}<b>{view.authors.filter((a) => a.following).length}</b>{/if}</button>
		<button type="button" class="hm-chip" class:on={tab === 'manga'} onclick={() => (tab = 'manga')}>Manga{#if view}<b>{view.manga.length}</b>{/if}</button>
	</div>

	{#if failed}
		<div class="hm-card"><p class="hm-empty">{failed}</p></div>
	{:else if !view}
		<p class="hm-note">Loading…</p>
	{:else}
		<div class="hm-card">
			<div class="hm-rows">
				{#if tab === 'artists'}
					{#if !artists.length}<p class="hm-empty">No artists in Music yet.</p>{/if}
					{#each artists.slice(0, 300) as a (a.id)}
						<div class="hm-row">
							<span class="hm-t"><b>{a.name}</b><span>{a.albums} {a.albums === 1 ? 'album' : 'albums'}</span></span>
							<span class="hm-end"><button type="button" class="hm-btn sm" class:primary={!a.following} aria-pressed={a.following} onclick={() => void artist(a)}>{a.following ? 'Following' : 'Follow'}</button></span>
						</div>
					{/each}
				{:else if tab === 'authors'}
					{#if view.authors_error}<p class="hm-empty">{view.authors_error}</p>{:else if !authors.length}<p class="hm-empty">No authors in Books yet.</p>{/if}
					{#each authors.slice(0, 300) as a (a.name)}
						<div class="hm-row">
							<span class="hm-t"><b>{a.name}</b><span>{a.books} {a.books === 1 ? 'book' : 'books'}</span></span>
							<span class="hm-end"><button type="button" class="hm-btn sm" class:primary={!a.following} aria-pressed={a.following} onclick={() => void author(a)}>{a.following ? 'Following' : 'Follow'}</button></span>
						</div>
					{/each}
				{:else}
					{#if !manga.length}<p class="hm-empty">You don't follow any manga yet. Open one and press Follow on its page in Manga.</p>{/if}
					{#each manga as m (m)}
						<div class="hm-row">
							<span class="hm-t"><a class="hm-link" href={to(`/library/manga/series?title=${encodeURIComponent(m)}`)}><b>{m}</b></a></span>
							<span class="hm-end"><button type="button" class="hm-btn sm" onclick={() => void unfollowManga(m)}>Following</button></span>
						</div>
					{/each}
				{/if}
			</div>
		</div>
	{/if}
</section>
