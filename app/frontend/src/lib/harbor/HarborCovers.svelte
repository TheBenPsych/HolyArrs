<!-- A line of covers on Discover (redesign 4, batch 2, Ben 2026-12-21): one row
     that scrolls sideways, or a wrapping grid for search results. A cover fills
     with colour while it downloads, and the words under it say where it is.
     Pressing one opens it right under its own line; with a mouse, a small plus
     gets it straight away with the usual choices. -->
<script lang="ts">
	import { tick } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import HarborTide from './HarborTide.svelte';
	import HarborTitleOpen from './HarborTitleOpen.svelte';
	import { rowEnd, tabOfCover, type Cover, type State } from './finding.ts';
	import { kindLook } from './discover.ts';
	import type { Getting } from './getting.svelte.ts';

	let {
		covers,
		open = $bindable(''),
		id,
		wrap = false,
		kinds = false,
		phone,
		now,
		label,
		stateOf,
		over,
		getting,
		onanswer
	}: {
		covers: Cover[];
		/** The open cover on the whole page, as "row id + cover key". */
		open?: string;
		id: string;
		wrap?: boolean;
		/** Says Movie or Show under each cover (a row that mixes them). */
		kinds?: boolean;
		phone: boolean;
		now: Date;
		label: string;
		stateOf: (c: Cover) => State;
		/** Words over a cover (the day it comes out). */
		over?: (c: Cover) => string;
		getting: Getting;
		onanswer: (askId: number, yes: boolean) => void;
	} = $props();

	let box = $state<HTMLElement>();
	let columns = $state(6);
	const at = $derived(covers.findIndex((c) => open === `${id} ${c.key}`));
	const chosen = $derived(at >= 0 ? covers[at] : undefined);
	const cut = $derived(wrap && !phone && at >= 0 ? rowEnd(at, columns, covers.length) : covers.length);

	$effect(() => {
		if (!box || !wrap) return;
		const el = box;
		const read = () => (columns = Math.max(1, getComputedStyle(el).gridTemplateColumns.split(' ').length));
		read();
		const seen = new ResizeObserver(read);
		seen.observe(el);
		return () => seen.disconnect();
	});

	function press(c: Cover) {
		const mine = `${id} ${c.key}`;
		open = open === mine ? '' : mine;
	}
	async function shut() {
		const el = box?.querySelector<HTMLElement>('[aria-expanded="true"]');
		open = '';
		await tick();
		el?.focus({ preventScroll: true });
	}
	/** An opened title comes fully into view, without moving more than it has to. */
	/** Scrolls just enough for the whole opened title, its buttons too, also when its words arrive a moment later. */
	function show(el: HTMLElement) {
		const calm = matchMedia('(prefers-reduced-motion: reduce)').matches;
		const seen = new ResizeObserver(() => el.scrollIntoView({ block: el.offsetHeight < innerHeight ? 'nearest' : 'start', behavior: calm ? 'auto' : 'smooth' }));
		seen.observe(el);
		const stop = () => seen.disconnect();
		const t = setTimeout(stop, 1500);
		return () => { clearTimeout(t); stop(); };
	}
	const under = (c: Cover) => [c.year, kinds || c.anime ? kindLook(tabOfCover(c)).one : ''].filter(Boolean).join(', ');
</script>

<svelte:window onkeydown={(e) => { if (e.key === 'Escape' && chosen && !phone && !e.defaultPrevented) { e.preventDefault(); void shut(); } }} />

