<!-- The thin row at the top of a page (redesign 3): the other pages that
     belong to this side-menu row as small tabs (so every older HolyArrs page
     keeps a home), a page's own top-bar buttons, and the search field on the
     pages built around it (Search, Settings). Nothing shows when a page has
     none of these. -->
<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';
	import { SearchField } from '#lib/discover/index.ts';
	import { barTools, barLead } from '#lib/core/search-field.svelte.ts';
	import HarborAsk from './HarborAsk.svelte';
	import type { SideRow } from './sidemenu.ts';

	let {
		row,
		tab,
		link,
		searchKey,
		keepField = false,
		back = false
	}: {
		row: SideRow | null;
		tab: string | null;
		link: (href: string) => string;
		searchKey: string;
		/** Show HolyArrs's search field (Search and Settings pages). */
		keepField?: boolean;
		/** A detail page: a back arrow. */
		back?: boolean;
	} = $props();

	const tabs = $derived(row && row.tabs.length > 1 ? row.tabs : []);
	const shown = $derived(tabs.length > 0 || keepField || back || !!barLead.snippet || !!barTools.snippet);
</script>

{#if shown}
	<div class="harbor-pagebar" data-testid="harbor-pagebar">
		{#if back}<button type="button" class="back" aria-label="Back" title="Back" onclick={() => window.history.back()}><Icon name="chevronLeft" size={18} /></button>{/if}
		{#if barLead.snippet}<div class="slot">{@render barLead.snippet()}</div>{/if}
		{#if row && tabs.length}
			<nav class="tabs" aria-label="{row.label} pages" data-testid="harbor-tabs">
				{#each tabs as t (t.href)}
					<a href={link(t.href)} class="tab" class:on={tab === t.href} aria-current={tab === t.href ? 'page' : undefined}>{t.label}{#if t.badge}<b>{t.badge > 99 ? '99+' : t.badge}</b>{/if}</a>
				{/each}
			</nav>
		{/if}
		<span class="grow"></span>
		{#if barTools.snippet}<div class="slot">{@render barTools.snippet()}</div>{/if}
		{#if keepField}<div class="srch"><HarborAsk><SearchField {searchKey} /></HarborAsk></div>{/if}
	</div>
{/if}

<style>
	.harbor-pagebar {
		display: flex; align-items: center; gap: 8px; flex-wrap: wrap;
		padding: calc(14px + env(safe-area-inset-top)) var(--gutter) 6px;
	}
	.grow { flex: 1; }
	.back { width: 34px; height: 34px; display: grid; place-items: center; border-radius: var(--r-b); border: 1px solid var(--line); background: var(--surface-1); color: var(--text); cursor: pointer; }
	.back:hover { background: var(--surface-2); }
	.back:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.tabs { display: flex; gap: 4px; overflow-x: auto; scrollbar-width: none; min-width: 0; }
	.tabs::-webkit-scrollbar { display: none; }
	.tab {
		flex: none; display: flex; align-items: center; gap: 6px; height: 32px; padding: 0 12px; border-radius: var(--r-b);
		color: var(--text-muted); font: 500 var(--fs-2)/1 var(--font-ui); text-decoration: none; white-space: nowrap;
	}
	.tab:hover { color: var(--text); background: var(--surface-2); }
	.tab.on { color: var(--text); background: var(--surface-3); }
	.tab:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.tab b { min-width: 18px; height: 18px; padding: 0 5px; display: grid; place-items: center; border-radius: var(--r-b); background: var(--accent-fill); color: var(--accent-ink, #04201d); font: 600 10.5px/1 var(--font-ui); }
	.slot { display: flex; align-items: center; gap: 8px; }
	.srch :global(.ui-search) { width: clamp(200px, 24vw, 320px); }
	@media (max-width: 767px) {
		.srch { width: 100%; }
		.srch :global(.ui-search) { width: 100%; }
	}
</style>
