<!-- The phone's More menu: the three places the bar has no room for as big
     tiles, then every page of every place, folded by place. -->
<script lang="ts">
	import Icon, { type IconName } from '#lib/ui/Icon.svelte';
	import HarborPlacePages from './HarborPlacePages.svelte';
	import { onBar, pagesOf, type Place } from './places.ts';

	let {
		places,
		pageId,
		link,
		onpick
	}: {
		places: Place[];
		pageId: string | null;
		link: (href: string) => string;
		onpick?: () => void;
	} = $props();

	const tiles = $derived(places.filter((p) => !onBar(p.id)));
	const lists = $derived(places.filter((p) => pagesOf([p]).length > 1));
	let open = $state<string | null>(null);
</script>

<div class="harbor-more" data-testid="harbor-more">
	<div class="tiles">
		{#each tiles as p (p.id)}
			<a href={link(pagesOf([p])[0].href)} onclick={() => onpick?.()} data-testid="more-{p.id}">
				<Icon name={p.icon as IconName} size={24} />{p.name}
				{#if p.asks}<em>{p.asks}<span class="sr-only"> waiting for an answer</span></em>{:else if p.bad}<i><span class="sr-only">, needs a look</span></i>{/if}
			</a>
		{/each}
	</div>
	<h3>Every page</h3>
	<div class="folds">
		{#each lists as p (p.id)}
			<button type="button" aria-expanded={open === p.id} onclick={() => (open = open === p.id ? null : p.id)}><Icon name={p.icon as IconName} size={20} /><span>{p.name}</span><Icon name={open === p.id ? 'chevronUp' : 'chevronDown'} size={18} /></button>
			{#if open === p.id}<div class="in"><HarborPlacePages place={p} here={pageId} {link} big {onpick} /></div>{/if}
		{/each}
	</div>
</div>

<style>
	.harbor-more { display: flex; flex-direction: column; gap: 14px; }
	.tiles { display: grid; grid-template-columns: repeat(auto-fit, minmax(96px, 1fr)); gap: 10px; }
	.tiles a { position: relative; display: grid; justify-items: center; align-content: center; gap: 7px; height: 84px; border-radius: var(--r-c); background: var(--surface-2); color: var(--text); font: 500 var(--fs-2)/1.2 var(--font-ui); text-decoration: none; }
	em { position: absolute; top: 10px; right: 14px; min-width: 20px; padding: 0 6px; border-radius: var(--r-pill); background: var(--accent); color: var(--accent-ink); font: 600 var(--fs-1)/1.67 var(--font-ui); font-style: normal; text-align: center; }
	i { position: absolute; top: 14px; right: 18px; width: 9px; height: 9px; border-radius: 50%; background: var(--fail); }
	h3 { margin: 6px 2px 0; color: var(--text-muted); font: 400 var(--fs-2)/1.2 var(--font-ui); }
	.folds { border-radius: var(--r-c); background: var(--surface-2); overflow: hidden; }
	.folds > button { display: flex; align-items: center; gap: 14px; width: 100%; min-height: 52px; padding: 0 14px; border: 0; background: none; color: var(--text); font: 500 var(--fs-3)/1.2 var(--font-ui); text-align: start; cursor: pointer; }
	.folds > button span { flex: 1; }
	.folds > * + button { border-top: 1px solid var(--line); }
	.in { padding: 0 8px 10px 38px; }
	:is(.tiles a, .folds > button):focus-visible { outline: none; box-shadow: inset var(--focus-ring); }
</style>
