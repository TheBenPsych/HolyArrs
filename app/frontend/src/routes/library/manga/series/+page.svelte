<!-- Harbor: one manga in the new look (lib/harbor/HarborMangaGrid.svelte). -->
<script lang="ts">
	import { page } from '$app/state';
	import { HarborMangaGrid } from '#lib/harbor/index.ts';

	const title = $derived(page.url.searchParams.get('title') ?? '');
</script>

<svelte:head><title>{title || 'Manga'} · Harbor</title></svelte:head>
{#key title}<HarborMangaGrid {title} />{/key}
