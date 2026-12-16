<!-- Harbor finish pass (Ben 2026-12-15, H2 + H4): the one page frame every Harbor
     page starts with. Sea-green icon, the page name in the same spot and size on
     every page, the page's buttons on the right, and the side-menu row's other
     pages (Movies · Stats · Tidy) as one row of tabs under the name.
     Looks live in harbor-frame.css (.hp-*). -->
<script lang="ts">
	import { untrack, type Snippet } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import type { IconName } from '#lib/ui/Icon.svelte';
	import { pageHead } from './page-head.svelte.ts';

	let {
		icon,
		title,
		sub = '',
		actions,
		after
	}: {
		icon: IconName;
		title: string;
		/** A short grey line beside the name (a date range, an address). */
		sub?: string;
		/** Buttons on the right of the name. */
		actions?: Snippet;
		/** Anything that belongs right under the name and above the tabs. */
		after?: Snippet;
	} = $props();

	$effect(() => {
		untrack(() => (pageHead.heads += 1));
		return () => untrack(() => (pageHead.heads -= 1));
	});

	const links = $derived(pageHead.row && pageHead.row.tabs.length > 1 ? pageHead.row.tabs : []);
</script>

<div class="hp-frame">
	<header class="hp-head">
		<span class="hp-ico" aria-hidden="true"><Icon name={icon} size={20} /></span>
		<h1>{title}</h1>
		{#if sub}<span class="hp-sub">{sub}</span>{/if}
		<span class="hp-grow"></span>
		{#if actions}<div class="hp-acts">{@render actions()}</div>{/if}
	</header>
	{@render after?.()}
	{#if links.length}
		<nav class="hp-links" aria-label="{pageHead.row?.label} pages" data-testid="harbor-tabs">
			{#each links as t (t.href)}
				<a href={pageHead.link(t.href)} class:on={pageHead.tab === t.href} aria-current={pageHead.tab === t.href ? 'page' : undefined}>{t.label}{#if t.badge}<b>{t.badge > 99 ? '99+' : t.badge}</b>{/if}</a>
			{/each}
		</nav>
	{/if}
</div>
