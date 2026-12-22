<!-- One sentence on where a title stands, and a block per season for shows,
     above the older HolyArrs page. Only titles without a TMDB number still
     open there; every other title has HarborTitleTop. -->
<script lang="ts">
	import type { TitleView } from '#lib/core/types.ts';
	import { BLOCK_WORD, seasonBlocks, titleStory, type BlockState } from './shelves.ts';

	let { title }: { title: TitleView } = $props();

	const story = $derived(titleStory(title));
	const blocks = $derived(title.kind === 'show' ? seasonBlocks(title) : []);
	const shownStates = $derived([...new Set(blocks.map((b) => b.state))] as BlockState[]);
</script>

<section class="strip" aria-label="Where this stands" data-testid="harbor-title-strip">
	<p class="say tone-{story.tone}">{story.sentence}</p>
	{#if story.facts.length}<p class="small">{story.facts.join(', ')}</p>{/if}

	{#if blocks.length}
		<div data-testid="harbor-seasons">
			<ul aria-label="Seasons">
				{#each blocks as b (b.number)}
					<li class={b.state} title={b.label}><span aria-hidden="true">{b.number}</span><span class="sr-only">{b.label}</span></li>
				{/each}
			</ul>
			<p class="key">{#each shownStates as s (s)}<i class={s}></i>{BLOCK_WORD[s]}{/each}</p>
		</div>
	{/if}
</section>

<style>
	.strip { display: grid; gap: 4px; min-width: 0; margin: 0 0 20px; font-family: var(--font-ui); }
	.say { max-width: 60ch; margin: 0; color: var(--text); font: 400 var(--fs-4)/1.4 var(--font-ui); text-wrap: pretty; }
	.tone-bad { color: var(--fail-text); }
	.small, .key { margin: 0; color: var(--text-muted); font: 400 var(--fs-2)/1.5 var(--font-ui); }
	ul { display: flex; flex-wrap: wrap; gap: 5px; margin: 10px 0 6px; padding: 0; list-style: none; }
	li { display: grid; place-items: center; min-width: 32px; height: 28px; padding: 0 6px; border-radius: var(--r-s); background: var(--surface-2); color: var(--text-muted); font: 500 var(--fs-2)/1 var(--font-ui); }
	.complete { background: var(--accent-soft); color: var(--accent-text); }
	.gaps { background: var(--wait-soft); color: var(--wait-text); }
	.skipped { opacity: 0.6; }
	.key { display: flex; flex-wrap: wrap; align-items: center; gap: 7px; }
	i { width: 10px; height: 10px; border-radius: var(--r-s); background: var(--surface-3); }
	i:not(:first-child) { margin-inline-start: 9px; }
	i.complete { background: var(--accent); }
	i.gaps { background: var(--wait); }
</style>
