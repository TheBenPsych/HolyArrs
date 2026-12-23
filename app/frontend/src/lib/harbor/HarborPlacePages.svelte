<!-- The second menu's list: every page of one place, in its groups, with a
     count where one helps. The computer's second column and the sheet on a
     phone or tablet both draw this. Settings has too many pages to show at
     once, so its groups fold: the one you are in is open. -->
<script lang="ts">
	import { untrack } from 'svelte';
	import type { Place, PlacePage } from './places.ts';

	let {
		place,
		here,
		link,
		big = false,
		onpick
	}: {
		place: Place;
		/** The page you are on. */
		here: string | null;
		link: (href: string) => string;
		/** Finger-sized rows (phones and tablets). */
		big?: boolean;
		onpick?: () => void;
	} = $props();

	const folds = $derived(place.id === 'settings');
	let open = $state<string | null>(null);
	$effect(() => {
		const mine = place.groups.find((g) => g.name && g.pages.some((p) => p.id === here))?.name ?? null;
		untrack(() => (open = mine));
	});
</script>

{#snippet row(p: PlacePage)}
	<li>
		<a href={link(p.href)} class="ni" class:on={here === p.id} aria-current={here === p.id ? 'page' : undefined} onclick={() => onpick?.()} data-testid="page-{p.id.replaceAll('/', '-')}">
			<span class="t">{p.name}</span>
			{#if p.count}<em class="count" class:asks={p.asks} class:bad={p.bad}>{p.count > 999 ? '999+' : p.count}{#if p.bad}<span class="sr-only">, needs a look</span>{/if}</em>
			{:else if p.bad}<i class="dot red"><span class="sr-only">, needs a look</span></i>{/if}
		</a>
	</li>
{/snippet}

<div class="pages" class:big>
	{#each place.groups as g (g.name)}
		{#if folds && g.name}
			<button type="button" class="ni fold" aria-expanded={open === g.name} onclick={() => (open = open === g.name ? null : g.name)}>
				<span class="t">{g.name}</span>{#if open !== g.name && g.pages.some((p) => p.bad)}<i class="dot red"><span class="sr-only">, needs a look</span></i>{/if}<span class="chev" aria-hidden="true"></span>
			</button>
			{#if open === g.name}<ul class="in">{#each g.pages as p (p.id)}{@render row(p)}{/each}</ul>{/if}
		{:else}
			{#if g.name && g.name !== place.name}<h3 class="ng">{g.name}</h3>{/if}
			<ul>{#each g.pages as p (p.id)}{@render row(p)}{/each}</ul>
		{/if}
	{/each}
</div>

<style>
	.pages { display: flex; flex-direction: column; gap: 1px; }
	ul { display: flex; flex-direction: column; gap: 1px; margin: 0; padding: 0; list-style: none; }
	.in { padding: 0 0 6px 12px; }
	.ng { margin: 0; padding: 18px 10px 6px; color: var(--text-muted); font: 400 var(--fs-2)/1.2 var(--font-ui); letter-spacing: 0; }
	.ni { display: flex; align-items: center; gap: 8px; width: 100%; min-height: 36px; padding: 5px 10px; border: 0; border-radius: var(--r-b); background: none; color: var(--text); font: 400 var(--fs-2)/1.25 var(--font-ui); text-align: start; text-decoration: none; cursor: pointer; }
	.ni:hover { background: var(--surface-1); }
	.ni.on { background: var(--surface-2); box-shadow: inset 3px 0 0 var(--accent); font-weight: 500; }
	.ni:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.t { flex: 1; min-width: 0; }
	.count { flex: none; color: var(--text-muted); font: 400 var(--fs-2)/1 var(--font-ui); font-style: normal; font-variant-numeric: tabular-nums; }
	.count.asks { min-width: 20px; padding: 3px 7px; border-radius: var(--r-pill); background: var(--accent); color: var(--accent-ink); font-weight: 600; font-size: var(--fs-1); text-align: center; }
	.count.bad { color: var(--fail-text); font-weight: 600; }
	.dot { flex: none; width: 8px; height: 8px; border-radius: 50%; background: var(--fail); }
	.fold[aria-expanded='true'] { font-weight: 500; }
	.chev { flex: none; width: 7px; height: 7px; margin: -3px 4px 0; border: solid var(--text-muted); border-width: 0 1.5px 1.5px 0; transform: rotate(45deg); }
	.fold[aria-expanded='true'] .chev { margin-top: 3px; transform: rotate(225deg); }
	.big .ni { min-height: 48px; font-size: var(--fs-3); }
	.big .ni:hover, .big .ni.on { background: var(--surface-3); }
</style>
