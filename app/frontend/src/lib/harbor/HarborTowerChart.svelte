<!-- The last 24 hours of one Tower tile (redesign 3, part 5): a drawer from
     the right with the chart, Day / Week / Month, and "What was going on" in
     plain sentences. Reads GET /harbor/tower/day. -->
<script lang="ts">
	import Icon, { type IconName } from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { TILE_ICONS } from './home.ts';
	import { axisLabels, limitY, sparkPath, tileScale, type DayAnswer, type DayTile } from './tower-page.ts';

	let { tile, onclose }: { tile: DayTile; onclose: () => void } = $props();

	let span = $state<'day' | 'week' | 'month'>('day');
	let answer = $state<DayAnswer | null>(null);
	let failed = $state('');
	let seq = 0;

	$effect(() => {
		const k = tile;
		const s = span;
		const n = ++seq;
		failed = '';
		api.get<DayAnswer>(`/harbor/tower/day?what=${k}&span=${s}`).then(
			(a) => {
				if (n === seq) answer = a;
			},
			(e) => {
				if (n === seq) failed = message(e);
			}
		);
	});

	const W = 640;
	const H = 230;
	const scale = $derived(tileScale(tile));
	const path = $derived(answer ? sparkPath(answer.points, W, H, scale) : { line: '', area: '' });
	const lim = $derived(answer?.limit ? limitY(answer.points, H, answer.limit.v, scale) : null);
	const labels = $derived(answer ? axisLabels(answer.from, answer.to, answer.span) : []);
	const spanWord = $derived(span === 'day' ? 'last 24 hours' : span === 'week' ? 'last 7 days' : 'last 30 days');
	const title = $derived(`${answer?.title ?? ''}, ${spanWord}`);
	const hot = $derived(tile === 'cpu' || tile === 'arc' ? 'var(--wait)' : 'var(--accent)');
	const empty = $derived(answer != null && !path.line);
	let panel = $state<HTMLElement>();
	$effect(() => {
		panel?.focus();
	});
</script>

<svelte:window onkeydown={(e) => { if (e.key === 'Escape') onclose(); }} />

