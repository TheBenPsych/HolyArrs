<!-- Harbor's own three looks, picked from a small picture of Home in each
     (redesign 4, batch 7). They were only in the account menu before. Saved in
     this browser, like night and day. Pictures: ./looks. -->
<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';
	import { setSkin, skin } from '#lib/accounts/index.ts';
	import calm from './looks/calm.webp';
	import retro from './looks/95.webp';
	import glass from './looks/glass.webp';

	const LOOKS = [
		{ id: 'sea', name: 'Angler', line: 'Soft grays, night or day', src: calm },
		{ id: 'retro', name: 'Harbor 95', line: 'Grey windows, like a PC from the nineties', src: retro },
		{ id: 'glass', name: 'Harbor Glass', line: 'Shiny frames, like a PC from the two-thousands', src: glass }
	] as const;
</script>

<div class="looks" role="radiogroup" aria-label="Angler's look" data-testid="harbor-looks">
	{#each LOOKS as l (l.id)}
		<button type="button" role="radio" aria-checked={skin.value === l.id} onclick={() => setSkin(l.id)}>
			<img src={l.src} alt="" width="720" height="450" loading="lazy" />
			<b>{l.name}{#if skin.value === l.id}<Icon name="check" size={17} />{/if}</b>
			<small>{l.line}</small>
		</button>
	{/each}
</div>

<style>
	.looks { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px; padding-top: 6px; }
	button { display: block; min-width: 0; padding: 0; border: 0; background: none; color: var(--text); text-align: start; cursor: pointer; }
	img { display: block; width: 100%; height: auto; border-radius: var(--r-b); outline: 2px solid transparent; outline-offset: 3px; }
	button:hover img { outline-color: var(--line-strong); }
	button[aria-checked='true'] img { outline-color: var(--accent); }
	button:focus-visible { outline: none; }
	button:focus-visible img { box-shadow: var(--focus-ring); }
	b { display: flex; align-items: center; gap: 7px; margin-top: 12px; font: 500 var(--fs-3)/1.3 var(--font-ui); }
	b :global(svg) { color: var(--accent-text); }
	small { display: block; margin-top: 1px; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	@media (max-width: 600px) {
		.looks { grid-template-columns: minmax(0, 1fr); }
		button { display: grid; grid-template-columns: 132px minmax(0, 1fr); column-gap: 14px; align-items: center; }
		img { grid-row: 1 / span 2; }
		b { align-self: end; margin: 0; }
		small { align-self: start; }
	}
</style>
