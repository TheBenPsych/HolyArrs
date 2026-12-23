<!-- The top every page about one thing starts with (redesign 4, batches 4 and
     5): a movie, a show, an artist, an album, a book, a manga series. The
     cover fills with colour as far as it is here. Beside it: the name, one
     line of facts, one sentence on where it stands, and one row of buttons
     with the thing to do next first. The page's tabs follow right under it. -->
<script lang="ts">
	// The rest of these pages' look; a page outside lib/harbor may only import index.ts, so it comes along with the top.
	import './harbor-title.css';
	import './harbor-music.css';
	import { untrack, type Snippet } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import HarborTide from './HarborTide.svelte';
	import { pageHead } from './page-head.svelte.ts';
	import type { RowId } from './places.ts';

	let {
		name,
		row,
		crumbs = [],
		cover,
		tide = { p: null, dim: false, still: true },
		square = false,
		art = '',
		line = '',
		status = '',
		tagline = '',
		under,
		sentence = '',
		tone = 'quiet',
		facts = [],
		small,
		byline,
		actions,
		note = '',
		testid,
		onbroken
	}: {
		name: string;
		/** The side-menu row this page belongs to. */
		row: RowId;
		/** The pages above this one, the furthest first. */
		crumbs?: { href: string; label: string }[];
		cover?: string;
		tide?: { p: number | null; dim: boolean; still: boolean };
		/** Album and artist covers. */
		square?: boolean;
		/** A wide picture that lies faintly behind. */
		art?: string;
		line?: string;
		status?: string;
		tagline?: string;
		/** Under the line of facts: scores, the artist of an album. */
		under?: Snippet;
		sentence?: string;
		tone?: string;
		/** Short facts side by side, each with its name over it. One can be pressed. */
		facts?: { label: string; value: string; onclick?: () => void }[];
		/** Smaller facts under the sentence. */
		small?: Snippet;
		byline?: Snippet;
		actions?: Snippet;
		/** One quiet line under the buttons. */
		note?: string;
		testid?: string;
		/** The cover would not load. */
		onbroken?: () => void;
	} = $props();

	// The menu lights the page this one belongs to, and the thin bar on top leaves the way back to this page.
	$effect(() => {
		const r = row;
		untrack(() => (pageHead.own = r));
		return () => untrack(() => (pageHead.own = null));
	});
</script>

