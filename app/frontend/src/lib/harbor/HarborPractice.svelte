<!-- Harbor: the practice score (fixer pick 1) and Glowfin's connection
     (fixer pick 2). While Radarr and Sonarr still do the work, Harbor looks
     at each download they sent and works out what it would have picked,
     without downloading anything. Glowfin's helper tries every call it makes
     on Harbor, so no app is switched over blind. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { practiceWords, type LinkTest, type PracticeView } from './media.ts';

	let view = $state<PracticeView | null>(null);
	let failed = $state('');
	let link = $state<LinkTest | null>(null);
	let linkFailed = $state('');
	let busy = $state(false);
	let all = $state(false);

	async function load() {
		failed = '';
		try {
			view = await api.get<PracticeView>('/harbor/practice');
		} catch (e) {
			failed = message(e);
		}
	}
	async function loadLink() {
		linkFailed = '';
		try {
			link = await api.get<LinkTest>('/harbor/media/link-test');
		} catch (e) {
			linkFailed = message(e);
		}
	}
	onMount(() => {
		void load();
		void loadLink();
	});

	async function run() {
		busy = true;
		try {
			const r = await api.post<{ words: string }>('/harbor/practice/run', {});
			toasts.push(r.words, 'ok');
			setTimeout(() => void load(), 60_000);
		} catch (e) {
			toasts.push(message(e), 'fail');
		} finally {
			busy = false;
		}
	}

	const names: Record<string, string> = { movies: 'Movies', shows: 'Shows', anime: 'Anime' };
	const appNames: Record<string, string> = { radarr: 'Radarr', sonarr: 'Sonarr', lidarr: 'Lidarr' };
	const rows = $derived((view?.rows ?? []).slice(0, all ? 150 : 12));
	const when = (s: string) => new Date(s).toLocaleString('en-US', { weekday: 'short', hour: 'numeric', minute: '2-digit' });
</script>

