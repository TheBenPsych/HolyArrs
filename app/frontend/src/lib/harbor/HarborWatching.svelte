<!-- Tower, Who is watching: the people playing something this minute, how many
     were watching over the last day, week or month, and what each person has
     watched in all. The full list of plays is a page of its own when a media
     server keeps one. -->
<script lang="ts">
	import './harbor-tower.css';
	import { onMount } from 'svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { ago } from '#lib/core/format.ts';
	import type { Watched } from '#lib/mediafiles/index.ts';
	import { playbackSources, refreshPlaybackSources } from '#lib/mediaservers/index.ts';
	import { everyWhileVisible } from './while-visible.ts';
	import HarborTide from './HarborTide.svelte';
	import HarborTitle from './HarborTitle.svelte';
	import HarborTowerChart from './HarborTowerChart.svelte';
	import { mostWatched, watchLine, watchTitle, type NowPlaying } from './tower-page.ts';

	let now = $state<NowPlaying[] | null>(null);
	let servers = $state(1);
	let failed = $state('');
	let past = $state<Watched | null>(null);
	const people = $derived(mostWatched(past?.people ?? []));
	const most = $derived(Math.max(1, ...people.map((p) => p.plays)));

	async function load() {
		try {
			const r = await api.get<{ watching: NowPlaying[] | null; servers: number }>('/media-servers/watching');
			now = r.watching ?? [];
			servers = r.servers;
			failed = '';
		} catch (e) {
			failed = message(e);
		}
	}
	onMount(() => {
		void load();
		void refreshPlaybackSources();
		api.get<Watched>('/library/stats/watched').then((r) => (past = r), () => {});
		return everyWhileVisible(15_000, () => void load());
	});
</script>

<section class="tw" aria-label="Who is watching" data-testid="harbor-watching">
	<HarborTitle title={now ? watchTitle(now.length) : 'Who is watching'} sub="Who, what and on which screen">
		{#snippet actions()}{#if playbackSources.servers.length}<a class="hb-btn" href={to('/activity/playback')}>Every play</a>{/if}{/snippet}
	</HarborTitle>

	{#if failed && !now}
		<div class="hb-empty"><b>Angler could not ask Glowfin</b>{failed}<p><button type="button" class="hb-btn" onclick={() => void load()}>Try again</button></p></div>
	{:else if now && !servers}
		<div class="hb-empty"><b>Glowfin is not linked yet</b>Link it under Settings and this page shows who is watching.<p><a class="hb-btn" href={to('/settings/media-servers')}>Link Glowfin</a></p></div>
	{:else if now?.length}
		<section class="hb-deck">
			<div class="hb-dh"><h2>Now</h2></div>
			{#each now as w, i (i)}
				<div class="hb-row" data-testid="watching-row">
					<span class="c"><HarborTide src={w.poster} name={w.name} width={44} /></span>
					<div class="g"><b>{w.who}: {#if w.title_id}<a href={to(`/library/${w.title_id}`)}>{w.name}</a>{:else}{w.name}{/if}</b><small>{watchLine(w)}</small></div>
					<div class="far"><span class="tw-bar"><i style:width="{Math.max(2, w.percent)}%"></i></span><small>{w.percent}%</small></div>
				</div>
			{/each}
		</section>
	{/if}

	{#if servers}<section class="hb-deck chart"><HarborTowerChart tile="watching" name="Watching" /></section>{/if}

	{#if people.length}
		<section class="hb-deck">
			<div class="hb-dh"><h2>Who watched the most</h2><p>since Angler started counting</p></div>
			{#each people as p (p.key)}
				<div class="hb-row" data-testid="watched-person">
					<div class="g"><b>{p.name}</b><small>{p.line}{p.last ? `, last ${ago(p.last)}` : ''}</small></div>
					<div class="far"><span class="tw-bar"><i style:width="{Math.max(2, (p.plays / most) * 100)}%"></i></span><small>{p.plays.toLocaleString('en-US')} {p.plays === 1 ? 'play' : 'plays'}</small></div>
				</div>
			{/each}
		</section>
	{/if}
</section>

<style>
	.chart { padding: 0; }
	.c { flex: none; width: 44px; }
	a:not(.hb-btn) { color: inherit; text-decoration: none; }
	a:not(.hb-btn):hover { text-decoration: underline; text-underline-offset: 3px; }
	.far { display: grid; grid-template-columns: minmax(0, 1fr) 72px; align-items: center; gap: 14px; flex: 0 1 380px; }
	.far small { margin: 0; text-align: end; font-variant-numeric: tabular-nums; }
	.hb-empty p { margin: 14px 0 0; }
	@media (max-width: 767px) {
		.hb-row { flex-wrap: wrap; }
		.hb-row .g { flex-basis: calc(100% - 70px); }
		.far { flex: 1 1 100%; }
	}
</style>
