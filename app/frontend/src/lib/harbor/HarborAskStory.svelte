<!-- One request's story (redesign 4, batch 8): who asked, who said yes, and
     every stop since. Opens over the Requests page from ?ask=<id>, which the
     alerts, History and the search box link to. HolyArrs's own window, with
     every option, stays at ?old=1&ask=<id>. -->
<script lang="ts">
	import Sheet from '#lib/ui/Sheet.svelte';
	import { detailPath, to } from '#lib/core/paths.ts';
	import type { Ask } from '#lib/core/types.ts';
	import type { BoardCard } from './board.ts';
	import HarborTide from './HarborTide.svelte';
	import { storyOf } from './requests.ts';

	let { ask, card, now, approver, onanswer, onclose }: { ask: Ask; card?: BoardCard; now: Date; approver: boolean; onanswer: (yes: boolean) => void; onclose: () => void } = $props();

	const stops = $derived(storyOf(ask, card, now));
	const page = $derived(ask.title_id ? to(`/library/${ask.title_id}`) : (ask.kind === 'movie' || ask.kind === 'show') && ask.tmdb_id ? to(detailPath(ask.kind, ask.tmdb_id)) : '');
	const what = $derived([ask.year, { movie: 'Movie', show: 'Show', artist: 'Music' }[ask.kind], ask.season_words || ask.album_words].filter(Boolean).join(', '));
	function answer(yes: boolean) {
		onanswer(yes);
		onclose();
	}
</script>

<Sheet open title={ask.name} size="sm" {onclose}>
	<div class="st" data-testid="harbor-ask-story">
		<HarborTide src={ask.poster} name={ask.name} progress={card?.lane === 'coming' ? (card.progress ?? 0) : null} dim={ask.state === 'turned_down'} width={104} />
		<div>
			<p class="w">{what}</p>
			<ol>
				{#each stops as s, i (i)}<li class={s.at}><b>{s.name}</b>{#if s.sub}<small>{s.sub}</small>{/if}</li>{/each}
			</ol>
		</div>
	</div>
	<div class="does">
		{#if approver && ask.state === 'asked'}<button type="button" class="hb-btn y" onclick={() => answer(true)}>Approve</button><button type="button" class="hb-btn" onclick={() => answer(false)}>No</button>
		{:else if approver && ask.state === 'turned_down'}<button type="button" class="hb-btn y" onclick={() => answer(true)}>Approve after all</button>{/if}
		{#if page}<a class="hb-btn" href={page}>Open its page</a>{/if}
		<a class="hb-btn q" href={to(`/requests?old=1&ask=${ask.id}`)}>More</a>
	</div>
</Sheet>

<style>
	.st { display: grid; grid-template-columns: 104px minmax(0, 1fr); gap: 20px; align-items: start; font-family: var(--font-ui); }
	.w { margin: 0 0 12px; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	ol { margin: 0; padding: 0; list-style: none; }
	/* The stops as one line running down, lit as far as it got. */
	li { --c: var(--accent); position: relative; min-height: 38px; padding: 0 0 12px 24px; }
	li::before { content: ''; position: absolute; left: 0; top: 4px; width: 11px; height: 11px; border-radius: 50%; background: var(--c); }
	li:not(:last-child)::after { content: ''; position: absolute; left: 5px; top: 18px; bottom: -2px; width: 2px; background: var(--surface-3); }
	li.done:not(:last-child)::after { background: var(--accent); }
	li.todo { --c: var(--surface-3); color: var(--text-muted); }
	li.here::before { background: none; box-shadow: inset 0 0 0 3px var(--c); }
	li.bad { --c: var(--fail); }
	b { display: block; font: 500 var(--fs-3)/1.3 var(--font-ui); }
	li.todo b { font-weight: 400; }
	small { display: block; margin-top: 1px; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.does { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 20px; }
</style>
