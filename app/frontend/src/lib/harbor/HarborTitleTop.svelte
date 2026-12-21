<!-- Harbor's title page top in the Sea look (redesign 3 part 2, approved
     2026-11-30). The poster on the left, a plain name, the kind and year,
     one sentence on where it stands and a few info chips. Buttons: Open in
     Glowfin when it is here; for a show "Get missing for me" (wand) when
     episodes are missing; for a movie "Choose a copy" (hand). The episodes
     themselves are listed below on the Episodes tab, so there are no
     season rings or episode strip up here. No glows or gradients. -->
<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api } from '#lib/core/api.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { sized } from '#lib/core/tmdb-image.ts';
	import type { TitleView } from '#lib/core/types.ts';
	import type { TitleDetails } from '#lib/metadata/index.ts';
	import { openInGlowfin } from './glowfin.ts';
	import { getKey, getting, gotten, harborGet, mayGet } from './get.svelte.ts';
	import { isAnime, titleStory } from './shelves.ts';
	import HarborGlyph from './HarborGlyph.svelte';
	import { MORE, openMore } from './title-more.ts';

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
		scores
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
	} = $props();

	const manage = $derived(session.can('manage_library') && !session.kid);
	const d = $derived(details);
	const backdrop = $derived(d.backdrop ? sized(d.backdrop, 'backdrop') : '');
	const poster = $derived(d.poster ? sized(d.poster, 'poster', 230) : '');
	let posterFailed = $state(false);

	// Where it stands, in one sentence.
	const story = $derived(owned ? titleStory(owned) : null);
	const got = $derived(gotten.get(getKey(d.kind, d.tmdb)));
	const sentence = $derived.by(() => {
		if (story) return story.sentence;
		if (got?.titleId) return 'It is already in your library.';
		if (got?.ask === 'approved' || d.ask?.state === 'approved') return 'Harbor is getting it, following your quality rules (1080p at most).';
		if (got?.ask || d.ask) return d.ask?.mine || got?.ask ? 'You asked for it. It waits for a yes on the Board.' : 'Someone asked for it. It waits for a yes on the Board.';
		if (d.neverAdd) return 'This one was turned down, so Harbor will not get it.';
		return 'Not in your library yet.';
	});
	const tone = $derived(story?.tone ?? (got?.ask || d.ask ? 'moving' : 'quiet'));

	const onDisk = $derived(!!owned && (owned.kind === 'show' ? (owned.show?.in_library ?? 0) > 0 : owned.slots.some((s) => !!s.file)));
	const showGet = $derived(!owned && !got && !d.ask && !d.neverAdd && mayGet() && (d.kind === 'movie' || d.kind === 'show'));
	const kindChip = $derived(owned && isAnime(owned) ? 'Anime' : d.kind === 'show' ? 'Show' : 'Movie');
	const chips = $derived([...facts.slice(0, 1), kindChip, ...facts.slice(1), cert].filter(Boolean));

	let opening = $state(false);
	async function glowfin() {
		if (!owned || opening) return;
		opening = true;
		const why = await openInGlowfin(owned.id);
		opening = false;
		if (why) toasts.push('Could not open it in Glowfin', 'info', { body: why });
	}

	// Shows: one button gets every missing episode (the same search as the Episodes tab).
	const missing = $derived(owned?.kind === 'show' && owned.keep_up_to_date ? (owned.show?.missing ?? 0) : 0);
	let looking = $state(false);
	async function getMissing() {
		if (!owned || looking) return;
		looking = true;
		try {
			await api.post(`/titles/${owned.id}/search`, {});
			toasts.push(`Looking for ${missing === 1 ? 'the missing episode' : `${missing} missing episodes`}`, 'info', { body: owned.name });
		} catch (e) {
			toasts.push('Could not start the search', 'info', { body: e instanceof Error ? e.message : String(e) });
		} finally {
			looking = false;
		}
	}
</script>

