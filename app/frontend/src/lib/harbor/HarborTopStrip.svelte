<!-- The strip at the top of every page: one box that finds a title, a page or
     a setting (Ctrl K opens it too), the bell, day or night, and you. Where
     the second menu is not on screen (phones, tablets, or folded away) a
     button under it says where you are and opens that menu as a sheet. -->
<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import Sheet from '#lib/ui/Sheet.svelte';
	import HarborPlacePages from './HarborPlacePages.svelte';
	import { openSearch } from './search.svelte.ts';
	import { isSolo, type Place, type PlacePage } from './places.ts';

	let {
		place,
		page,
		link,
		searchKey,
		night = true,
		onlook,
		account,
		beside = false
	}: {
		place: Place | null;
		page: PlacePage | null;
		link: (href: string) => string;
		searchKey: string;
		/** The night colours are on now. */
		night?: boolean;
		/** Switches between night and day. Left out in the retro themes, which are always light. */
		onlook?: () => void;
		/** The bell and you. */
		account?: Snippet;
		/** The second menu is on screen beside the page. */
		beside?: boolean;
	} = $props();

	let open = $state(false);
	const where = $derived(!beside && place && !isSolo(place) ? place : null);
</script>

<div class="strip" data-testid="harbor-strip">
	<button type="button" class="any" onclick={() => openSearch()} aria-haspopup="dialog" data-testid="harbor-search-pill">
		<Icon name="search" size={19} /><span class="long">Find a title, a page or a setting</span><span class="short">Find anything</span><kbd>{searchKey}</kbd>
	</button>
	<div class="r">
		{#if onlook}<button type="button" class="look" onclick={onlook} aria-label={night ? 'Switch to day colors' : 'Switch to night colors'} title={night ? 'Day colors' : 'Night colors'} data-testid="side-look"><Icon name={night ? 'sun' : 'moon'} size={20} /></button>{/if}
		{@render account?.()}
	</div>
</div>
{#if where}
	<button type="button" class="where" aria-haspopup="dialog" aria-expanded={open} onclick={() => (open = true)} data-testid="harbor-where"><span class="p">{where.name}</span><b>{page?.name ?? 'All pages here'}</b><Icon name="chevronDown" size={18} /></button>
	<Sheet bind:open title={where.name} size="sm">
		{#if open}<nav aria-label="{where.name} pages"><HarborPlacePages place={where} here={page?.id ?? null} {link} big onpick={() => (open = false)} /></nav>{/if}
	</Sheet>
{/if}

<style>
	.strip { display: flex; align-items: center; gap: 10px; margin-bottom: 22px; padding-top: env(safe-area-inset-top); }
	.any { flex: 1; max-width: 560px; min-width: 0; display: flex; align-items: center; gap: 12px; height: 42px; padding: 0 10px 0 13px; border: 1px solid var(--line); border-radius: var(--r-b); background: var(--surface-1); color: var(--text-muted); font: 400 var(--fs-2)/1.2 var(--font-ui); text-align: start; cursor: text; }
	.any:hover { border-color: var(--line-strong); color: var(--text); }
	.any > span { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
	.any .short { display: none; }
	kbd { flex: none; padding: 0 7px; border-radius: var(--r-s); background: var(--surface-2); color: var(--text-muted); font: 400 var(--fs-1)/1.8 var(--font-ui); }
	.r { display: flex; align-items: center; gap: 4px; margin-inline-start: auto; }
	.look { width: 42px; height: 42px; flex: none; display: grid; place-items: center; border: 0; border-radius: var(--r-b); background: none; color: var(--text-muted); cursor: pointer; }
	.look:hover { background: var(--surface-1); color: var(--text); }
	.where { display: flex; align-items: center; gap: 8px; min-height: 44px; margin: -8px 0 18px; padding: 0 12px 0 14px; border: 0; border-radius: var(--r-b); background: var(--surface-1); color: var(--text); font: 400 var(--fs-3)/1.2 var(--font-ui); text-align: start; cursor: pointer; }
	.where .p { color: var(--text-muted); }
	.where b { flex: 1; font-weight: 500; }
	.where:hover { background: var(--surface-2); }
	:is(.any, .look, .where):focus-visible { outline: none; box-shadow: var(--focus-ring); }
	@media (max-width: 767px) {
		.strip { margin-bottom: 14px; }
		.where { width: 100%; margin-top: 0; margin-bottom: 16px; }
		.look, kbd, .any .long { display: none; }
		.any .short { display: block; }
		.any { height: 44px; font-size: var(--fs-3); }
	}
</style>
