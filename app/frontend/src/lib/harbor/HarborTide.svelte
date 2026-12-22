<!-- Harbor's cover (redesign 4, R3, picked by Ben 2026-12-21). A title that is
     here shows its cover in full colour. One that is on its way starts grey and
     dark, and fills with colour from the bottom as it downloads, with a white
     waterline on top; this replaces the progress bars. One that Harbor is still
     looking for, or that is stuck, stays grey. The size comes from the box it
     sits in (2 by 3, or square for music). `still` leaves the waterline out:
     then the colour only says how much of a show is here (batch 4). -->
<script lang="ts">
	import { sized } from '#lib/core/tmdb-image.ts';

	let {
		src,
		name = '',
		progress = null,
		dim = false,
		width = 154,
		move = '',
		still = false,
		square = false,
		onbroken
	}: {
		src?: string;
		/** For the letter shown when there is no picture. */
		name?: string;
		/** 0 to 1 while it downloads; null when it is here or not coming. */
		progress?: number | null;
		/** Grey: not here and nothing downloaded yet. */
		dim?: boolean;
		/** The widest it is drawn, in pixels, to ask for the right picture. */
		width?: number;
		/** A name for the moment this cover slides from one place on the page to another. */
		move?: string;
		/** How much is here, not how far a download is: no waterline. */
		still?: boolean;
		/** Album and artist covers. */
		square?: boolean;
		/** The picture would not load. */
		onbroken?: () => void;
	} = $props();

	const p = $derived(progress == null ? null : Math.max(0, Math.min(100, progress * 100)));
	// A picture that will not load gives way to the title's first letter.
	let broken = $state('');
	const pic = $derived(src && src !== broken ? sized(src, 'poster', width * 2) : '');
</script>

<span class="tide" class:square class:dim={dim || p != null} style:--p={p ?? undefined} style:view-transition-name={move || undefined} role={p != null ? 'img' : undefined} aria-label={p != null ? `${Math.round(p)}% here` : undefined}>
	{#if pic}
		<img class="lo" src={pic} alt="" loading="lazy" decoding="async" onerror={() => { broken = src ?? ''; onbroken?.(); }} />
		{#if p != null}<img class="hi" src={pic} alt="" loading="lazy" decoding="async" />{/if}
	{:else}
		<b class="lo" aria-hidden="true">{name.slice(0, 1)}</b>
		{#if p != null}<b class="hi" aria-hidden="true">{name.slice(0, 1)}</b>{/if}
	{/if}
	{#if p != null && !still}<i></i>{/if}
</span>

<style>
	.tide { position: relative; display: block; width: 100%; aspect-ratio: 2 / 3; overflow: hidden; border-radius: var(--r-cover); background: var(--surface-2); }
	.square { aspect-ratio: 1; }
	img, b { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; display: block; }
	b { display: grid; place-items: center; background: var(--accent-soft); color: var(--accent-text); font: 500 var(--fs-5)/1 var(--font-ui); }
	.dim .lo { filter: var(--tide-dim); }
	.hi { clip-path: inset(calc(100% - var(--p) * 1%) 0 0 0); transition: clip-path var(--tide-speed) linear; }
	i { position: absolute; inset-inline: 0; bottom: calc(var(--p) * 1%); height: 2px; background: white; box-shadow: 0 0 0 1px var(--tide-edge); transition: bottom var(--tide-speed) linear; }
	@media (prefers-reduced-motion: reduce) { .hi, i { transition: none; } }
</style>
