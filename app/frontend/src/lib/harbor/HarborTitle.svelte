<!-- The top of a page: one sentence that says how things are, a quiet line
     under it, and the page's buttons on the right (its own top-bar buttons
     too, taken over from HarborPageBar). The second menu names the other pages
     of the place, so there are no tabs here. -->
<script lang="ts">
	import { untrack, type Snippet } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { barLead, barTools } from '#lib/core/search-field.svelte.ts';
	import { pageHead } from './page-head.svelte.ts';

	let {
		title,
		sub = '',
		actions,
		testid,
		back,
		where = ''
	}: {
		title: string;
		sub?: string;
		actions?: Snippet;
		testid?: string;
		/** One level up, as a small line above the name: "Settings / Library". */
		back?: { href: string; name: string };
		where?: string;
	} = $props();

	$effect(() => {
		untrack(() => (pageHead.titles += 1));
		return () => untrack(() => (pageHead.titles -= 1));
	});
</script>

<div class="ht">
	{#if back}<nav class="up" aria-label="Where you are"><a href={pageHead.link(back.href)} data-testid="page-back"><Icon name="chevronLeft" size={16} />{back.name}</a>{#if where}<span aria-hidden="true">/</span><span>{where}</span>{/if}</nav>{/if}
	<header class="hb-head">
		<div><h1 data-testid={testid}>{title}</h1>{#if sub}<p>{sub}</p>{/if}</div>
		{#if actions || barLead.snippet || barTools.snippet}<div class="acts">{@render actions?.()}{@render barTools.snippet?.()}{@render barLead.snippet?.()}</div>{/if}
	</header>
</div>

<style>
	.ht { min-width: 0; }
	.up { display: flex; align-items: center; gap: 8px; margin: 0 0 6px -5px; color: var(--text-muted); font: 400 var(--fs-2)/1.2 var(--font-ui); }
	.up a { display: inline-flex; align-items: center; gap: 4px; min-height: 32px; padding-inline-end: 4px; border-radius: var(--r-s); color: inherit; text-decoration: none; }
	.up a:hover { color: var(--text); }
	.up a:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.hb-head { margin-bottom: 14px; }
	.acts { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
	@media (max-width: 767px) {
		.hb-head > div:first-child { flex: 1 1 100%; }
	}
</style>
