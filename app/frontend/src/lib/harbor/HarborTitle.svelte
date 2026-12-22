<!-- The top of a page in the tide look (redesign 4, batch 6): one sentence that
     says how things are, a quiet line under it, the page's buttons on the
     right, and the side-menu row's other pages as tabs. It takes the tabs over
     from HarborPageBar, the way HarborPageHead does, and a page's own top-bar
     buttons with them. -->
<script lang="ts">
	import { untrack, type Snippet } from 'svelte';
	import { barLead, barTools } from '#lib/core/search-field.svelte.ts';
	import { pageHead } from './page-head.svelte.ts';

	let { title, sub = '', actions, testid }: { title: string; sub?: string; actions?: Snippet; testid?: string } = $props();

	$effect(() => {
		untrack(() => ((pageHead.heads += 1), (pageHead.titles += 1)));
		return () => untrack(() => ((pageHead.heads -= 1), (pageHead.titles -= 1)));
	});
	const links = $derived(pageHead.row && pageHead.row.tabs.length > 1 ? pageHead.row.tabs : []);
	let bar = $state<HTMLElement>();
	// On a phone the tab you are on can sit off the edge: bring it into view.
	$effect(() => {
		void pageHead.tab;
		const at = bar?.querySelector<HTMLElement>('[aria-current]');
		if (at && bar) bar.scrollLeft = Math.max(0, at.offsetLeft - bar.offsetLeft - 60);
	});
</script>

<div class="ht">
	<header class="hb-head">
		<div><h1 data-testid={testid}>{title}</h1>{#if sub}<p>{sub}</p>{/if}</div>
		{#if actions || barLead.snippet || barTools.snippet}<div class="acts">{@render actions?.()}{@render barTools.snippet?.()}{@render barLead.snippet?.()}</div>{/if}
	</header>
	{#if links.length}
		<nav class="hb-tabs" aria-label="{pageHead.row?.label} pages" data-testid="harbor-tabs" bind:this={bar}>
			{#each links as t (t.href)}
				<a href={pageHead.link(t.href)} aria-current={pageHead.tab === t.href ? 'page' : undefined}>{t.label}{#if t.badge}<em>{t.badge > 99 ? '99+' : t.badge}</em>{/if}</a>
			{/each}
		</nav>
	{/if}
</div>

<style>
	.ht { min-width: 0; }
	.hb-head { margin-bottom: 14px; }
	.acts { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
	@media (max-width: 767px) {
		.hb-head > div:first-child { flex: 1 1 100%; }
	}
</style>
