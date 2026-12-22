<!-- One request that needs your yes (redesign 4, batch 2, Ben 2026-12-21). The
     card says what you would weigh: how big it gets, how many this person asked
     for this week, and when it is out to watch at home. "Change it" opens the
     same plain sentence as on Discover (quality, folder, seasons) right in the
     card, and Approve then sends that. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api } from '#lib/core/api.ts';
	import { detailPath, to } from '#lib/core/paths.ts';
	import type { Ask } from '#lib/core/types.ts';
	import HarborTide from './HarborTide.svelte';
	import type { ApproveHow } from './board-data.svelte.ts';
	import { bytesWords } from './discover.ts';
	import { dayWords, sizeOf, type Details } from './finding.ts';
	import { gliding } from './glide.svelte.ts';
	import type { Getting } from './getting.svelte.ts';
	import { ago } from './today.ts';

	let { ask, week, getting, now, approver, onanswer }: { ask: Ask; week: { text: string; near: boolean }; getting: Getting; now: Date; approver: boolean; onanswer: (yes: boolean, how?: Partial<ApproveHow>) => void } = $props();

	let details = $state<Details | null>(null);
	let changing = $state(false);
	let folderId = $state(0);
	let rulesId = $state(0);
	let picked = $state<number[]>([]);

	const kind = $derived<'movie' | 'show' | 'artist'>(ask.kind === 'artist' ? 'artist' : ask.kind === 'show' ? 'show' : 'movie');
	const look = $derived({ kind, anime: kind === 'show' && (details?.genres ?? []).includes('Animation') && (details as { original_language?: string } | null)?.original_language === 'ja' });
	const folders = $derived(getting.foldersOf(look));
	const rules = $derived(getting.rulesOf(look));
	/** The seasons this request is for: the ones asked, or every one. */
	const seasons = $derived((details?.seasons ?? []).filter((s) => s.number > 0 && (!ask.seasons?.length || ask.seasons.includes(s.number))));
	const some = $derived(seasons.length > 1 && !ask.episodes?.length && !ask.future_only);
	const want = $derived(changing && some ? picked : seasons.map((s) => s.number));
	const size = $derived(ask.episodes?.length || ask.future_only ? 0 : sizeOf(look, details, kind === 'show' ? want : 'all', getting.sizes));
	const ruleName = $derived(rules.find((r) => r.id === rulesId)?.name);
	const out = $derived.by(() => {
		const day = ask.step?.kind === 'not_out' ? ask.step.out_at : undefined;
		const d = day ?? (kind === 'movie' ? details?.dates?.digital : undefined);
		if (d && new Date(d) > now) return `Not out to watch at home until ${dayWords(d, now)}. It waits, then comes in by itself.`;
		return ask.step?.kind === 'not_out' ? 'Not out yet. It waits, then comes in by itself.' : '';
	});
	/** The title's own page: in your Library, else as Discover shows it. Music has none, so it opens the request's story. */
	const page = $derived(to(ask.title_id ? `/library/${ask.title_id}` : kind !== 'artist' && ask.tmdb_id ? detailPath(kind, ask.tmdb_id) : `/requests?ask=${ask.id}`));
	const who = $derived(ask.asked_by?.name || 'Someone');
	const placeName = (f: { label: string; path: string }) => f.label || f.path.split('/').filter(Boolean).at(-1) || f.path;

	onMount(() => {
		void getting.ready().then(() => {
			({ folderId, rulesId } = getting.usualOf({ kind }));
			if (ask.library_folder_id && folders.some((f) => f.id === ask.library_folder_id)) folderId = ask.library_folder_id;
		});
		if (kind !== 'artist' && ask.tmdb_id)
			void api.get<Details>(`/metadata/${kind}/${ask.tmdb_id}`).then((d) => (details = d), () => {});
	});
	function change() {
		changing = !changing;
		picked = seasons.map((s) => s.number);
	}
	const toggle = (n: number) => (picked = picked.includes(n) ? picked.filter((x) => x !== n) : [...picked, n]);
	function yes() {
		if (!changing) return onanswer(true);
		onanswer(true, { library_folder_id: Math.max(0, folderId), pick_rules_id: rulesId, ...(some && picked.length < seasons.length ? { seasons: [...picked].sort((a, b) => a - b) } : {}) });
	}
	const slide = $derived(gliding.keys.includes(`ask-${ask.id}`) ? `tide-ask-${ask.id}` : '');
</script>

