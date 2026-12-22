<!-- The thin row at the top of a page (redesign 3): the other pages that
     belong to this side-menu row as small tabs (so every older HolyArrs page
     keeps a home), a page's own top-bar buttons, and the search field on the
     pages built around it (Search, Settings). Nothing shows when a page has
     none of these. -->
<script lang="ts">
	import { untrack } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { SearchField } from '#lib/discover/index.ts';
	import { barTools, barLead } from '#lib/core/search-field.svelte.ts';
	import HarborAsk from './HarborAsk.svelte';
	import type { SideRow } from './sidemenu.ts';
	import { pageHead } from './page-head.svelte.ts';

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

	// Harbor finish pass (H2): a page with HarborTitle shows these links under its own name.
	$effect(() => {
		const [r, t, l] = [row, tab, link];
		untrack(() => {
			pageHead.row = r;
			pageHead.tab = t;
			pageHead.link = l;
		});
	});
	const tabs = $derived(row && row.tabs.length > 1 && pageHead.heads === 0 && !pageHead.own ? row.tabs : []);
	const shown = $derived(tabs.length > 0 || keepField || (back && !pageHead.own && !pageHead.titles) || (!pageHead.titles && (!!barLead.snippet || !!barTools.snippet)));
</script>

{#if shown}
	<div class="harbor-pagebar" data-testid="harbor-pagebar">
		{#if back && !pageHead.own && !pageHead.titles}<button type="button" class="back" aria-label="Back" title="Back" onclick={() => window.history.back()}><Icon name="chevronLeft" size={18} /></button>{/if}
		{#if barLead.snippet && !pageHead.titles}<div class="slot">{@render barLead.snippet()}</div>{/if}
		{#if row && tabs.length}
			<nav class="tabs" aria-label="{row.label} pages" data-testid="harbor-tabs">
				{#each tabs as t (t.href)}
					<a href={link(t.href)} class="tab" class:on={tab === t.href} aria-current={tab === t.href ? 'page' : undefined}>{t.label}{#if t.badge}<b>{t.badge > 99 ? '99+' : t.badge}</b>{/if}</a>
				{/each}
			</nav>
		{/if}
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
	.tabs { display: flex; gap: 24px; overflow-x: auto; scrollbar-width: none; min-width: 0; border-bottom: 1px solid var(--line); }
	.tabs::-webkit-scrollbar { display: none; }
	/* Same tabs as harbor-frame.css .hp-links. */
	.tab { flex: none; display: flex; align-items: center; gap: 8px; padding: 2px 0 12px; margin-bottom: -1px; border-bottom: 2px solid transparent; color: var(--text-muted); font: 500 var(--fs-3)/1 var(--font-ui); text-decoration: none; white-space: nowrap; }
	.tab:hover { color: var(--text); }
	.tab.on { color: var(--text); border-bottom-color: var(--accent); }
	.tab:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.tab b { min-width: 18px; height: 18px; padding: 0 5px; display: grid; place-items: center; border-radius: var(--r-b); background: var(--accent-soft); color: var(--accent-text); font: 600 var(--fs-1)/1 var(--font-ui); }
	.slot { display: flex; align-items: center; gap: 8px; }
	.srch :global(.ui-search) { width: clamp(200px, 24vw, 320px); }
	@media (max-width: 767px) {
		.srch { width: 100%; }
		.srch :global(.ui-search) { width: 100%; }
	}
</style>
