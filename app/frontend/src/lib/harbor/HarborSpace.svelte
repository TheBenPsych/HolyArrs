<!-- Space by kind: a bar for each kind of title, biggest first. Used at the top
     of Library numbers. Each line opens that kind with the biggest first. -->
<script lang="ts">
	import { to } from '#lib/core/paths.ts';
	import type { TitleView } from '#lib/core/types.ts';
	import { KIND_NAME, spaceByKind } from './library.ts';
	import { gb } from './shelves.ts';

	let { titles }: { titles: TitleView[] } = $props();
	const space = $derived(spaceByKind(titles));
	const all = $derived(space.reduce((n, s) => n + s.bytes, 0));
</script>

{#if space.length}
	<section class="hb-deck" aria-labelledby="h-space" data-testid="harbor-space">
		<div class="hb-dh"><h2 id="h-space">Space by kind</h2></div>
		{#each space as s (s.id)}
			<a href={to(`/library?kind=${s.id}&order=size`)}><span>{KIND_NAME[s.id]}</span><i><u style:--w="{Math.max(0.6, (s.bytes / all) * 100)}%"></u></i><b>{gb(s.bytes)}</b></a>
		{/each}
	</section>
{/if}

<style>
	a { display: grid; grid-template-columns: 110px minmax(0, 1fr) 76px; align-items: center; gap: 16px; min-height: 40px; border-radius: var(--r-s); color: var(--text); font: 400 var(--fs-3)/1.2 var(--font-ui); text-decoration: none; }
	a + a { border-top: 1px solid var(--line); }
	a:hover span { text-decoration: underline; text-underline-offset: 3px; }
	a:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	i { height: 8px; border-radius: var(--r-s); background: var(--surface-3); overflow: hidden; }
	u { display: block; width: var(--w); height: 100%; border-radius: inherit; background: var(--ok); }
	b { color: var(--text-muted); font-weight: 400; text-align: end; font-variant-numeric: tabular-nums; }
	@media (max-width: 767px) { a { grid-template-columns: 70px minmax(0, 1fr) 68px; gap: 12px; min-height: 44px; } }
</style>