<section class="tt" class:square data-testid={testid}>
	{#if art}<div class="art" aria-hidden="true"><img src={art} alt="" decoding="async" fetchpriority="high" /></div>{/if}

	<nav class="crumbs" aria-label="Where you are">
		<button type="button" class="hb-ib" aria-label="Back" title="Back" onclick={() => window.history.back()}><Icon name="chevronLeft" size={20} /></button>
		{#each crumbs as c, i (c.href)}{#if i}<span aria-hidden="true">/</span>{/if}<a href={c.href}>{c.label}</a>{/each}
	</nav>

	<div class="cover"><HarborTide src={cover} {name} progress={tide.p} dim={tide.dim} still={tide.still} {square} width={190} {onbroken} /></div>
	<div class="who">
		<h1 dir="auto">{name}</h1>
		{#if line || status}<p class="line">{line}{#if status}<span class="st">{status}</span>{/if}</p>{/if}
		{#if tagline}<p class="tag" dir="auto">{tagline}</p>{/if}
		{#if under}{@render under()}{/if}
	</div>
	<div class="now">
		{#if sentence}<p class="say tone-{tone}" data-testid="harbor-title-say">{sentence}</p>{/if}
		{#if facts.length}<dl class="tfacts" data-testid="harbor-title-facts">{#each facts as f (f.label)}<div><dt>{f.label}</dt><dd>{#if f.onclick}<button type="button" onclick={f.onclick}>{f.value}</button>{:else}{f.value}{/if}</dd></div>{/each}</dl>{/if}
		{#if small}<p class="small">{@render small()}</p>{/if}
		{#if byline}<div class="by">{@render byline()}</div>{/if}
		{#if actions}<div class="does">{@render actions()}</div>{/if}
		{#if note}<p class="small">{note}</p>{/if}
	</div>
</section>

<style>
	.tt { position: relative; isolation: isolate; display: grid; grid-template-columns: 190px minmax(0, 1fr); grid-template-rows: auto auto 1fr; gap: 14px 28px; min-width: 0; font-family: var(--font-ui); }
	/* The wide picture lies faintly behind, and is gone before the tabs. */
	.art { position: absolute; z-index: -1; inset: -24px calc(-1 * var(--gutter, 28px)) -30px; overflow: hidden; opacity: 0.3; pointer-events: none; mask-image: linear-gradient(to left, black, transparent 78%), linear-gradient(to top, transparent, black 60%); mask-composite: intersect; }
	.art img { width: 100%; height: 100%; object-fit: cover; object-position: center 25%; }
	.crumbs { grid-column: 1 / -1; display: flex; align-items: center; gap: 8px; margin-inline-start: -11px; color: var(--text-muted); font: 400 var(--fs-2)/1.2 var(--font-ui); }
	.crumbs a { color: inherit; text-decoration: none; }
	.crumbs a:hover { color: var(--text); text-decoration: underline; text-underline-offset: 3px; }
	.cover { grid-row: 2 / 4; }
	.who { align-self: start; min-width: 0; padding-top: 4px; }
	h1 { margin: 0; color: var(--text); font: 500 var(--fs-6)/1.12 var(--font-ui); letter-spacing: -0.015em; overflow-wrap: anywhere; text-wrap: balance; }
	.line { margin: 8px 0 0; color: var(--text-muted); font: 400 var(--fs-3)/1.4 var(--font-ui); }
	.line :global(a) { color: var(--text); }
	.st { margin-inline-start: 10px; color: var(--accent-text); }
	.tag { margin: 4px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.now { align-self: start; min-width: 0; }
	.tfacts { display: flex; flex-wrap: wrap; gap: 12px 32px; margin: 16px 0 0; }
	dt { color: var(--text-muted); font: 400 var(--fs-2)/1.35 var(--font-ui); }
	dd { margin: 2px 0 0; color: var(--text); font: 500 var(--fs-3)/1.35 var(--font-ui); }
	dd button { padding: 0; border: 0; border-bottom: 1px solid var(--line-strong); border-radius: 0; background: none; color: inherit; font: inherit; cursor: pointer; }
	dd button:hover { border-color: currentColor; }
	.say { max-width: 60ch; margin: 0; color: var(--text); font: 400 var(--fs-4)/1.4 var(--font-ui); text-wrap: pretty; }
	.tone-bad { color: var(--fail-text); }
	.small { margin: 4px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.5 var(--font-ui); }
	.small :global(button) { padding: 0; border: 0; border-bottom: 1px solid var(--line-strong); border-radius: 0; background: none; color: inherit; font: inherit; cursor: pointer; }
	.small :global(button:hover) { color: var(--text); border-color: currentColor; }
	.by { margin-top: 8px; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.by:not(:has(:global(*))) { display: none; }
	.does { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; margin-top: 18px; }
	.does:not(:has(:global(*))) { display: none; }
	.does > :global(.hb-btn) { min-height: 44px; }
	.does > :global(.hb-btn:not(.y)) { background: var(--surface-2); }
	.does > :global(.hb-btn:not(.y):hover:not(:disabled)) { background: var(--surface-3); }
	.does :global(.got) { display: inline-flex; align-items: center; gap: 8px; padding-inline-end: 8px; color: var(--accent-text); font: 500 var(--fs-2)/1.1 var(--font-ui); }
	/* HolyArrs's own buttons in this row (Follow, More, Request) take the same shape. */
	.does :global(:is(.ui-act, .ui-actmenu .ui-pop > .trigger)) { height: 44px; border: 0; border-radius: var(--r-b); background: var(--surface-2); color: var(--text); box-shadow: none; backdrop-filter: none; font: 500 var(--fs-2)/1.1 var(--font-ui); }
	.does :global(:is(.ui-act, .ui-actmenu .ui-pop > .trigger):hover), .does :global(.ui-act.round[aria-pressed='true']:hover) { background: var(--surface-3); color: var(--text); }
	.does :global(.ui-act.primary) { background: var(--accent-fill); color: var(--accent-ink); }
	.does :global(.ui-act.round[aria-pressed='true']), .does :global(.ui-actmenu .ui-pop > .trigger[aria-expanded='true']) { background: var(--accent-soft); color: var(--accent-text); }
	.does :global(:is(.ui-act, .ui-actmenu .ui-pop > .trigger):focus-visible), .small :global(button:focus-visible), dd button:focus-visible, .crumbs a:focus-visible { outline: none; box-shadow: var(--focus-ring); }

	@media (min-width: 768px) and (max-width: 940px) { .tt { column-gap: 22px; } .does { gap: 6px; } .does > :global(.hb-btn) { padding-inline: 13px; } }
	@media (max-width: 767px) {
		.tt { grid-template-columns: 112px minmax(0, 1fr); grid-template-rows: none; gap: 12px 16px; }
		.art { inset-block-start: -16px; }
		.cover { grid-row: auto; }
		.who { align-self: end; padding: 0; }
		.square .who { align-self: center; }
		h1 { font-size: var(--fs-5); }
		.line { margin-top: 5px; font-size: var(--fs-2); }
		.tag { display: none; }
		.now { grid-column: 1 / -1; }
		.say { font-size: var(--fs-3); }
		.tfacts { gap: 10px 24px; margin-top: 12px; }
		dd { font-size: var(--fs-2); }
		.does { margin-top: 14px; }
		.does > :global(.hb-btn) { flex: 1 1 40%; }
		.does > :global(.hb-btn.y) { flex-basis: 100%; }
		.does > :global(.hb-btn.y:not(:has(~ .hb-btn))) { flex-basis: 50%; }
	}
</style>
