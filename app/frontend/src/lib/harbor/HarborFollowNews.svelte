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

	/** On the page of who you follow itself: no link back to it. */
	let { here = false }: { here?: boolean } = $props();

	let items = $state<NewsItem[] | null>(null);

	async function load() {
		try {
			items = (await api.get<{ items: NewsItem[] }>('/harbor/following/news')).items;
		} catch {
			items = [];
		}
	}
	onMount(() => void load());

	const ICON = { album: 'music', book: 'book', manga: 'image' } as const;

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
	<section class="hb-deck" data-testid="harbor-follow-news">
		<div class="hb-dh"><h2>From who you follow</h2>{#if !here}<a class="hb-btn q" href={to('/following')}>Who you follow</a>{/if}</div>
		{#each items as n, i (i)}
			<div class="hb-row">
				<span class="hb-sq"><Icon name={ICON[n.kind]} size={20} /></span>
				<div class="g">{#if href(n)}<a href={href(n)}><b>{n.name}</b></a>{:else}<b>{n.name}</b>{/if}<small>{n.line}</small></div>
				{#if n.can_undo && n.id}<button type="button" class="hb-btn" onclick={() => void undo(n)}>Undo</button>{/if}
			</div>
		{/each}
	</section>
{/if}

<style>
	.hb-sq { background: var(--accent-soft); color: var(--accent-text); }
</style>
