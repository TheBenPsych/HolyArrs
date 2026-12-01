<!-- Harbor: the "From who you follow" card on Home (Ben 2026-11-30). New
     albums, books and manga chapters that came in by themselves, each with
     Undo while it hasn't arrived yet. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import type { NewsItem } from './media.ts';

	let items = $state<NewsItem[] | null>(null);

	async function load() {
		try {
			items = (await api.get<{ items: NewsItem[] }>('/harbor/following/news')).items;
		} catch {
			items = [];
		}
	}
	onMount(() => void load());

	const ICON = { album: 'music', book: 'library', manga: 'image' } as const;

	async function undo(n: NewsItem) {
		try {
			const r = await api.post<{ words: string }>(n.kind === 'album' ? '/harbor/following/undo-album' : '/harbor/media/news/undo', { id: n.id });
			toasts.push(r.words, 'ok');
			items = (items ?? []).filter((x) => x !== n);
		} catch (e) {
			toasts.push(message(e), 'fail');
		}
	}
	const href = (n: NewsItem) => (n.kind === 'manga' ? to(`/library/manga/series?title=${encodeURIComponent(n.title || n.name)}`) : n.kind === 'book' ? to('/books') : undefined);
</script>

{#if items && items.length}
	<section class="hm-card" data-testid="harbor-follow-news">
		<div class="hm-card-h">
			<span class="hm-hic" style:--hm-c="var(--sea-music)"><Icon name="heart" size={16} /></span>
			<h2>From who you follow</h2>
			<a class="hm-link" href={to('/following')}>Who you follow</a>
		</div>
		<div class="hm-rows">
			{#each items as n, i (i)}
				<div class="hm-row">
					<span class="hm-hic" style:--hm-c={n.kind === 'album' ? 'var(--sea-music)' : n.kind === 'book' ? 'var(--sea-books)' : 'var(--sea-manga)'}><Icon name={ICON[n.kind]} size={15} /></span>
					<span class="hm-t">{#if href(n)}<a class="hm-link" href={href(n)}><b>{n.name}</b></a>{:else}<b>{n.name}</b>{/if}<span>{n.line}</span></span>
					<span class="hm-end">{#if n.can_undo && n.id}<button type="button" class="hm-btn sm ghost" onclick={() => void undo(n)}>Undo</button>{/if}</span>
				</div>
			{/each}
		</div>
	</section>
{/if}
