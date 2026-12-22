<!-- The top of a title's own page (redesign 4, batch 4, Ben 2026-12-21). The
     cover fills with colour as far as the title is here, the way it does
     everywhere else in Harbor. Beside it: the name, one line of facts, one
     sentence on where it stands, and one row of buttons with the thing to do
     next first. The page's tabs follow right under it (HarborTitleTabs). -->
<script lang="ts">
	import { untrack, type Snippet } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { session } from '#lib/core/session.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { sized } from '#lib/core/tmdb-image.ts';
	import type { TitleView } from '#lib/core/types.ts';
	import type { TitleDetails } from '#lib/metadata/index.ts';
	import { getKey, getting, gotten, harborGet, mayGet } from './get.svelte.ts';
	import { openInGlowfin } from './glowfin.ts';
	import { tideOf } from './library.ts';
	import { pageHead } from './page-head.svelte.ts';
	import { isAnime, titleStory } from './shelves.ts';
	import { factWords } from './title.ts';
	import HarborTide from './HarborTide.svelte';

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
		if (got?.ask === 'approved' || d.ask?.state === 'approved') return 'Harbor is getting it, following your quality rules (1080p at most).';
		if (got?.ask || d.ask) return d.ask?.mine || got?.ask ? 'You asked for it. It waits for a yes on Requests.' : 'Someone asked for it. It waits for a yes on Requests.';
		if (d.neverAdd) return 'This one was turned down, so Harbor will not get it.';
		return 'Not in your library yet.';
	});
	const small = $derived((story?.facts ?? []).filter((f) => !f.startsWith('Rule: ')));
	const rule = $derived(owned?.pick_rules_name ?? '');

	const tide = $derived(owned ? tideOf(owned) : { p: null, dim: false, still: true });
	const onDisk = $derived(!!owned && (owned.kind === 'show' ? (owned.show?.in_library ?? 0) > 0 : owned.slots.some((s) => !!s.file)));
	const moving = $derived(story?.tone === 'moving');
	const missing = $derived(owned?.kind === 'show' && owned.keep_up_to_date ? (owned.show?.missing ?? 0) : 0);
	const showGet = $derived(!owned && !got && !d.ask && !d.neverAdd && mayGet() && (d.kind === 'movie' || d.kind === 'show'));

	// The side menu lights the row this title belongs to, and the thin bar on top leaves the way back to this page.
	$effect(() => {
		const row = owned ? (anime ? 'anime' : owned.kind === 'show' ? 'shows' : 'movies') : 'discover';
		untrack(() => (pageHead.own = row));
		return () => untrack(() => (pageHead.own = null));
	});

	let opening = $state(false);
	async function glowfin() {
		if (!owned || opening) return;
		opening = true;
		const why = await openInGlowfin(owned.id);
		opening = false;
		if (why) toasts.push('Could not open it in Glowfin', 'info', { body: why });
	}
</script>

