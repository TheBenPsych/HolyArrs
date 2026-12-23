<!-- The top of a movie's or a show's own page (redesign 4, batch 4, Ben
     2026-12-21): its words and buttons, drawn by HarborTop. The page's tabs
     follow right under it (HarborTitleTabs). -->
<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { session } from '#lib/core/session.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { sized } from '#lib/core/tmdb-image.ts';
	import type { TitleView } from '#lib/core/types.ts';
	import type { TitleDetails } from '#lib/metadata/index.ts';
	import { getKey, getting, gotten, harborGet, mayGet } from './get.svelte.ts';
	import { openInGlowfin } from './glowfin.ts';
	import { tideOf } from './library.ts';
	import { isAnime, titleStory } from './shelves.ts';
	import { factWords, topFacts, type FileFacts } from './title.ts';
	import { api } from '#lib/core/api.ts';
	import HarborTop from './HarborTop.svelte';

	let {
		details,
		owned = null,
		facts = [],
		cert = '',
		tagline = '',
		status = '',
		crumbs = [],
		actions,
		byline,
		scores,
		stuck = false,
		busy = false,
		onlook,
		onpick,
		onrule
	}: {
		details: TitleDetails;
		owned?: TitleView | null;
		facts?: string[];
		cert?: string;
		tagline?: string;
		status?: string;
		crumbs?: { href: string; label: string }[];
		actions?: Snippet;
		byline?: Snippet;
		/** IMDb, Rotten Tomatoes and Metacritic scores, as logos (from TitlePage). */
		scores?: Snippet;
		/** The last try failed. */
		stuck?: boolean;
		/** A look is starting. */
		busy?: boolean;
		/** Looks for everything that is missing. */
		onlook?: () => void;
		/** Opens the list of copies to choose from. */
		onpick?: () => void;
		/** Opens this title's settings (its quality rule sits on top there). */
		onrule?: () => void;
	} = $props();

	const manage = $derived(session.can('manage_library') && !session.kid);
	const d = $derived(details);
	const backdrop = $derived(d.backdrop ? sized(d.backdrop, 'backdrop') : '');
	const anime = $derived(!!owned && isAnime(owned));
	const line = $derived(factWords([d.year ? String(d.year) : '', anime ? 'anime' : d.kind === 'show' ? 'show' : 'movie', ...facts.filter((f) => f !== String(d.year)), cert]));

	// Where it stands, in one sentence.
	const story = $derived(owned ? titleStory(owned) : null);
	const got = $derived(gotten.get(getKey(d.kind, d.tmdb)));
	const sentence = $derived.by(() => {
		if (story) return story.sentence;
		if (got?.titleId) return 'It is already in your library.';
		if (got?.ask === 'approved' || d.ask?.state === 'approved') return 'Angler is getting it, following your quality rules (1080p at most).';
		if (got?.ask || d.ask) return d.ask?.mine || got?.ask ? 'You asked for it. It waits for a yes on Requests.' : 'Someone asked for it. It waits for a yes on Requests.';
		if (d.neverAdd) return 'This one was turned down, so Angler will not get it.';
		return 'Not in your library yet.';
	});
	// What the files are, in a word or two each. It comes in just after the page.
	let files = $state<FileFacts | null>(null);
	const ownId = $derived(owned?.id ?? 0);
	$effect(() => {
		const id = ownId;
		let live = true;
		files = null;
		if (id) api.get<FileFacts>(`/harbor/title-files?title=${id}`).then((r) => live && (files = r), () => {});
		return () => (live = false);
	});
	const rule = $derived(owned?.pick_rules_name ?? '');
	const has = $derived([...topFacts(files), ...(rule ? [{ label: 'Rule', value: rule, onclick: onrule }] : [])]);

	const tide = $derived(owned ? tideOf(owned) : { p: null, dim: false, still: true });
	const onDisk = $derived(!!owned && (owned.kind === 'show' ? (owned.show?.in_library ?? 0) > 0 : owned.slots.some((s) => !!s.file)));
	const moving = $derived(story?.tone === 'moving');
	const missing = $derived(owned?.kind === 'show' && owned.keep_up_to_date ? (owned.show?.missing ?? 0) : 0);
	const showGet = $derived(!owned && !got && !d.ask && !d.neverAdd && mayGet() && (d.kind === 'movie' || d.kind === 'show'));

	const row = $derived(owned ? (anime ? 'anime' : owned.kind === 'show' ? 'shows' : 'movies') : 'discover');

	let opening = $state(false);
	async function glowfin() {
		if (!owned || opening) return;
		opening = true;
		const why = await openInGlowfin(owned.id);
		opening = false;
		if (why) toasts.push('Could not open it in Glowfin', 'info', { body: why });
	}
</script>

{#snippet marks()}
	{#if scores}<div class="scores" data-testid="harbor-title-scores">{@render scores()}</div>{/if}
{/snippet}

{#snippet does()}
	{#if owned && onDisk && manage}<button type="button" class="hb-btn y" onclick={() => void glowfin()} aria-busy={opening || undefined} data-testid="harbor-open-glowfin"><Icon name="play" size={17} />Open in Glowfin</button>{/if}
	{#if showGet}
		<button type="button" class="hb-btn y" onclick={() => void harborGet(d.kind as 'movie' | 'show', d.tmdb, d.name)} aria-busy={getting(d.kind, d.tmdb) || undefined} data-testid="harbor-title-get"><Icon name="plus" size={17} />{manage ? 'Get it' : 'Ask for it'}</button>
	{:else if got}
		<span class="got"><Icon name="check" size={17} />{got.titleId ? 'In your library' : got.ask === 'approved' ? 'Getting it' : 'Asked for'}</span>
	{/if}
	{#if owned && manage}
		{#if onlook && (missing > 0 || (!onDisk && !moving))}<button type="button" class="hb-btn" class:y={!onDisk} disabled={busy} onclick={onlook} data-testid="harbor-get-missing"><Icon name="search" size={17} />{busy ? 'Starting…' : onDisk ? 'Get the missing ones' : stuck ? 'Try again' : 'Look for it now'}</button>{/if}
		{#if onpick}<button type="button" class="hb-btn" onclick={onpick} data-testid="harbor-choose-copy"><Icon name="list" size={17} />Choose a copy</button>{/if}
	{/if}
	{#if actions}{@render actions()}{/if}
{/snippet}

<HarborTop
	testid="harbor-title-top" name={d.name} {row} {crumbs} cover={d.poster ?? undefined} {tide} art={backdrop} {line} {status} {tagline} under={marks}
	{sentence} tone={story?.tone ?? 'quiet'} facts={has} {byline} actions={does}
	note={showGet && manage ? 'Follows your quality rules, 1080p at most. No questions asked.' : ''}
/>

<style>
	.scores { margin-top: 12px; }
	.scores :global(.scores) { display: flex; flex-wrap: wrap; gap: 6px 16px; }
	.scores :global(.scores li) { display: inline-flex; align-items: center; gap: 6px; font: 500 var(--fs-3)/1.2 var(--font-ui); }
	.scores :global(a) { color: inherit; text-decoration: none; }
</style>