<button type="button" class="shade" aria-label="Close" onclick={onclose}></button>
<div class="drawer" role="dialog" aria-modal="true" aria-label={title} tabindex="-1" bind:this={panel} data-testid="tower-day">
	<div class="dh">
		<span class="hic"><Icon name={(TILE_ICONS[tile] ?? 'gauge') as IconName} size={17} /></span>
		<div class="grow">
			<h2>{title}</h2>
			{#if answer?.now}<p class="muted">Now {answer.now}{#if answer.peak && answer.peak !== answer.now} · highest {answer.peak} at {answer.peak_at}{/if}</p>{/if}
		</div>
		<button type="button" class="x" aria-label="Close" onclick={onclose}><Icon name="x" size={18} /></button>
	</div>
	<div class="body">
		{#if failed}
			<p class="muted">Could not read the {spanWord}: {failed}</p>
		{:else if !answer}
			<div class="skeleton" aria-busy="true"></div>
		{:else if empty}
			<p class="muted empty">Nothing noted for the {spanWord} yet. {tile === 'watching' || tile === 'space' ? 'Harbor notes this every 5 minutes from now on.' : "Tower's health readings are not shared with Harbor yet."}</p>
		{:else}
			<svg viewBox="0 0 {W} {H}" preserveAspectRatio="none" class="chart" role="img" aria-label="{answer.title} over the {spanWord}">
				<path d={path.area} fill="color-mix(in srgb, {hot} 14%, transparent)" />
				<path d={path.line} fill="none" stroke={hot} stroke-width="2.5" vector-effect="non-scaling-stroke" stroke-linejoin="round" />
				{#if lim != null}<line x1="0" x2={W} y1={lim} y2={lim} class="lim" vector-effect="non-scaling-stroke" />{/if}
			</svg>
			{#if lim != null && answer.limit}<p class="limw" style:top="{(lim / H) * 100}%">{answer.limit.words}</p>{/if}
			<div class="axis">{#each labels as l, i (i)}<span>{l}</span>{/each}</div>
		{/if}
		<div class="seg" role="radiogroup" aria-label="How far back">
			{#each [['day', 'Day'], ['week', 'Week'], ['month', 'Month']] as [v, l] (v)}
				<button type="button" role="radio" aria-checked={span === v} class:on={span === v} onclick={() => (span = v as typeof span)}>{l}</button>
			{/each}
		</div>
		{#if answer?.notes.length}
			<h3>What was going on</h3>
			<ul class="notes">
				{#each answer.notes as n, i (i)}<li><i class="dot {n.tone}"></i>{n.text}</li>{/each}
			</ul>
		{/if}
	</div>
</div>

<style>
	.shade { position: fixed; inset: 0; z-index: 60; background: var(--scrim); border: 0; }
	.drawer { position: fixed; inset-block: 0; inset-inline-end: 0; z-index: 61; width: min(700px, 100vw); display: flex; flex-direction: column; background: var(--surface-1); border-inline-start: 1px solid var(--line-strong); box-shadow: var(--shadow-lift); outline: none; }
	.dh { display: flex; align-items: center; gap: 14px; padding: 20px 22px; border-bottom: 1px solid var(--line); }
	.dh h2 { margin: 0; font: 600 var(--fs-4)/1.25 var(--font-ui); }
	.dh p { margin: 4px 0 0; font-size: var(--fs-2); }
	.grow { flex: 1; min-width: 0; }
	.muted { color: var(--text-muted); }
	.hic { width: 34px; height: 34px; border-radius: var(--r-b); display: grid; place-items: center; flex: none; background: color-mix(in srgb, var(--ok) 18%, transparent); color: var(--ok); }
	.x { width: 36px; height: 36px; display: grid; place-items: center; border-radius: var(--r-b); border: 0; background: none; color: var(--text-muted); cursor: pointer; }
	.x:hover { background: var(--surface-2); color: var(--text); }
	.body { position: relative; flex: 1; overflow-y: auto; padding: 22px; display: flex; flex-direction: column; gap: 12px; }
	.chart { width: 100%; height: 230px; display: block; }
	.lim { stroke: var(--fail); stroke-dasharray: 6 5; stroke-width: 1.5; }
	.limw { position: absolute; right: 22px; margin: 2px 0 0; transform: translateY(calc(22px - 100%)); color: var(--fail); font-size: var(--fs-2); pointer-events: none; }
	.axis { display: flex; justify-content: space-between; color: var(--text-muted); font-size: var(--fs-2); }
	.seg { display: inline-flex; align-self: flex-start; gap: 2px; padding: 3px; margin-top: 10px; border: 1px solid var(--line-strong); border-radius: var(--r-b); }
	.seg button { height: 34px; padding: 0 16px; border: 0; border-radius: var(--r-s); background: none; color: var(--text-muted); font: 500 var(--fs-2)/1 var(--font-ui); cursor: pointer; }
	.seg button.on { background: var(--surface-3); color: var(--text); }
	.seg button:focus-visible, .x:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	h3 { margin: 18px 0 0; font: 600 var(--fs-1)/1 var(--font-ui); letter-spacing: 0.1em; text-transform: uppercase; color: var(--text-faint); }
	.notes { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 12px; font-size: var(--fs-3); }
	.notes li { display: flex; align-items: baseline; gap: 12px; }
	.dot { flex: none; width: 8px; height: 8px; border-radius: 50%; background: var(--ok); transform: translateY(-1px); }
	.dot.amber { background: var(--wait); }
	.dot.red { background: var(--fail); }
	.skeleton { height: 230px; border-radius: var(--r-b); background: var(--surface-2); }
	.empty { padding: 40px 0; text-align: center; }
	@media (max-width: 599px) {
		.dh { padding: 16px; }
		.body { padding: 16px; }
		.chart { height: 180px; }
		.limw { right: 16px; }
	}
</style>
