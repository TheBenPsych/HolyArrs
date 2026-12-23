<!-- All pages: the whole map on one screen, drawn from the same list the menus
     use. Every page says what is on it and what the old app called it. -->
<script lang="ts">
	import Icon, { type IconName } from '#lib/ui/Icon.svelte';
	import { pagesOf } from './places.ts';
	import { pageHead } from './page-head.svelte.ts';

	const places = $derived(pageHead.places);
	const total = $derived(pagesOf(places).length);
</script>

<svelte:head><title>All pages · Angler</title></svelte:head>

<section data-testid="harbor-all-pages">
	<header class="hb-head"><div><h1>All pages</h1><p>{total} pages in {places.length} places. Tap one to go there.</p></div></header>
	<div class="map">
		{#each places as p (p.id)}
			{#each p.groups as g, i (g.name)}
				<div class="blk">
					{#if !i}<h2><Icon name={p.icon as IconName} size={20} />{p.name}</h2>{/if}
					{#if g.name && g.name !== p.name}<h3>{g.name}</h3>{/if}
					{#each g.pages as x (x.id)}
						<a href={pageHead.link(x.href)}><b>{x.name}</b>{#if x.was}{' '}<span>was {x.was}</span>{/if}{#if x.what}<small>{x.what}</small>{/if}</a>
					{/each}
				</div>
			{/each}
		{/each}
	</div>
</section>

<style>
	.map { columns: 4 250px; column-gap: 28px; }
	.blk { margin-bottom: 18px; }
	.blk h2, .blk h3 { break-after: avoid; }
	h2 { display: flex; align-items: center; gap: 9px; margin: 0 0 6px; padding-top: 6px; color: var(--text); font: 500 var(--fs-4)/1.25 var(--font-ui); }
	h3 { margin: 0 0 2px; color: var(--text-muted); font: 400 var(--fs-2)/1.3 var(--font-ui); }
	a { display: block; padding: 8px 0; border-top: 1px solid var(--line-soft); break-inside: avoid; color: var(--text); font: 400 var(--fs-2)/1.35 var(--font-ui); text-decoration: none; }
	a b { font-weight: 500; }
	a:hover b { color: var(--accent-text); }
	a:focus-visible { outline: none; border-radius: var(--r-s); box-shadow: var(--focus-ring); }
	a span, small { color: var(--text-muted); font-size: var(--fs-2); }
	small { display: block; }
	@media (max-width: 767px) { .map { columns: 1; } a { padding: 11px 0; } }
</style>