<section class="tt" data-testid="harbor-title-top">
	{#if backdrop}<div class="art" aria-hidden="true"><img src={backdrop} alt="" decoding="async" fetchpriority="high" /></div>{/if}

	<nav class="crumbs" aria-label="Where you are">
		<button type="button" class="hb-ib" aria-label="Back" title="Back" onclick={() => window.history.back()}><Icon name="chevronLeft" size={20} /></button>
		{#each crumbs as c, i (c.href)}{#if i}<span aria-hidden="true">/</span>{/if}<a href={c.href}>{c.label}</a>{/each}
	</nav>

	<div class="cover"><HarborTide src={d.poster ?? undefined} name={d.name} progress={tide.p} dim={tide.dim} still={tide.still} width={210} /></div>
	<div class="who">
		<h1 dir="auto">{d.name}</h1>
		<p class="line">{line}{#if status}<span class="st">{status}</span>{/if}</p>
		{#if tagline}<p class="tag" dir="auto">{tagline}</p>{/if}
		{#if scores}<div class="scores" data-testid="harbor-title-scores">{@render scores()}</div>{/if}
	</div>
	<div class="now">
		<p class="say tone-{story?.tone ?? 'quiet'}" data-testid="harbor-title-say">{sentence}</p>
		{#if small.length || rule}
			<p class="small">{small.join(', ')}{#if rule}{small.length ? ', follows ' : 'Follows '}{#if onrule}<button type="button" onclick={onrule}>the {rule} rule</button>{:else}the {rule} rule{/if}{/if}</p>
		{/if}
		{#if byline}<div class="by">{@render byline()}</div>{/if}
		<div class="does">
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
		</div>
		{#if showGet && manage}<p class="small">Follows your quality rules, 1080p at most. No questions asked.</p>{/if}
	</div>
</section>

<style>
	.tt { position: relative; isolation: isolate; display: grid; grid-template-columns: 210px minmax(0, 1fr); grid-template-rows: auto auto 1fr; gap: 14px 30px; min-width: 0; font-family: var(--font-ui); }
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
	.st { margin-inline-start: 10px; color: var(--accent-text); }
	.tag { margin: 4px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.scores { margin-top: 12px; }
	.scores :global(.scores) { display: flex; flex-wrap: wrap; gap: 6px 16px; }
	.scores :global(.scores li) { display: inline-flex; align-items: center; gap: 6px; font: 500 var(--fs-3)/1.2 var(--font-ui); }
	.scores :global(a) { color: inherit; text-decoration: none; }
	.now { align-self: end; min-width: 0; }
	.say { max-width: 60ch; margin: 0; color: var(--text); font: 400 var(--fs-4)/1.4 var(--font-ui); text-wrap: pretty; }
	.tone-bad { color: var(--fail-text); }
	.small { margin: 4px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.5 var(--font-ui); }
	.small button { padding: 0; border: 0; border-bottom: 1px solid var(--line-strong); border-radius: 0; background: none; color: inherit; font: inherit; cursor: pointer; }
	.small button:hover { color: var(--text); border-color: currentColor; }
	.by { margin-top: 8px; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.by:not(:has(:global(*))) { display: none; }
	.does { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; margin-top: 18px; }
	.does > .hb-btn { min-height: 44px; }
	.does > .hb-btn:not(.y) { background: var(--surface-2); }
	.got { display: inline-flex; align-items: center; gap: 8px; padding-inline-end: 8px; color: var(--accent-text); font: 500 var(--fs-2)/1.1 var(--font-ui); }
	/* HolyArrs's own buttons in this row (Follow, More, Request) take the same shape. */
	.does :global(:is(.ui-act, .ui-actmenu .ui-pop > .trigger)) { height: 44px; border: 0; border-radius: var(--r-b); background: var(--surface-2); color: var(--text); box-shadow: none; backdrop-filter: none; font: 500 var(--fs-2)/1.1 var(--font-ui); }
	.does :global(:is(.ui-act, .ui-actmenu .ui-pop > .trigger):hover), .does :global(.ui-act.round[aria-pressed='true']:hover) { background: var(--surface-3); color: var(--text); }
	.does :global(.ui-act.primary) { background: var(--accent-fill); color: var(--accent-ink); }
	.does :global(.ui-act.round[aria-pressed='true']), .does :global(.ui-actmenu .ui-pop > .trigger[aria-expanded='true']) { background: var(--accent-soft); color: var(--accent-text); }
	.does :global(:is(.ui-act, .ui-actmenu .ui-pop > .trigger):focus-visible), .small button:focus-visible, .crumbs a:focus-visible { outline: none; box-shadow: var(--focus-ring); }

	@media (max-width: 767px) {
		.tt { grid-template-columns: 112px minmax(0, 1fr); grid-template-rows: none; gap: 12px 16px; }
		.art { inset-block-start: -16px; }
		.cover { grid-row: auto; }
		.who { align-self: end; padding: 0; }
		h1 { font-size: var(--fs-5); }
		.line { margin-top: 5px; font-size: var(--fs-2); }
		.tag { display: none; }
		.now { grid-column: 1 / -1; }
		.say { font-size: var(--fs-3); }
		.does { margin-top: 14px; }
		.does > .hb-btn { flex: 1 1 40%; }
		.does > .hb-btn.y { flex-basis: 100%; }
	}
</style>