<section class="ht" data-testid="harbor-title-top">
	<div class="ht-art" aria-hidden="true">
		{#if backdrop}<img src={backdrop} alt="" decoding="async" fetchpriority="high" />{/if}
		<div class="ht-shade"></div>
	</div>

	{#if crumbs.length}
		<nav class="ht-crumbs" aria-label="Where you are">
			{#each crumbs as c, i (c.href)}{#if i}<span aria-hidden="true">›</span>{/if}<a href={c.href}>{c.label}</a>{/each}
		</nav>
	{/if}

	<div class="ht-main">
		<div class="ht-poster">
			{#if poster && !posterFailed}<img src={poster} alt="" decoding="async" onerror={() => (posterFailed = true)} />{:else}<span>{d.name}</span>{/if}
		</div>
		<div class="ht-text">
			<h1 class="ht-name" dir="auto">{d.name}</h1>
			{#if tagline}<p class="ht-sub" dir="auto">{tagline}</p>{/if}
			<ul class="ht-chips">
				{#each chips as c, i (i)}<li>{c}</li>{/each}
				{#if status}<li class="glow">{status}</li>{/if}
			</ul>
			{#if scores}<div class="ht-scores" data-testid="harbor-title-scores">{@render scores()}</div>{/if}
			<p class="ht-say tone-{tone}" data-testid="harbor-title-say"><span class="dot" aria-hidden="true"></span>{sentence}</p>
			{#if story?.facts.length}<p class="ht-facts">{#each story.facts as f (f)}<span>{f}</span>{/each}</p>{/if}
			{#if byline}<div class="ht-by">{@render byline()}</div>{/if}

			<div class="ht-go">
				{#if owned && onDisk && manage}
					<button type="button" class="ht-btn go" onclick={() => void glowfin()} aria-busy={opening || undefined} data-testid="harbor-open-glowfin"><Icon name="play" size={18} />Open in Glowfin</button>
				{/if}
				{#if showGet}
					<button type="button" class="ht-btn go" onclick={() => void harborGet(d.kind as 'movie' | 'show', d.tmdb, d.name)} aria-busy={getting(d.kind, d.tmdb) || undefined} data-testid="harbor-title-get"><Icon name="plus" size={18} />Get</button>
				{:else if got}
					<span class="ht-btn done"><Icon name="check" size={16} />{got.titleId ? 'In your library' : got.ask === 'approved' ? 'Getting it' : 'Asked'}</span>
				{/if}
				{#if owned && manage}
					{#if missing > 0}<button type="button" class="ht-btn" onclick={() => void getMissing()} aria-busy={looking || undefined} data-testid="harbor-get-missing"><HarborGlyph name="wand" size={17} />Get missing for me</button>{/if}
					{#if owned.kind !== 'show'}<button type="button" class="ht-btn" onclick={() => void openMore(MORE.pickCopy)} data-testid="harbor-choose-copy"><HarborGlyph name="hand" size={17} />Choose a copy</button>{/if}
					<button type="button" class="ht-btn" onclick={() => void openMore(MORE.rule)}><Icon name="tools" size={16} />Quality rule</button>
				{/if}
			</div>
			{#if showGet}<p class="ht-note">Follows your quality rules, 1080p at most. No questions asked.</p>{/if}
			{#if actions}<div class="ht-tools">{@render actions()}</div>{/if}
		</div>
	</div>

</section>

<style>
	.ht { position: relative; isolation: isolate; display: grid; gap: 22px; min-width: 0; margin: calc(-1 * var(--s-6, 24px)) calc(-1 * var(--gutter, 28px)) 8px; padding: 26px var(--gutter, 28px) 10px; }
	.ht-art { position: absolute; inset: 0 0 auto; height: min(520px, 100%); opacity: .45; z-index: -1; overflow: hidden; pointer-events: none; }
	.ht-art img { width: 100%; height: 100%; object-fit: cover; object-position: center 25%; }
	.ht-shade { position: absolute; inset: 0; background: linear-gradient(90deg, color-mix(in srgb, var(--bg) 94%, transparent) 22%, color-mix(in srgb, var(--bg) 45%, transparent) 70%, color-mix(in srgb, var(--bg) 30%, transparent)), linear-gradient(0deg, var(--bg), transparent 55%); opacity: .96; }

	.ht-crumbs { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; font: 600 var(--fs-2)/1.2 var(--font-ui); color: var(--text-muted); }
	.ht-crumbs a { color: inherit; text-decoration: none; }
	.ht-crumbs a:hover { color: var(--text); }

	.ht-main { display: flex; gap: 34px; align-items: flex-start; min-width: 0; }
	.ht-poster { flex: none; display: grid; place-items: end center; width: 200px; aspect-ratio: 2 / 3; overflow: hidden; border-radius: var(--r-card, 12px); background: var(--surface-3); border: 1px solid var(--line); }
	.ht-poster img { width: 100%; height: 100%; object-fit: cover; }
	.ht-poster span { padding: 14px; font: 600 var(--fs-4)/1.2 var(--font-ui); text-align: center; color: var(--text); }
	.ht-text { display: grid; gap: 12px; align-content: start; min-width: 0; max-width: 760px; }
	.ht-name { margin: 0; font: 600 clamp(28px, 3.6vw, 40px) / 1.1 var(--font-ui); letter-spacing: -0.01em; overflow-wrap: anywhere; }
	.ht-sub { margin: -4px 0 0; font: 500 var(--fs-3)/1.35 var(--font-ui); color: var(--text-muted); }
	.ht-chips { display: flex; flex-wrap: wrap; gap: 8px; margin: 2px 0 0; padding: 0; list-style: none; }
	.ht-chips li { display: inline-flex; align-items: center; height: 30px; padding: 0 13px; border-radius: var(--r-b); background: var(--surface-2); border: 1px solid var(--line); font: 500 var(--fs-2)/1 var(--font-ui); color: var(--text-muted); }
	.ht-chips li.glow { color: var(--accent-text); border-color: color-mix(in srgb, var(--accent) 40%, transparent); }
	.ht-say { display: flex; gap: 10px; align-items: baseline; margin: 4px 0 0; font: 500 var(--fs-3)/1.45 var(--font-ui); }
	.ht-say .dot { flex: none; width: 11px; height: 11px; border-radius: 50%; background: var(--c, var(--harbor-aqua)); transform: translateY(-1px); }
	.tone-landed { --c: var(--harbor-mint); }
	.tone-moving { --c: var(--harbor-sky); }
	.tone-need { --c: var(--harbor-amber); }
	.tone-bad { --c: var(--harbor-red); }
	.tone-quiet { --c: color-mix(in srgb, var(--text) 45%, transparent); }
	.ht-scores { margin: -2px 0 0; }
	.ht-scores :global(.scores) { display: flex; flex-wrap: wrap; gap: 6px 16px; }
	.ht-scores :global(.scores li) { display: inline-flex; align-items: center; gap: 6px; font: 600 var(--fs-3)/1.2 var(--font-ui); }
	.ht-scores :global(a) { color: inherit; text-decoration: none; }
	.ht-facts { display: flex; flex-wrap: wrap; gap: 6px 14px; margin: -4px 0 0 21px; font: 600 var(--fs-2)/1.3 var(--font-ui); color: var(--text-muted); }
	.ht-by { font: 500 var(--fs-2)/1.4 var(--font-ui); color: var(--text-muted); }
	.ht-by:empty { display: none; }
	.ht-go { display: flex; flex-wrap: wrap; gap: 10px; margin-top: 8px; }
	.ht-btn { display: inline-flex; align-items: center; gap: 9px; height: 44px; padding: 0 18px; border-radius: var(--r-btn, 8px); border: 1px solid var(--line-strong); background: var(--surface-2); color: var(--text); font: 600 var(--fs-2)/1 var(--font-ui); cursor: pointer; white-space: nowrap; transition: background var(--speed-out); }
	.ht-btn:hover { background: var(--surface-3); }
	.ht-btn.go { border: 0; padding: 0 22px; background: var(--accent); color: var(--on-signal); }
	.ht-btn.go:hover { filter: brightness(1.08); }
	.ht-btn.done { cursor: default; color: var(--harbor-mint); }
	.ht-btn.small { height: 40px; padding: 0 16px; font-size: var(--fs-2); }
	.ht-btn[aria-busy='true'] { opacity: 0.7; pointer-events: none; }
	.ht-btn:focus-visible { outline: none; box-shadow: 0 0 0 2px var(--bg), 0 0 0 4px var(--accent); }
	.ht-note { margin: -2px 0 0; font: 500 var(--fs-2)/1.3 var(--font-ui); color: var(--text-muted); }
	.ht-tools { display: flex; flex-wrap: wrap; align-items: flex-start; gap: 6px 4px; margin-top: 2px; }
	.ht-tools :global(.tp-actions), .ht-tools :global(.actions) { display: contents; }

	@media (max-width: 767px) {
		.ht { gap: 16px; margin-top: calc(-1 * var(--s-4, 16px)); padding-top: 16px; }
		.ht-main { flex-direction: column; align-items: center; gap: 18px; }
		.ht-text { justify-items: center; text-align: center; }
		.ht-chips, .ht-go, .ht-tools, .ht-facts, .ht-scores :global(.scores) { justify-content: center; }
		.ht-facts { margin-left: 0; }
		.ht-say { font-size: var(--fs-3); }
		.ht-go { width: 100%; }
		.ht-btn { height: 46px; padding: 0 18px; }
		.ht-btn.go { flex: 1 1 100%; justify-content: center; }
		.ht-btn:not(.go) { flex: 1 1 0; justify-content: center; padding: 0 12px; }
		.ht-poster { width: 120px; }
		.ht-name { font-size: var(--fs-5); }
	}
</style>
