<!-- Harbor: the new Calendar (redesign 3, part 4). HolyArrs's own Calendar stays at ?old=1 and for a picked month (?month=). -->
<script lang="ts">
	import type { Snippet } from 'svelte';
	import { page } from '$app/state';
	import { HarborCalendar } from '#lib/harbor/index.ts';

	let { children }: { children: Snippet } = $props();
	const harbor = $derived(!page.url.searchParams.has('old') && !page.url.searchParams.has('month') && page.url.pathname.endsWith('/calendar'));
</script>

{#if harbor}<HarborCalendar />{:else}{@render children()}{/if}
