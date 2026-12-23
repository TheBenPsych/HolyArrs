<!-- The thin row under the strip, only on older pages that need it: a way
     back, a page's own top-bar buttons, and the search field on the page built
     around it (Search). Nothing shows when a page has none of these. -->
<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';
	import { SearchField } from '#lib/discover/index.ts';
	import { barTools, barLead } from '#lib/core/search-field.svelte.ts';
	import HarborAsk from './HarborAsk.svelte';
	import { pageHead } from './page-head.svelte.ts';

	let {
		searchKey,
		keepField = false,
		back = false
	}: {
		searchKey: string;
		/** Show HolyArrs's search field (the Search page). */
		keepField?: boolean;
		/** A detail page: a back arrow. */
		back?: boolean;
	} = $props();
	const shown = $derived(keepField || (back && !pageHead.own && !pageHead.titles) || (!pageHead.titles && (!!barLead.snippet || !!barTools.snippet)));
</script>

{#if shown}
	<div class="harbor-pagebar" data-testid="harbor-pagebar">
		{#if back && !pageHead.own && !pageHead.titles}<button type="button" class="back" aria-label="Back" title="Back" onclick={() => window.history.back()}><Icon name="chevronLeft" size={18} /></button>{/if}
		{#if barLead.snippet && !pageHead.titles}<div class="slot">{@render barLead.snippet()}</div>{/if}
		<span class="grow"></span>
		{#if barTools.snippet && !pageHead.titles}<div class="slot">{@render barTools.snippet()}</div>{/if}
		{#if keepField}<div class="srch"><HarborAsk><SearchField {searchKey} /></HarborAsk></div>{/if}
	</div>
{/if}

<style>
	.harbor-pagebar {
		display: flex; align-items: center; gap: 8px; flex-wrap: wrap;
		/* On main's own left line (main already has the gutter). */
		padding: env(safe-area-inset-top) 0 16px;
	}
	.grow { flex: 1; }
	.back { width: 34px; height: 34px; display: grid; place-items: center; border-radius: var(--r-b); border: 1px solid var(--line); background: var(--surface-1); color: var(--text); cursor: pointer; }
	.back:hover { background: var(--surface-2); }
	.back:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.slot { display: flex; align-items: center; gap: 8px; }
	.srch :global(.ui-search) { width: clamp(200px, 24vw, 320px); }
	@media (max-width: 767px) {
		.srch { width: 100%; }
		.srch :global(.ui-search) { width: 100%; }
	}
</style>
