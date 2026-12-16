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

	const names: Record<string, string> = { movies: 'Movies (Radarr)', shows: 'Shows (Sonarr)', anime: 'Anime (Sonarr)' };
	const appNames: Record<string, string> = { radarr: 'Radarr', sonarr: 'Sonarr', lidarr: 'Lidarr' };
	const rows = $derived((view?.rows ?? []).slice(0, all ? 150 : 12));
	const when = (s: string) => new Date(s).toLocaleString('en-US', { weekday: 'short', hour: 'numeric', minute: '2-digit' });
</script>

<section class="hm-card hp" data-testid="harbor-practice">
	<div class="hm-card-h">
		<h2>Practice score</h2>
		<button type="button" class="hm-btn hm-small" disabled={busy} onclick={() => void run()}><Icon name="refresh" size={14} />Check now</button>
	</div>
	<div class="hp-in">
		<p class="hm-note">Every 2 hours Harbor looks at what Radarr and Sonarr downloaded and works out what it would have picked for the same thing. Nothing is downloaded. Last 7 days:</p>
		{#if failed}
			<p class="hm-empty">{failed}</p>
		{:else if !view}
			<p class="hm-note">Loading…</p>
		{:else}
			<div class="hm-kc hp-kc">
				{#each ['movies', 'shows', 'anime'] as k (k)}
					{@const p = view.scores[k]}
					{#if p}
						<div class="hm-k" data-testid="practice-{k}">
							<div class="hm-kh"><b>{names[k]}</b><span class="hm-dot" class:amber={p.state === 'amber'} class:red={p.state === 'red'} class:grey={p.state === 'grey'}></span></div>
							<span class="hp-nums"><span><b>{p.same}</b> same</span><span class="ok"><b>{p.better}</b> better</span><span class="bad"><b>{p.worse + p.nothing}</b> worse</span></span>
							<span class="hm-ln">{p.line}</span>
						</div>
					{/if}
				{/each}
			</div>
			{#if view.note}<p class="hm-note">{view.note}.</p>{/if}
			{#if rows.length}
				<ul class="hp-rows">
					{#each rows as r (r.key)}
						<li class="hp-r {r.result}">
							<span class="hp-tag">{practiceWords[r.result] ?? r.result}</span>
							<span class="hp-t"><b>{r.title}</b>{r.episode ? ` · ${r.episode}` : ''} <span class="hp-when">{when(r.at)}</span></span>
							<span class="hp-l">{appNames[r.app] ?? r.app}: {r.old_name}</span>
							{#if r.harbor && r.result !== 'same'}<span class="hp-l">Harbor: {r.harbor}</span>{/if}
							{#if r.why}<span class="hp-l hp-why">{r.why}</span>{/if}
						</li>
					{/each}
				</ul>
				{#if (view.rows?.length ?? 0) > 12}<button type="button" class="hm-link hm-small" onclick={() => (all = !all)}>{all ? 'Show fewer' : `Show all ${view.rows.length}`}</button>{/if}
			{:else}
				<p class="hm-note">No downloads to compare yet{view.ran ? ` (last look ${when(view.ran)})` : ''}.</p>
			{/if}
		{/if}
	</div>
</section>

<section class="hm-card hp" data-testid="harbor-glowfin-link">
	<div class="hm-card-h">
		<h2>Glowfin's connection</h2>
		<button type="button" class="hm-btn hm-small" onclick={() => void loadLink()}><Icon name="refresh" size={14} />Test again</button>
	</div>
	<div class="hp-in">
		<p class="hm-note">Glowfin's helper tries every call its fixers make (Can't find, missing episodes, arrivals, specials) on Harbor's Radarr, Sonarr and Lidarr addresses. When an app is switched over, the helper follows by itself.</p>
		{#if linkFailed}
			<p class="hm-empty">{linkFailed}</p>
		{:else if !link}
			<p class="hm-note">Testing…</p>
		{:else}
			<div class="hm-kc hp-kc">
				{#each Object.entries(link.apps) as [app, a] (app)}
					<div class="hm-k" data-testid="link-{app}">
						<div class="hm-kh"><b>{appNames[app] ?? app}</b><span class="hm-dot" class:red={!a.ok}></span></div>
						<span class="hm-ln">Glowfin uses: <b>{a.by === 'harbor' ? 'Harbor' : `${appNames[app] ?? app} (old)`}</b></span>
						{#if a.note}<span class="hm-ln">{a.note}</span>{/if}
						{#each a.checks as c (c.name)}
							<span class="hm-ln hp-c" class:bad={!c.ok}><Icon name={c.ok ? 'check' : 'x'} size={13} />{c.name}{c.note ? `: ${c.note}` : ''}</span>
						{/each}
					</div>
				{/each}
			</div>
		{/if}
	</div>
</section>

<style>
	.hp-in { padding: 14px 18px; display: flex; flex-direction: column; gap: 12px; }
	.hp-kc { grid-template-columns: repeat(3, minmax(0, 1fr)); }
	.hp-nums { display: flex; gap: 12px; font-size: var(--fs-2); color: var(--text-muted); }
	.hp-nums b { color: var(--text); font-weight: 600; font-size: var(--fs-3); }
	.hp-nums .ok b { color: var(--ok); }
	.hp-nums .bad b { color: var(--fail); }
	.hp-rows { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; }
	.hp-r { display: flex; flex-direction: column; gap: 2px; padding: 9px 0; border-top: 1px solid var(--line); min-width: 0; }
	.hp-r:first-child { border-top: 0; }
	.hp-tag { align-self: flex-start; font-size: var(--fs-1); font-weight: 600; padding: 1px 8px; border-radius: var(--r-pill); background: var(--surface-2, var(--surface-1)); border: 1px solid var(--line); }
	.hp-r.better .hp-tag, .hp-r.same .hp-tag { color: var(--ok); border-color: color-mix(in srgb, var(--ok) 40%, transparent); }
	.hp-r.worse .hp-tag, .hp-r.nothing .hp-tag { color: var(--fail); border-color: color-mix(in srgb, var(--fail) 40%, transparent); }
	.hp-t { font-size: var(--fs-2); }
	.hp-when { color: var(--text-muted); font-size: var(--fs-1); }
	.hp-l { font-size: var(--fs-1); color: var(--text-muted); overflow-wrap: anywhere; }
	.hp-why { font-style: italic; }
	.hp-c { display: flex; gap: 5px; align-items: center; color: var(--ok); }
	.hp-c.bad { color: var(--fail); }
	:global(.hm-dot.grey) { background: var(--text-muted); }
	@media (max-width: 760px) { .hp-kc { grid-template-columns: minmax(0, 1fr); } }
</style>