<article class="rq" id="ask-{ask.id}" data-testid="request-card">
	<a class="c" href={page} tabindex="-1" aria-hidden="true"><HarborTide src={ask.poster} name={ask.name} width={118} move={slide} /></a>
	<div class="t">
		<a class="n" href={page}>{ask.name}{#if ask.season_words || ask.album_words}{' '}<span>{ask.season_words || ask.album_words}</span>{/if}</a>
		<small>{who} asked {ago(ask.asked_at, now)}</small>
		<ul>
			{#if size > 0}<li><Icon name="download" size={17} /><span>About {bytesWords(size)}{ruleName ? ` in ${ruleName}` : ''}</span></li>{/if}
			{#if week.text}<li class:near={week.near}><Icon name="requests" size={17} /><span>{week.text}</span></li>{/if}
			{#if out}<li><Icon name="clock" size={17} /><span>{out}</span></li>{/if}
		</ul>
	</div>
	{#if changing}
		<div class="chg">
			<p>
				Get it in <select aria-label="Picture quality rule" bind:value={rulesId}>{#each rules as r (r.id)}<option value={r.id}>{r.name}</option>{/each}</select>
				{#if folderId > 0}and put it in <select aria-label="Folder" bind:value={folderId}>{#each folders as f (f.id)}<option value={f.id}>{placeName(f)}</option>{/each}</select>{/if}.
			</p>
			{#if some}
				<div class="seas" role="group" aria-label="Which seasons">
					{#each seasons as s (s.number)}<button type="button" aria-pressed={picked.includes(s.number)} onclick={() => toggle(s.number)}>Season {s.number}<small>{s.episode_count} {s.episode_count === 1 ? 'episode' : 'episodes'}</small></button>{/each}
				</div>
			{/if}
		</div>
	{/if}
	{#if approver}
		<div class="acts">
			<button type="button" class="hb-btn q" onclick={() => onanswer(false)} aria-label="No to {ask.name}">No</button>
			{#if getting.manager}<button type="button" class="hb-btn" aria-expanded={changing} onclick={change}>{changing ? 'Leave as it was' : 'Change it'}</button>{/if}
			<button type="button" class="hb-btn y" disabled={changing && some && !picked.length} onclick={yes} aria-label="Approve {ask.name}" data-testid="harbor-approve"><Icon name="check" size={17} />Approve</button>
		</div>
	{/if}
</article>

<style>
	.rq { display: grid; grid-template-columns: 112px minmax(0, 1fr); align-content: start; gap: 14px 18px; padding: 16px; border-radius: var(--r-c); background: var(--surface-1); font-family: var(--font-ui); scroll-margin-top: 90px; }
	.rq:target { box-shadow: var(--focus-ring); }
	.t { min-width: 0; }
	.n { color: var(--text); font: 500 var(--fs-4)/1.25 var(--font-ui); text-decoration: none; overflow-wrap: anywhere; }
	.n:hover { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 3px; }
	.n span { color: var(--text-muted); font-weight: 400; }
	small { display: block; margin-top: 2px; color: var(--text-muted); font: 400 var(--fs-2)/1.35 var(--font-ui); }
	ul { display: grid; gap: 6px; margin: 12px 0 0; padding: 0; list-style: none; }
	li { display: flex; gap: 9px; color: var(--text); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	li :global(svg) { flex: none; margin-top: 1px; color: var(--text-muted); }
	li.near, li.near :global(svg) { color: var(--wait-text); }
	.chg, .acts { grid-column: 1 / -1; }
	.acts { display: flex; gap: 6px; align-self: end; }
	.acts .hb-btn { flex: 1; }
	.chg p { margin: 0; color: var(--text); font: 400 var(--fs-3)/1.8 var(--font-ui); }
	.chg select { appearance: none; field-sizing: content; max-width: 100%; padding: 0 1px; border: 0; border-bottom: 2px solid var(--accent); border-radius: 0; background: none; color: var(--text); font: 500 var(--fs-3)/1.4 var(--font-ui); cursor: pointer; }
	.chg option { background: var(--surface-1); color: var(--text); }
	.seas { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 12px; }
	.seas button { min-height: 46px; padding: 5px 13px; border: 0; border-radius: var(--r-b); background: var(--surface-2); color: var(--text-muted); font: 400 var(--fs-2)/1.25 var(--font-ui); text-align: center; cursor: pointer; }
	.seas small { margin: 0; font-size: var(--fs-1); }
	.seas button[aria-pressed='true'] { background: var(--accent-soft); color: var(--text); }
	.chg select:focus-visible, .seas button:focus-visible, .n:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	/* A tablet, one card a line: the buttons end the words' column. */
	@media (min-width: 768px) and (max-width: 940px) { .acts { grid-column: 2; justify-content: flex-end; } .acts .hb-btn { flex: none; } }
	@media (max-width: 767px) { .rq { grid-template-columns: 92px minmax(0, 1fr); gap: 14px; padding: 14px; } }
</style>
