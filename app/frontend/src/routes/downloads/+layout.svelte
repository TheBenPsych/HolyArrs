<script lang="ts">
	import type { Snippet } from 'svelte';
	import { page } from '$app/state'; // Harbor
	import { HarborDownloads, HarborHistory } from '#lib/harbor/index.ts'; // Harbor

	// Each Downloads page shows its own header; History has its own sidebar item.
	let { children }: { children: Snippet } = $props();
	// Harbor: the new Downloads and History pages (redesign 3, part 4). HolyArrs's own pages stay at ?old=1 (and History for one title or episode).
	const q = $derived(page.url.searchParams);
	const harbor = $derived(q.has('old') || q.has('title') || q.has('episode') ? null : page.url.pathname.endsWith('/downloads/history') ? 'history' : page.url.pathname.endsWith('/downloads') ? 'downloads' : null);
</script>

{#if harbor === 'downloads'}<HarborDownloads />{:else if harbor === 'history'}<HarborHistory />{:else}{@render children()}{/if}
