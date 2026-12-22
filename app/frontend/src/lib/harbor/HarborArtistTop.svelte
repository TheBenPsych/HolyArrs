<!-- The top of an artist's page (redesign 4, batch 5): the same top as a movie
     or a show, with the artist's photo as a square cover and their wide photo
     faintly behind. One sentence says how much of their music is here. -->
<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { to } from '#lib/core/paths.ts';
	import type { TitleStory } from './shelves.ts';
	import HarborTop from './HarborTop.svelte';

	let {
		name,
		photo,
		wide = '',
		genres = '',
		since = '',
		note = '',
		story = null,
		missing = 0,
		onget,
		get,
		actions,
		onbroken
	}: {
		name: string;
		photo?: string;
		wide?: string;
		/** "rock, art rock" */
		genres?: string;
		/** The year of their first album. */
		since?: string;
		/** Which artist of that name, "(UK band)". */
		note?: string;
		/** Set when the artist is in the library. */
		story?: TitleStory | null;
		missing?: number;
		/** Looks for every missing song. */
		onget?: () => void;
		/** Not in the library: the button that gets or asks for them. */
		get?: { label: string; done?: boolean; off?: boolean; press: () => void } | null;
		actions?: Snippet;
		onbroken?: () => void;
	} = $props();

	const line = $derived(['artist', genres, since ? `since ${since}` : ''].filter(Boolean).join(', '));
	const facts = $derived((story?.facts ?? []).filter((f) => !f.startsWith('Rule: ')));
	const sentence = $derived(story?.sentence ?? (get?.done ? 'You asked for them. It waits for a yes on Requests.' : 'Not in your library yet.'));
</script>

{#snippet small()}{facts.join(', ')}{/snippet}

{#snippet does()}
	{#if story && missing > 0 && onget}<button type="button" class="hb-btn y" onclick={onget} data-testid="hero-library"><Icon name="search" size={17} />{missing === 1 ? 'Get the missing song' : 'Get the missing songs'}</button>{/if}
	{#if get?.done}<span class="got"><Icon name="check" size={17} />Asked for</span>
	{:else if get}<button type="button" class="hb-btn y" disabled={get.off} onclick={get.press} data-testid="artist-ask"><Icon name="plus" size={17} />{get.label}</button>{/if}
	{#if actions}{@render actions()}{/if}
{/snippet}

<HarborTop testid="harbor-artist-top" {name} row={story ? 'music' : 'discover'} crumbs={story ? [{ href: to('/library?kind=artist'), label: 'Music' }] : [{ href: to('/discover?kind=music'), label: 'Discover' }]} cover={photo} square art={wide} {line} tagline={note} {sentence} tone={story?.tone ?? 'quiet'} small={facts.length ? small : undefined} actions={does} {onbroken} />
