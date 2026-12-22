<!-- Harbor's Tidy tab: clean-ups pulled together from what the Library already
     knows (better copies wanted, gaps, missing posters, missing subtitles, the
     bin). Tidy only ever suggests: every button opens the HolyArrs tool that
     does the job, and nothing is removed without a tap there.
     Tide look: redesign 4, batch 8. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import type { TitleView } from '#lib/core/types.ts';
	import { libraryGrid } from '#lib/mediafiles/index.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { bestHeight, lowQuality, noPoster, tidyItems } from './shelves.ts';
	import HarborSavers from './HarborSavers.svelte';
	import HarborTide from './HarborTide.svelte';
	import HarborTitle from './HarborTitle.svelte';

	let titles = $state<TitleView[]>([]);
	let loaded = $state(false);
	let failed = $state(false);
	let missingSubs = $state<number | null>(null);
	let binned = $state<number | null>(null);
	const manage = $derived(session.can('manage_library') && !session.kid);
	const items = $derived(tidyItems({ titles, missingSubs, binned }));
	const posterless = $derived(titles.filter(noPoster).slice(0, 24));
	// Movies only in DVD quality or worse, best-loved first. "Find better
	// copies" is the same search as a title's own Search button, so it follows
	// the movie's quality rule (1080p at most).
	const lowq = $derived(lowQuality(titles));
	let showAllLow = $state(false);
	let looking = $state<Record<number, boolean>>({});
	async function findBetter(list: TitleView[]) {
		let failedN = 0;
		for (const t of list) {
			looking[t.id] = true;
			await api.post(`/titles/${t.id}/search`, {}).catch(() => failedN++);
		}
		toasts.push(failedN ? `Asked Harbor to look for ${list.length - failedN} of ${list.length}. ${failedN} could not start.` : list.length === 1 ? `Harbor is looking for a better copy of ${list[0].name}.` : `Harbor is looking for better copies of all ${list.length}. They show up on the Board as they come in.`, failedN ? 'fail' : 'info');
	}

	onMount(() => {
		void Promise.all([
			libraryGrid().then((t) => (titles = t), () => (failed = true)),
			api.get<{ total?: number }>('/subtitles/missing?limit=1').then((r) => (missingSubs = r.total ?? 0), () => {}),
			api.get<{ files?: unknown[] }>('/holding').then((r) => (binned = r.files?.length ?? 0), () => {})
		]).finally(() => (loaded = true));
	});
	const icon = (k: string): 'trash' | 'subtitle' | 'image' | 'search' | 'sparkle' => (k === 'bin' ? 'trash' : k === 'subs' ? 'subtitle' : k === 'posters' ? 'image' : k.startsWith('gap') ? 'search' : 'sparkle');
	const title = $derived(!manage || !loaded || failed ? 'Tidy' : items.length ? `${items.length === 1 ? 'One thing' : `${items.length} things`} to tidy` : 'Everything looks tidy');
</script>

<section class="tidy" data-testid="harbor-tidy">
	<HarborTitle {title} sub="Nothing is removed or changed until you press it, and removed files wait in the recycle bin." />

	{#if !manage}
		<p class="hb-empty">Only people who look after the library can tidy it.</p>
	{:else if !loaded}
		<p class="hb-empty" aria-busy="true">Looking over the library…</p>
	{:else if failed}
		<div class="hb-empty"><b>Harbor could not read the library just now</b>Try again in a minute.</div>
	{:else if !items.length}
		<p class="hb-note"><Icon name="check" size={18} /><span>Nothing to suggest right now.</span></p>
	{:else}
		<div class="hb-deck">
			{#each items as it (it.key)}
				<div class="hb-row ask">
					<span class="hb-sq" aria-hidden="true"><Icon name={icon(it.key)} size={20} /></span>
					<div class="g"><b>{it.what} <span>{it.count.toLocaleString('en-US')} {it.unit}</span></b><small>{it.why}</small></div>
					<div class="hb-acts"><a class="hb-btn" href={it.href.startsWith('#') ? it.href : to(it.href)}>{it.action}</a></div>
				</div>
			{/each}
		</div>
		{#if lowq.length}
			<section id="low-quality" data-testid="harbor-low-quality">
				<div class="top">
					<h2 class="hb-sect">Low-quality movies<small>{lowq.length}</small></h2>
					<button class="hb-btn y" type="button" onclick={() => findBetter(lowq)}>Find better copies of all</button>
				</div>
				<p class="why">Movies you only have in DVD quality or worse, best-loved first by score and number of votes. Harbor looks for a 1080p copy at most, like your quality rule says.</p>
				<div class="hb-deck">
					{#each showAllLow ? lowq : lowq.slice(0, 12) as t (t.id)}
						<div class="hb-row">
							<a class="g" href={to(`/library/${t.id}`)}><b>{t.name}{#if t.year}<span>{` ${t.year}`}</span>{/if}</b><small>{bestHeight(t)}p{t.score ? `, scored ${t.score.toFixed(1)}` : ''}</small></a>
							<button class="hb-btn" type="button" disabled={looking[t.id]} onclick={() => findBetter([t])}>{looking[t.id] ? 'Looking…' : 'Find better copy'}</button>
						</div>
					{/each}
				</div>
				{#if lowq.length > 12 && !showAllLow}
					<button class="hb-btn q more" type="button" onclick={() => (showAllLow = true)}>Show all {lowq.length}</button>
				{/if}
			</section>
		{/if}
		{#if posterless.length}
			<section id="posters">
				<h2 class="hb-sect">Missing posters<small>{posterless.length}</small></h2>
				<p class="why">Open a title and choose Refresh details from its menu, or pick its match again.</p>
				<ul>
					{#each posterless as t (t.id)}
						<li><a href={to(`/library/${t.id}`)}><HarborTide src="" name={t.name} width={104} /><b>{t.name}</b>{#if t.year}<small>{t.year}</small>{/if}</a></li>
					{/each}
				</ul>
			</section>
		{/if}
	{/if}
	{#if manage && loaded}<HarborSavers />{/if}
</section>

<style>
	.tidy { max-width: 1120px; padding-bottom: 48px; }
	.tidy > :global(.ht) { margin-bottom: 20px; }
	section[id] { scroll-margin-top: 24px; }
	.top { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 0 16px; margin-top: 28px; }
	.top .hb-sect { margin: 0; }
	.why { max-width: 74ch; margin: 4px 0 14px; color: var(--text-muted); font: 400 var(--fs-2)/1.5 var(--font-ui); }
	.more { margin-top: 8px; }
	ul { display: grid; grid-template-columns: repeat(auto-fill, minmax(104px, 1fr)); gap: 18px 16px; margin: 0; padding: 0; list-style: none; }
	li a { display: grid; gap: 2px; max-width: 104px; color: inherit; text-decoration: none; }
	li b { margin-top: 7px; font: 500 var(--fs-2)/1.3 var(--font-ui); overflow-wrap: anywhere; }
	li small { color: var(--text-muted); font: 400 var(--fs-2)/1.3 var(--font-ui); }
	li a:hover b { text-decoration: underline; text-underline-offset: 3px; }
	li a:focus-visible { outline: none; border-radius: var(--r-cover); box-shadow: var(--focus-ring); }
</style>
