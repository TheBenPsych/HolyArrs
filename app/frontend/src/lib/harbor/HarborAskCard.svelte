<!-- One request that needs your yes (picked by Ben): who asked, what you would
     weigh (how many they asked for this week, when it is out to watch at home,
     how big it gets), and the quality, folder and seasons to get it in. What you
     change is sent with your yes. "No, and say why" sends the reason along. -->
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

	let { ask, week, getting, now, approver, onanswer }: { ask: Ask; week: { text: string; near: boolean }; getting: Getting; now: Date; approver: boolean; onanswer: (yes: boolean, how?: Partial<ApproveHow>, note?: string) => void } = $props();

	let details = $state<Details | null>(null);
	/** Something was changed here: then the whole choice is sent, else Angler's usual one stands. */
	let changed = $state(false);
	/** One season, "all" of the asked ones, or "some" ticked below. */
	let which = $state('all');
	let saying = $state(false);
	let reason = $state('');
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
	const want = $derived(!some || which === 'all' ? seasons.map((s) => s.number) : which === 'some' ? picked : [Number(which)]);
	const size = $derived(ask.episodes?.length || ask.future_only ? 0 : sizeOf(look, details, kind === 'show' ? want : 'all', getting.sizes));
	const out = $derived.by(() => {
		const day = ask.step?.kind === 'not_out' ? ask.step.out_at : undefined;
		const d = day ?? (kind === 'movie' ? details?.dates?.digital : undefined);
		if (d && new Date(d) > now) return `Not out to watch at home until ${dayWords(d, now)}, so it would wait.`;
		return ask.step?.kind === 'not_out' ? 'Not out yet, so it would wait.' : '';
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
	const toggle = (n: number) => (picked = picked.includes(n) ? picked.filter((x) => x !== n) : [...picked, n]);
	function pick() {
		changed = true;
		if (which === 'some' && !picked.length) picked = seasons.map((s) => s.number);
	}
	function yes() {
		if (!changed) return onanswer(true);
		onanswer(true, { library_folder_id: Math.max(0, folderId), pick_rules_id: rulesId, ...(some && want.length < seasons.length ? { seasons: [...want].sort((a, b) => a - b) } : {}) });
	}
	const slide = $derived(gliding.keys.includes(`ask-${ask.id}`) ? `tide-ask-${ask.id}` : '');
</script>

<article class="rq" id="ask-{ask.id}" data-testid="request-card">
	<div class="top">
		<a class="c" href={page} tabindex="-1" aria-hidden="true"><HarborTide src={ask.poster} name={ask.name} width={60} move={slide} /></a>
		<div class="t">
			<a class="n" href={page}>{ask.name}{#if ask.season_words || ask.album_words}{' '}<span>{ask.season_words || ask.album_words}</span>{/if}</a>
			<small>{who} asked {ago(ask.asked_at, now)}.{#if week.text}{' '}<span class:near={week.near}>{week.text}.</span>{/if}{#if out}{' '}{out}{/if}</small>
		</div>
		{#if size > 0}<span class="size" title="About this much space">{bytesWords(size)}</span>{/if}
	</div>
	{#if approver}
		<div class="acts">
			{#if getting.manager && rules.length}
				<div class="how">
					<select aria-label="Picture quality rule" bind:value={rulesId} onchange={pick}>{#each rules as r (r.id)}<option value={r.id}>{r.name}</option>{/each}</select>
					{#if folders.length > 1 && folderId > 0}<select aria-label="Folder" bind:value={folderId} onchange={pick}>{#each folders as f (f.id)}<option value={f.id}>{placeName(f)}</option>{/each}</select>{/if}
					{#if some}
						<select aria-label="Which seasons" bind:value={which} onchange={pick}>
							<option value="all">{ask.seasons?.length ? `All ${seasons.length} seasons asked for` : 'Every season'}</option>
							{#each seasons as s (s.number)}<option value={String(s.number)}>Only season {s.number}</option>{/each}
							{#if seasons.length > 2}<option value="some">Pick seasons</option>{/if}
						</select>
					{/if}
				</div>
			{/if}
			<div class="say">
				<button type="button" class="hb-btn y" disabled={some && !want.length} onclick={yes} aria-label="Yes to {ask.name}" data-testid="harbor-approve">Yes</button>
				<button type="button" class="hb-btn" onclick={() => onanswer(false)} aria-label="No to {ask.name}">No</button>
				<button type="button" class="hb-btn" aria-expanded={saying} onclick={() => (saying = !saying)}>No, and say why</button>
			</div>
		</div>
		{#if some && which === 'some'}
			<div class="seas" role="group" aria-label="Which seasons">
				{#each seasons as s (s.number)}<button type="button" aria-pressed={picked.includes(s.number)} onclick={() => toggle(s.number)}>Season {s.number}<small>{s.episode_count} {s.episode_count === 1 ? 'episode' : 'episodes'}</small></button>{/each}
			</div>
		{/if}
		{#if saying}
			<form class="why" onsubmit={(e) => { e.preventDefault(); onanswer(false, undefined, reason.trim()); }}>
				<!-- svelte-ignore a11y_autofocus -->
				<label class="hb-find"><input bind:value={reason} autofocus maxlength="300" placeholder="{who} sees this" aria-label="Why not" autocomplete="off" /></label>
				<button type="submit" class="hb-btn" disabled={!reason.trim()}>Send no</button>
			</form>
		{/if}
	{/if}
</article>

<style>
	.rq { min-width: 0; padding: 18px; border-radius: var(--r-c); background: var(--surface-1); font-family: var(--font-ui); scroll-margin-top: 90px; }
	.rq:target { box-shadow: var(--focus-ring); }
	.top { display: flex; align-items: center; gap: 16px; }
	.c { width: 60px; flex: none; }
	.t { flex: 1; min-width: 0; }
	.n { color: var(--text); font: 500 var(--fs-3)/1.3 var(--font-ui); text-decoration: none; overflow-wrap: anywhere; }
	.n:hover { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 3px; }
	.n span { color: var(--text-muted); font-weight: 400; }
	small { display: block; margin-top: 3px; color: var(--text-muted); font: 400 var(--fs-2)/1.45 var(--font-ui); }
	.near { color: var(--text); }
	.size { flex: none; color: var(--text-muted); font: 400 var(--fs-2)/1.3 var(--font-ui); }
	.acts { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 10px 16px; margin-top: 14px; }
	.how, .say { display: flex; flex-wrap: wrap; gap: 8px; }
	.say { margin-inline-start: auto; }
	select { max-width: 100%; height: 40px; padding: 0 12px; border: 0; border-radius: var(--r-b); background: var(--surface-2); color: var(--text); font: 400 var(--fs-2)/1.2 var(--font-ui); cursor: pointer; }
	select:hover { background: var(--surface-3); }
	.seas { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 12px; }
	.seas button { min-height: 46px; padding: 5px 13px; border: 0; border-radius: var(--r-b); background: var(--surface-2); color: var(--text-muted); font: 400 var(--fs-2)/1.25 var(--font-ui); text-align: center; cursor: pointer; }
	.seas small { margin: 0; font-size: var(--fs-1); }
	.seas button[aria-pressed='true'] { background: var(--accent-soft); color: var(--text); }
	.why { display: flex; justify-content: flex-end; gap: 8px; margin-top: 12px; }
	.why .hb-find { width: min(460px, 100%); height: 40px; background: var(--surface-2); }
	select:focus-visible, .seas button:focus-visible, .n:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	@media (max-width: 767px) {
		.rq { padding: 14px; }
		.top { align-items: flex-start; }
		.how, .say { width: 100%; }
		.how select { flex: 1 1 130px; height: 44px; }
		.say .hb-btn { flex: 1 1 auto; }
		.why .hb-find { height: 44px; }
	}
</style>
