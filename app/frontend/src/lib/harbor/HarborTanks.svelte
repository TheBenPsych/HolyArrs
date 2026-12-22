<!-- Tower's drives as tanks (redesign 4, batch 6): the water stands as high as
     the drive is full, teal while it is fine, amber when it runs out of room,
     coral when the drive itself is in trouble. Parity holds no files, so its
     tank has no water. -->
<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';
	import { driveSize, tankNote, type DriveView } from './tower-page.ts';

	let { drives }: { drives: DriveView[] } = $props();
	const holds = (d: DriveView) => d.kind !== 'parity' && d.used_pct >= 0;
	const tone = (d: DriveView) => (d.tone === 'red' ? 'bad' : d.tone === 'amber' || (holds(d) && d.used_pct >= 90) ? 'wait' : 'fine');
</script>

<ul class="tanks">
	{#each drives as d (d.name)}
		<li class={tone(d)} title={d.note || undefined}>
			<div class="tank" class:dry={!holds(d)}>
				{#if holds(d)}<i style:height="{Math.max(3, d.used_pct)}%"></i><b>{d.used_pct}%</b>{:else}<Icon name="shield" size={24} />{/if}
			</div>
			<span class="n">{d.label}</span>
			<small>{driveSize(d.size)}{d.temp != null ? `, ${d.temp}°C` : d.asleep ? ', asleep' : ''}</small>
			{#if tankNote(d)}<small class="note">{tankNote(d)}</small>{/if}
		</li>
	{/each}
</ul>

<style>
	.tanks { display: grid; grid-template-columns: repeat(auto-fit, minmax(104px, 1fr)); gap: 20px 14px; margin: 0; padding: 0; list-style: none; }
	li { --water: var(--accent-soft); --top: var(--accent); min-width: 0; max-width: 220px; color: var(--text); font: 400 var(--fs-3)/1.3 var(--font-ui); }
	li.wait { --water: var(--wait-soft); --top: var(--wait); }
	li.bad { --water: var(--fail-soft); --top: var(--fail); }
	.tank { position: relative; display: grid; place-items: center; height: 128px; margin-bottom: 10px; border-radius: var(--r-b); overflow: hidden; background: var(--surface-2); color: var(--text-muted); }
	.tank i { position: absolute; inset: auto 0 0; background: var(--water); border-top: 2px solid var(--top); }
	.tank b { position: absolute; inset-inline-start: 12px; bottom: 9px; color: var(--text); font: 500 var(--fs-4)/1.1 var(--font-ui); font-variant-numeric: tabular-nums; }
	.n { display: block; font-weight: 500; overflow-wrap: anywhere; }
	small { display: block; margin-top: 1px; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.wait .note { color: var(--wait-text); }
	.bad .note { color: var(--fail-text); }
	@media (max-width: 767px) {
		.tanks { grid-template-columns: repeat(auto-fill, minmax(92px, 1fr)); gap: 18px 10px; }
		.tank { height: 96px; }
	}
</style>
