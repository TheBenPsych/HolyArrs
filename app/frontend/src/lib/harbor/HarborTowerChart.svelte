<!-- One Tower reading over a day, a week or a month: the line, the level it
     should stay under, and "What was going on" in plain sentences. It opens
     in place under the readings (redesign 4, batch 6; it was a drawer).
     Reads GET /harbor/tower/day. -->
<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { axisLabels, limitY, sparkPath, tileScale, type DayAnswer, type DayTile } from './tower-page.ts';

	let { tile, name, onclose }: { tile: DayTile; name: string; onclose: () => void } = $props();

	let span = $state<DayAnswer['span']>('day');
	let answer = $state<DayAnswer | null>(null);
	let failed = $state('');
	let seq = 0;

	$effect(() => {
		const n = ++seq;
		failed = '';
		api.get<DayAnswer>(`/harbor/tower/day?what=${tile}&span=${span}`).then(
			(a) => {
				if (n === seq) answer = a;
			},
			(e) => {
				if (n === seq) failed = message(e);
			}
		);
	});

	const W = 640;
	const H = 180;
	const scale = $derived(tileScale(tile));
	const path = $derived(answer ? sparkPath(answer.points, W, H, scale) : { line: '', area: '' });
	const lim = $derived(answer?.limit ? limitY(answer.points, H, answer.limit.v, scale) : null);
	const labels = $derived(answer ? axisLabels(answer.from, answer.to, answer.span) : []);
	const spanWord = $derived(span === 'day' ? 'the last 24 hours' : span === 'week' ? 'the last 7 days' : 'the last 30 days');
	const nowLine = $derived(answer?.now ? `Now ${answer.now}${answer.peak && answer.peak !== answer.now ? `, highest ${answer.peak} at ${answer.peak_at}` : ''}` : '');
</script>

<div class="day" role="region" aria-label="{name}, {spanWord}" data-testid="tower-day">
	<div class="top">
		<div class="t"><h2>{answer?.title || name}, {spanWord}</h2>{#if nowLine}<p>{nowLine}</p>{/if}</div>
		<div class="hb-seg" role="group" aria-label="How far back">
			{#each [['day', 'Day'], ['week', 'Week'], ['month', 'Month']] as [v, l] (v)}
				<button type="button" aria-pressed={span === v} onclick={() => (span = v as typeof span)}>{l}</button>
			{/each}
		</div>
		<button type="button" class="hb-ib" aria-label="Close" onclick={onclose}><Icon name="x" size={18} /></button>
	</div>
	{#if failed}
		<p class="hb-empty">Harbor could not read {spanWord}: {failed}</p>
	{:else if !answer}
		<div class="wait" aria-busy="true"></div>
	{:else if !path.line}
		<p class="hb-empty"><b>Nothing noted for {spanWord} yet</b>{tile === 'watching' || tile === 'space' ? 'Harbor writes this down every 5 minutes from now on.' : "Tower's readings are not shared with Harbor yet."}</p>
	{:else}
		<div class="two" class:alone={!answer.notes.length}>
			<div class="plot">
				<div class="box">
					<svg viewBox="0 0 {W} {H}" preserveAspectRatio="none" role="img" aria-label="{answer.title} over {spanWord}">
						<path d={path.area} class="ar" />
						<path d={path.line} class="ln" vector-effect="non-scaling-stroke" />
						{#if lim != null}<line x1="0" x2={W} y1={lim} y2={lim} class="lim" vector-effect="non-scaling-stroke" />{/if}
					</svg>
					{#if lim != null && answer.limit}<p class="limw" style:top="{(lim / H) * 100}%">{answer.limit.words}</p>{/if}
				</div>
				<div class="axis">{#each labels as l, i (i)}<span>{l}</span>{/each}</div>
			</div>
			{#if answer.notes.length}
				<div class="on">
					<h3>What was going on</h3>
					<ul>{#each answer.notes as n, i (i)}<li><i class="tw-dot {n.tone}"></i>{n.text}</li>{/each}</ul>
				</div>
			{/if}
		</div>
	{/if}
</div>

<style>
	.day { min-width: 0; padding: 18px 20px 20px; font-family: var(--font-ui); }
	.top { display: flex; align-items: center; gap: 10px; margin-bottom: 16px; }
	.t { flex: 1; min-width: 0; }
	h2 { margin: 0; font: 500 var(--fs-4)/1.3 var(--font-ui); }
	.t p { margin: 2px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.two { display: grid; grid-template-columns: minmax(0, 1.9fr) minmax(0, 1fr); gap: 32px; }
	.two.alone { grid-template-columns: minmax(0, 1fr); }
	.box { position: relative; }
	svg { display: block; width: 100%; height: 180px; }
	.ar { fill: var(--accent-soft); }
	.ln { fill: none; stroke: var(--accent); stroke-width: 2; stroke-linejoin: round; }
	.lim { stroke: var(--fail); stroke-dasharray: 5 5; stroke-width: 1.5; }
	.limw { position: absolute; inset-inline-end: 0; margin: 0; transform: translateY(-120%); color: var(--fail-text); font: 400 var(--fs-2)/1.2 var(--font-ui); pointer-events: none; }
	.axis { display: flex; justify-content: space-between; margin-top: 8px; color: var(--text-muted); font: 400 var(--fs-2)/1.2 var(--font-ui); }
	h3 { margin: 0 0 10px; font: 500 var(--fs-3)/1.3 var(--font-ui); }
	ul { display: grid; gap: 9px; margin: 0; padding: 0; list-style: none; font: 400 var(--fs-2)/1.45 var(--font-ui); }
	li { display: flex; align-items: baseline; gap: 10px; }
	.wait { height: 208px; border-radius: var(--r-b); background: var(--surface-2); }
	@media (max-width: 900px) { .two { grid-template-columns: minmax(0, 1fr); gap: 20px; } }
	@media (max-width: 767px) {
		.day { padding: 14px 16px 18px; }
		.top { flex-wrap: wrap; }
		.top .hb-seg { order: 3; flex: 1 1 100%; }
		svg { height: 140px; }
	}
</style>
