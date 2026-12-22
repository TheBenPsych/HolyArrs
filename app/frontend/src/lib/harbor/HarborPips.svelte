<!-- A season at a glance (redesign 4, batch 4): one small block per episode.
     Filled is here, pulsing is on its way, hollow is missing, faint is not
     out yet. A long season (more than 30) is drawn as one line in the same
     parts, so the row never grows. -->
<script lang="ts">
	import type { SeasonSummary } from '#lib/core/types.ts';
	import { pipRuns } from './title.ts';

	let { season }: { season: SeasonSummary } = $props();

	const runs = $derived(pipRuns(season));
	const total = $derived(runs.reduce((n, r) => n + r.n, 0));
	const words = $derived(runs.map((r) => `${r.n} ${r.words}`).join(', '));
</script>

{#if total}
	<span class="pips" class:long={total > 30} style:--n={total} role="img" aria-label={words} title={words}>
		{#each runs as r (r.state)}
			{#if total > 30}<i class={r.state} style:flex-grow={r.n}></i>{:else}{#each { length: r.n } as _, i (i)}<i class={r.state}></i>{/each}{/if}
		{/each}
	</span>
{/if}

<style>
	.pips { flex: 0 1 auto; display: flex; gap: 2px; width: calc(var(--n) * 9px); min-width: 0; max-width: 220px; height: 12px; }
	.pips.long { width: 220px; height: 8px; }
	i { flex: 1 1 0; min-width: 2px; border-radius: calc(var(--r-s) / 3); background: var(--surface-3); }
	.here { background: var(--accent); }
	.coming { background: var(--accent); animation: breathe calc(var(--speed-slow) * 7) ease-in-out infinite alternate; }
	.missing { background: none; box-shadow: inset 0 0 0 1.5px var(--wait); }
	@keyframes breathe { from { opacity: 0.35; } to { opacity: 0.8; } }
	@media (max-width: 600px) { .pips { max-width: 84px; gap: 1px; } .pips.long { width: 84px; } }
	@media (prefers-reduced-motion: reduce) { .coming { animation: none; opacity: 0.55; } }
</style>
