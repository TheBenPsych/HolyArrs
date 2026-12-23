<!-- Angler's two menus (picked by Ben). The slim bar holds the 7 places and,
     at the bottom, All pages. The second menu beside it names every page of
     the place you are in; it stays shut on a place with one page (Home), and
     on tablets, where the strip above the page opens it instead
     (HarborTopStrip). Phones use the bar at the bottom. -->
<script lang="ts">
	import Icon, { type IconName } from '#lib/ui/Icon.svelte';
	import HarborMark from './HarborMark.svelte';
	import HarborPlacePages from './HarborPlacePages.svelte';
	import HarborSay from './HarborSay.svelte';
	import HarborSearch from './HarborSearch.svelte';
	import { pagesOf, type Place, type PlaceId } from './places.ts';

	let {
		places,
		here,
		pageId,
		link,
		brandHref,
		everything = false,
		pages = true
	}: {
		places: Place[];
		/** The place this page belongs to. */
		here: PlaceId | null;
		pageId: string | null;
		/** Turns an app path into a link (base path). */
		link: (href: string) => string;
		brandHref: string;
		/** The All pages page is open. */
		everything?: boolean;
		/** Draw the second menu. */
		pages?: boolean;
	} = $props();

	const now = $derived(places.find((p) => p.id === here));
	const first = (p: Place) => link(pagesOf([p])[0].href);
</script>

<div class="harbor-side" class:solo={!pages || !now} data-testid="harbor-side">
	<nav class="rail" aria-label="Places">
		<a class="brand" href={brandHref} aria-label="Angler, Home"><HarborMark size={40} /></a>
		{#each places as p (p.id)}
			{@const on = !everything && here === p.id}
			<a href={first(p)} class="pl" class:on aria-current={on ? 'page' : undefined} data-testid="side-{p.id}">
				<Icon name={p.icon as IconName} size={22} /><span>{p.name}</span>
				{#if p.asks}<em class="count">{p.asks > 99 ? '99+' : p.asks}<span class="sr-only"> waiting for an answer</span></em>
				{:else if p.bad}<i class="dot"><span class="sr-only">, needs a look</span></i>{/if}
			</a>
		{/each}
		<a href={link('/places')} class="pl all" class:on={everything} aria-current={everything ? 'page' : undefined} data-testid="side-all"><Icon name="grid" size={22} /><span>All pages</span></a>
	</nav>
	{#if pages && now}
		<nav class="sub" aria-label="{now.name} pages" data-testid="side-pages">
			<h2>{now.name}</h2>
			<HarborPlacePages place={now} here={pageId} {link} />
		</nav>
	{/if}
</div>
<HarborSearch {places} />
<HarborSay />

<style>
	.harbor-side { position: fixed; inset-block: 0; inset-inline-start: 0; z-index: 40; display: flex; width: var(--sidebar-expanded); background: var(--sidebar-solid); }
	.harbor-side.solo { width: var(--sidebar-collapsed); }
	@media (max-width: 767px) { .harbor-side { display: none; } }

	.rail { width: var(--sidebar-collapsed); flex: none; display: flex; flex-direction: column; align-items: center; gap: 3px; padding: calc(14px + env(safe-area-inset-top)) 0 10px; border-inline-end: 1px solid var(--line-soft); overflow-y: auto; scrollbar-width: none; }
	.rail::-webkit-scrollbar { display: none; }
	.brand { flex: none; margin: 2px 0 12px; border-radius: var(--r-b); color: var(--text); }
	.pl { position: relative; flex: none; display: grid; justify-items: center; align-content: center; gap: 4px; width: 80px; height: 62px; border-radius: var(--r-c); color: var(--text-muted); font: 400 var(--fs-1)/1.2 var(--font-ui); text-decoration: none; }
	.pl:hover { background: var(--surface-1); color: var(--text); }
	.pl.on { background: var(--accent-fill); color: var(--accent-ink); font-weight: 500; }
	.all { margin-top: auto; }
	:is(.brand, .pl):focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.count { position: absolute; top: 5px; right: 12px; min-width: 18px; padding: 0 5px; border-radius: var(--r-pill); background: var(--accent); color: var(--accent-ink); font: 600 var(--fs-1)/1.5 var(--font-ui); font-style: normal; text-align: center; }
	.pl.on .count { background: var(--accent-ink); color: var(--accent); }
	.dot { position: absolute; top: 9px; right: 18px; width: 9px; height: 9px; border-radius: 50%; background: var(--fail); }
	.pl.on .dot { background: var(--accent-ink); }

	.sub { flex: 1; min-width: 0; padding: calc(20px + env(safe-area-inset-top)) 12px 24px; border-inline-end: 1px solid var(--line-soft); overflow-y: auto; scrollbar-width: thin; scrollbar-color: var(--line) transparent; }
	h2 { margin: 0; padding: 0 10px 10px; color: var(--text); font: 500 var(--fs-4)/1.25 var(--font-ui); letter-spacing: -0.01em; }
	@media (max-height: 640px) { .pl { height: 54px; } .brand { margin-bottom: 4px; } }
</style>