{#snippet one(c: Cover)}
	{@const s = stateOf(c)}
	{@const on = open === `${id} ${c.key}`}
	<div class="cv" class:on class:disc={c.kind === 'artist'} class:dated={!!over}>
		{#if over}<span class="when">{over(c)}</span>{/if}
		<button type="button" class="c" aria-expanded={on} onclick={() => press(c)}>
			<span class="pic">
				<HarborTide src={c.art} name={c.name} progress={s.at === 'coming' ? (s.progress ?? 0) : null} dim={s.at === 'looking' || s.at === 'trouble'} width={172} />
			</span>
			<b>{c.name}</b>
			<small class:glad={s.at === 'here' || s.at === 'coming' || s.at === 'looking'} class:wait={s.at === 'asked' || s.at === 'trouble'}>{s.words || under(c)}</small>
		</button>
		{#if s.at === 'new' && getting.mayGet}<button type="button" class="plus" onclick={() => void getting.get(c)} aria-label="{getting.manager ? 'Get' : 'Ask for'} {c.name} now" title="{getting.manager ? 'Get it' : 'Ask for it'} now, with the usual choices"><Icon name="plus" size={20} /></button>{/if}
	</div>
{/snippet}
{#snippet opened(c: Cover)}
	{#key c.key}
		<div class="spot" {@attach show}><HarborTitleOpen cover={c} state={stateOf(c)} {getting} {now} sheet={phone} onclose={() => void shut()} {onanswer} /></div>
	{/key}
{/snippet}

<!-- A row scrolls sideways, so the keyboard has to reach it. -->
<div class="covers" class:shelf={!wrap} class:grid={wrap} bind:this={box} role="group" aria-label={label}>
	{#each covers.slice(0, cut) as c (c.key)}{@render one(c)}{/each}
	{#if wrap && chosen}{@render opened(chosen)}{/if}
	{#each covers.slice(cut) as c (c.key)}{@render one(c)}{/each}
</div>
{#if !wrap && chosen}{@render opened(chosen)}{/if}

<style>
	.shelf { display: flex; gap: clamp(12px, 1.25vw, 18px); margin: -6px; padding: 6px; overflow-x: auto; scrollbar-width: none; scroll-padding-inline: 6px; scroll-snap-type: x proximity; }
	.shelf::-webkit-scrollbar { display: none; }
	.shelf .cv { flex: 0 0 clamp(118px, 11.6vw, 160px); scroll-snap-align: start; }
	.grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(clamp(118px, 11vw, 148px), 1fr)); gap: 22px clamp(12px, 1.25vw, 18px); }
	.grid .spot { grid-column: 1 / -1; }
	.spot { margin: 14px 0 6px; scroll-margin-block: 90px 24px; }
	.grid .spot { margin: 0; }
	.cv { position: relative; min-width: 0; }
	.c { display: block; width: 100%; padding: 0; border: 0; border-radius: var(--r-cover); background: none; color: inherit; font: inherit; text-align: start; cursor: pointer; }
	.c:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.pic { display: block; border-radius: var(--r-cover); transition: transform var(--speed-in) ease-out; }
	.disc .pic :global(.tide) { aspect-ratio: 1; }
	.on .pic { outline: 2px solid var(--accent); outline-offset: 3px; }
	.c b { display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 2; line-clamp: 2; overflow: hidden; margin-top: 9px; color: var(--text); font: 500 var(--fs-2)/1.3 var(--font-ui); overflow-wrap: anywhere; }
	.c small { display: block; margin-top: 1px; color: var(--text-muted); font: 400 var(--fs-2)/1.35 var(--font-ui); }
	.c small.glad { color: var(--accent-text); }
	.c small.wait { color: var(--wait-text); }
	.when { position: relative; display: block; margin-bottom: 10px; padding-bottom: 9px; color: var(--text-muted); font: 400 var(--fs-2)/1.3 var(--font-ui); white-space: nowrap; }
	/* One line runs through every day, like the row on Home. */
	.when::after { content: ''; position: absolute; bottom: 0; inset-inline: 0 calc(-1 * clamp(12px, 1.25vw, 18px)); height: 2px; background: var(--line); }
	.cv:last-child .when::after { inset-inline-end: 0; }
	.plus { position: absolute; top: 7px; inset-inline-end: 7px; width: 38px; height: 38px; display: grid; place-items: center; padding: 0; border: 0; border-radius: var(--r-b); background: var(--surface-1); color: var(--text); opacity: 0; cursor: pointer; transition: opacity var(--speed-out); }
	.dated .plus { top: 44px; }
	.cv:hover .plus, .plus:focus-visible { opacity: 1; }
	.plus:hover { background: var(--accent-fill); color: var(--accent-ink); }
	.plus:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	@media (hover: hover) and (prefers-reduced-motion: no-preference) { .c:hover .pic { transform: translateY(-4px); } }
	/* A finger has no hover: pressing the cover opens it, and the button is in there. */
	@media (hover: none) { .plus { display: none; } }
	@media (max-width: 767px) {
		.shelf { margin-inline: -16px; padding-inline: 16px; scroll-padding-inline: 16px; }
		.shelf .cv { flex-basis: 124px; }
		.grid { grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px 12px; }
		.spot { margin: 0; }
	}
</style>
