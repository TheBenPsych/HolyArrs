<!-- Tower's drives, one line each: how full it is as a bar, and its size and
     heat. The bar is sage while the drive is fine and coral when it is almost
     full or in trouble. Parity holds no files, so it has no bar. -->
<script lang="ts">
	import { driveSize, tankNote, type DriveView } from './tower-page.ts';

	let { drives }: { drives: DriveView[] } = $props();
	const holds = (d: DriveView) => d.kind !== 'parity' && d.used_pct >= 0;
	const tone = (d: DriveView) => (d.tone === 'red' || d.tone === 'amber' || (holds(d) && d.used_pct >= 90) ? 'bad' : '');
	const facts = (d: DriveView) => [driveSize(d.size), d.temp != null ? `${d.temp}°C` : d.asleep ? 'asleep' : ''].filter(Boolean).join(', ');
</script>

<ul>
	{#each drives as d (d.name)}
		<li class={tone(d)} title={d.note || undefined}>
			<div class="n"><b>{d.label}</b><small>{facts(d)}</small></div>
			{#if holds(d)}<span class="tw-bar"><i class={tone(d)} style:width="{Math.max(2, d.used_pct)}%"></i></span>{:else}<span></span>{/if}
			<div class="v">{#if holds(d)}{d.used_pct}% full{/if}{#if tankNote(d) && tankNote(d) !== 'Almost full'}<small>{tankNote(d)}</small>{/if}</div>
		</li>
	{/each}
</ul>

<style>
	ul { margin: 0; padding: 0; list-style: none; }
	li { display: grid; grid-template-columns: 112px minmax(40px, 1fr) minmax(74px, auto); align-items: center; gap: 14px; min-height: 52px; padding: 7px 0; color: var(--text); font: 400 var(--fs-2)/1.35 var(--font-ui); }
	li + li { border-top: 1px solid var(--line); }
	.n b { display: block; font: 500 var(--fs-3)/1.3 var(--font-ui); overflow-wrap: anywhere; }
	small { display: block; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.v { max-width: 150px; text-align: end; font-variant-numeric: tabular-nums; }
	.bad .v, .bad .v small { color: var(--fail-text); }
</style>
