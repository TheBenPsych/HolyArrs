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

<section class="harbor-strip tone-{story.tone}" aria-label="Where this stands" data-testid="harbor-title-strip">
	<p class="sentence"><span class="dot" aria-hidden="true"></span>{story.sentence}</p>
	{#if story.facts.length}<p class="facts">{#each story.facts as f (f)}<span>{f}</span>{/each}</p>{/if}

	{#if blocks.length}
		<div class="seasons" data-testid="harbor-seasons">
			<ul class="blocks" aria-label="Seasons">
				{#each blocks as b (b.number)}
					<li class="block {b.state}" title={b.label}><span class="n">{b.number}</span><span class="sr-only">{b.label}</span></li>
				{/each}
			</ul>
			<p class="key">{#each shownStates as s (s)}<span class="k {s}"></span>{BLOCK_WORD[s]}{/each}</p>
		</div>
	{/if}
</section>

<style>
	.harbor-strip {
		--tone: var(--info);
		display: grid; grid-template-columns: minmax(0, 1fr); min-width: 0; gap: 10px; margin: 0 0 18px; padding: 14px 18px;
		border: 1px solid var(--line); border-inline-start: 4px solid var(--tone); border-radius: var(--r-c);
		background: color-mix(in srgb, var(--tone) 7%, var(--surface-1));
	}
	.tone-landed { --tone: var(--ok); }
	.tone-moving { --tone: var(--info); }
	.tone-need { --tone: var(--accent); }
	.tone-bad { --tone: var(--fail); }
	.tone-quiet { --tone: var(--text-faint); }
	.sentence { display: flex; align-items: baseline; gap: 10px; margin: 0; font: 600 var(--fs-4)/1.35 var(--font-display); color: var(--text); }
	.dot { flex: none; width: 10px; height: 10px; border-radius: 50%; background: var(--tone); transform: translateY(-1px); }
	.facts { display: flex; flex-wrap: wrap; gap: 6px; margin: 0; padding-inline-start: 20px; }
	.facts span { padding: 3px 9px; border-radius: var(--r-b); background: var(--surface-2, var(--surface-1)); border: 1px solid var(--line); font: 600 var(--fs-1)/1.3 var(--font-ui); color: var(--text-muted); }

	.seasons { display: grid; gap: 6px; padding-inline-start: 20px; }
	.blocks { display: flex; flex-wrap: wrap; gap: 4px; margin: 0; padding: 0; list-style: none; }
	.block { display: grid; place-items: center; min-width: 26px; height: 22px; padding: 0 4px; border-radius: var(--r-s); font: 600 var(--fs-1)/1 var(--font-ui); color: #fff; }
	.block.complete, .k.complete { background: var(--ok); }
	.block.gaps, .k.gaps { background: var(--accent); }
	.block.coming, .k.coming { background: var(--wait); }
	.block.unaired, .k.unaired { background: color-mix(in srgb, var(--text) 30%, transparent); }
	.block.skipped, .k.skipped { background: transparent; border: 1.5px dashed color-mix(in srgb, var(--text) 35%, transparent); color: var(--text-muted); }
	.key { display: flex; flex-wrap: wrap; align-items: center; gap: 6px; margin: 0; font: 500 var(--fs-1)/1 var(--font-ui); color: var(--text-faint); }
	.k { width: 10px; height: 10px; border-radius: var(--r-s); margin-inline-start: 8px; }
	.k:first-child { margin-inline-start: 0; }


	@media (max-width: 767px) {
		.harbor-strip { padding: 12px 14px; }
		.sentence { font-size: var(--fs-3); }
		.facts, .seasons { padding-inline-start: 0; }
	}
</style>
