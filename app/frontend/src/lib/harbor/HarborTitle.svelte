<!-- The top of a page in the tide look (redesign 4, batch 6): one sentence that
     says how things are, a quiet line under it, the page's buttons on the
     right, and the side-menu row's other pages as tabs. It takes the tabs over
     from HarborPageBar and a page's own top-bar
     buttons with them. -->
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
		where = '',
		tabs,
		at
	}: {
		title: string;
		sub?: string;
		actions?: Snippet;
		testid?: string;
		/** One level up, as a small line above the name: "Settings / Library". */
		back?: { href: string; name: string };
		where?: string;
		/** The page's own tabs, in place of its side-menu row's. dot: something there needs you. */
		tabs?: { href: string; label: string; badge?: number; dot?: boolean }[];
		at?: string;
	} = $props();

	$effect(() => {
		untrack(() => ((pageHead.heads += 1), (pageHead.titles += 1)));
		return () => untrack(() => ((pageHead.heads -= 1), (pageHead.titles -= 1)));
	});
	const own = $derived<{ href: string; label: string; badge?: number; dot?: boolean }[]>(tabs ?? pageHead.row?.tabs ?? []);
	const links = $derived(own.length > 1 ? own : []);
	const here = $derived(tabs ? at : pageHead.tab);
	let bar = $state<HTMLElement>();
	// On a phone the tab you are on can sit off the edge: bring it into view.
	$effect(() => {
		void here;
		const at = bar?.querySelector<HTMLElement>('[aria-current]');
		if (at && bar) bar.scrollLeft = Math.max(0, at.offsetLeft - bar.offsetLeft - 60);
	});
</script>

<div class="ht">
	{#if back}<nav class="up" aria-label="Where you are"><a href={pageHead.link(back.href)} data-testid="page-back"><Icon name="chevronLeft" size={16} />{back.name}</a>{#if where}<span aria-hidden="true">/</span><span>{where}</span>{/if}</nav>{/if}
	<header class="hb-head">
		<div><h1 data-testid={testid}>{title}</h1>{#if sub}<p>{sub}</p>{/if}</div>
		{#if actions || barLead.snippet || barTools.snippet}<div class="acts">{@render actions?.()}{@render barTools.snippet?.()}{@render barLead.snippet?.()}</div>{/if}
	</header>
	{#if links.length}
		<nav class="hb-tabs" aria-label="{where || pageHead.row?.label} pages" data-testid="harbor-tabs" bind:this={bar}>
			{#each links as t (t.href)}
				<a href={pageHead.link(t.href)} aria-current={here === t.href ? 'page' : undefined}>{t.label}{#if t.badge}<em>{t.badge > 99 ? '99+' : t.badge}</em>{/if}{#if t.dot}<i><span class="sr-only">, needs you</span></i>{/if}</a>
			{/each}
		</nav>
	{/if}
</div>

<style>
	.ht { min-width: 0; }
	.up { display: flex; align-items: center; gap: 8px; margin: 0 0 6px -5px; color: var(--text-muted); font: 400 var(--fs-2)/1.2 var(--font-ui); }
	.up a { display: inline-flex; align-items: center; gap: 4px; min-height: 32px; padding-inline-end: 4px; border-radius: var(--r-s); color: inherit; text-decoration: none; }
	.up a:hover { color: var(--text); }
	.up a:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	i { display: inline-block; width: 7px; height: 7px; margin-inline-start: 7px; border-radius: var(--r-pill); background: var(--wait); vertical-align: middle; }
	.hb-head { margin-bottom: 14px; }
	.acts { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
	@media (max-width: 767px) {
		.hb-head > div:first-child { flex: 1 1 100%; }
	}
</style>