<section class="hb-deck" data-testid="harbor-practice" aria-labelledby="prac-h">
	<div class="hb-dh">
		<h2 id="prac-h">Would Harbor have picked as well?</h2>
		<button type="button" class="hb-btn q" disabled={busy} onclick={() => void run()}><Icon name="refresh" size={17} />Check now</button>
	</div>
	<p class="lead">Every 2 hours Harbor looks at what Radarr and Sonarr downloaded and works out what it would have picked for the same thing. Nothing is downloaded. These are the last 7 days.{view?.note ? ` ${view.note}.` : ''}</p>
	{#if failed}
		<p class="hb-empty">{failed}</p>
	{:else if !view}
		<p class="hb-empty">Loading…</p>
	{:else}
		<div class="three">
			{#each ['movies', 'shows', 'anime'] as k (k)}
				{@const p = view.scores[k]}
				{#if p}
					<div data-testid="practice-{k}">
						<h3><span class="tw-dot {p.state}"></span>{names[k]}</h3>
						<span class="split" aria-hidden="true"><i class="same" style:flex-grow={p.same}></i><i class="better" style:flex-grow={p.better}></i><i class="worse" style:flex-grow={p.worse + p.nothing}></i></span>
						<span class="nums"><span><b>{p.same}</b> same</span><span><b>{p.better}</b> better</span><span class:worse={p.worse + p.nothing > 0}><b>{p.worse + p.nothing}</b> worse</span></span>
						<small>{p.line}</small>
					</div>
				{/if}
			{/each}
		</div>
		{#if rows.length}
			{#each rows as r (r.key)}
				<div class="hb-row pick">
					<div class="g">
						<b>{r.title} {#if r.episode}<span>{r.episode}</span>{/if}</b>
						<small>{appNames[r.app] ?? r.app}: {r.old_name}</small>
						{#if r.harbor && r.result !== 'same'}<small>Harbor: {r.harbor}</small>{/if}
						{#if r.why}<small>{r.why}</small>{/if}
					</div>
					<div class="how {r.result}"><b>{practiceWords[r.result] ?? r.result}</b><small>{when(r.at)}</small></div>
				</div>
			{/each}
			{#if (view.rows?.length ?? 0) > 12}<button type="button" class="hb-btn more" onclick={() => (all = !all)}>{all ? 'Show fewer' : `Show all ${view.rows.length}`}</button>{/if}
		{:else}
			<p class="hb-empty">No downloads to compare yet{view.ran ? ` (last look ${when(view.ran)})` : ''}.</p>
		{/if}
	{/if}
</section>

<section class="hb-deck" data-testid="harbor-glowfin-link" aria-labelledby="gl-h">
	<div class="hb-dh">
		<h2 id="gl-h">Can Glowfin talk to Harbor?</h2>
		<button type="button" class="hb-btn q" onclick={() => void loadLink()}><Icon name="refresh" size={17} />Test again</button>
	</div>
	<p class="lead">Glowfin's helper tries every call its fixers make (Can't find, missing episodes, arrivals, specials) on Harbor. When an app moves over, the helper follows by itself.</p>
	{#if linkFailed}
		<p class="hb-empty">{linkFailed}</p>
	{:else if !link}
		<p class="hb-empty">Testing…</p>
	{:else}
		<div class="three">
			{#each Object.entries(link.apps) as [app, a] (app)}
				<div data-testid="link-{app}">
					<h3><span class="tw-dot" class:red={!a.ok}></span>{appNames[app] ?? app}</h3>
					<small>Glowfin uses {a.by === 'harbor' ? 'Harbor' : `the old ${appNames[app] ?? app}`}{a.note ? `. ${a.note}` : ''}</small>
					<ul>{#each a.checks as c (c.name)}<li class:bad={!c.ok}><Icon name={c.ok ? 'check' : 'x'} size={16} />{c.name}{c.note ? `: ${c.note}` : ''}</li>{/each}</ul>
				</div>
			{/each}
		</div>
	{/if}
</section>

<style>
	.lead { max-width: 76ch; margin: 0 0 16px; color: var(--text-muted); font: 400 var(--fs-2)/1.45 var(--font-ui); }
	.three { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 18px 32px; padding-bottom: 14px; }
	.three > div { min-width: 0; }
	h3 { display: flex; align-items: center; gap: 9px; margin: 0; color: var(--text); font: 500 var(--fs-3)/1.35 var(--font-ui); }
	small { display: block; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); overflow-wrap: anywhere; }
	/* Same, better and worse as parts of one line of water. */
	.split { display: flex; gap: 2px; height: 6px; margin: 12px 0 8px; border-radius: var(--r-s); background: var(--surface-3); overflow: hidden; }
	.split i { flex: 0 1 0; background: var(--line-strong); }
	.split .better { background: var(--accent); }
	.split .worse { background: var(--fail); }
	.nums { display: flex; flex-wrap: wrap; gap: 2px 14px; margin-bottom: 4px; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.nums b { color: var(--text); font-weight: 500; }
	.nums .worse b { color: var(--fail-text); }
	.three + .hb-row { border-top: 1px solid var(--line); }
	.pick { align-items: flex-start; }
	.how { flex: none; width: 150px; text-align: end; }
	.how b { color: var(--text-muted); }
	.how:is(.better) b { color: var(--accent-text); }
	.how:is(.worse, .nothing) b { color: var(--fail-text); }
	.more { margin: 8px 0 6px; }
	ul { display: grid; gap: 5px; margin: 10px 0 0; padding: 0; list-style: none; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	li { display: flex; align-items: flex-start; gap: 8px; }
	li :global(svg) { flex: none; margin-top: 2px; color: var(--accent-text); }
	li.bad :global(svg), li.bad { color: var(--fail-text); }
	@media (max-width: 767px) {
		.three { grid-template-columns: minmax(0, 1fr); }
		.pick { flex-wrap: wrap; gap: 4px; }
		.pick .g { flex-basis: 100%; }
		.how { display: flex; align-items: baseline; gap: 10px; width: auto; text-align: start; }
	}
</style>
