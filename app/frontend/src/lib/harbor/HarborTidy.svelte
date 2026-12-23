<!-- Tidy up: four lists that win back room or put something right. Doubles (the
     same thing held twice), movies in DVD quality or worse, titles with no
     poster, and the biggest files with how much the shrinker could save.
     Angler only suggests: it never removes a file from here by itself. What is
     missing, could be better or needs subtitles has a page of its own. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import type { TitleView } from '#lib/core/types.ts';
	import { libraryGrid } from '#lib/mediafiles/index.ts';
	import HarborTide from './HarborTide.svelte';
	import HarborTitle from './HarborTitle.svelte';
	import { bestHeight, biggest, gb, lowQuality, noPoster, readTidyTab, TIDY_TABS, type Double, type Saver } from './shelves.ts';

	const FIRST = 30;
	let titles = $state<TitleView[]>([]);
	let doubles = $state<Double[]>([]);
	let savers = $state<Saver[]>([]);
	let shrinker = $state(false);
	let loaded = $state(false);
	let failed = $state(false);
	let limit = $state(FIRST);
	let busy = $state<Record<number, boolean>>({});

	const manage = $derived(session.can('manage_library') && !session.kid);
	const tab = $derived(readTidyTab(page.url.searchParams.get('show')));
	const byId = $derived(new Map(titles.map((t) => [t.id, t])));
	const low = $derived(lowQuality(titles));
	const bare = $derived(titles.filter(noPoster));
	const big = $derived(biggest(titles, savers));
	const counts = $derived({ doubles: doubles.length, low: low.length, posters: bare.length, big: 0 });
	const free = $derived(savers.reduce((n, s) => n + Math.max(0, s.could_save), 0) + doubles.reduce((n, d) => n + d.spare, 0));
	const sub = $derived(!manage || !loaded || failed ? '' : free > 0 ? `Could free about ${gb(free)}. Nothing changes until you press it` : 'Nothing changes until you press it');
	const total = $derived({ doubles: doubles.length, low: low.length, posters: bare.length, big: big.length }[tab]);

	onMount(() => {
		if (!manage) return;
		void Promise.all([
			libraryGrid().then((t) => (titles = t), () => (failed = true)),
			api.get<{ titles: Saver[]; shrinker: boolean }>('/harbor/space-savers').then((r) => ((savers = r.titles ?? []), (shrinker = r.shrinker)), () => {}),
			api.get<{ doubles: Double[] }>('/harbor/doubles').then((r) => (doubles = r.doubles ?? []), () => {})
		]).finally(() => (loaded = true));
	});
	$effect(() => {
		void tab;
		limit = FIRST;
	});

	// The same search as a title's own button, so it follows the movie's quality rule.
	async function findBetter(list: TitleView[]) {
		let bad = 0;
		for (const t of list) {
			busy[t.id] = true;
			await api.post(`/titles/${t.id}/search`, {}).catch(() => bad++);
		}
		if (list.length > 1) for (const t of list) busy[t.id] = false;
		else setTimeout(() => (busy[list[0].id] = false), 4000);
		toasts.push(bad ? `Asked Angler to look for ${list.length - bad} of ${list.length}. ${bad} could not start.` : list.length === 1 ? `Angler is looking for a better copy of ${list[0].name}.` : `Angler is looking for better copies of all ${list.length}.`, bad ? 'fail' : 'info');
	}
	async function getPoster(t: TitleView) {
		busy[t.id] = true;
		try {
			await api.post(`/titles/${t.id}/refresh`, {});
			titles = await libraryGrid();
			const got = titles.some((x) => x.id === t.id && !noPoster(x));
			toasts.push(got ? `${t.name} has its poster now.` : `No poster for ${t.name} yet. If the title is wrong, open it and pick the right one.`, got ? 'ok' : 'info');
		} catch (e) {
			toasts.push(`Angler could not look for the poster of ${t.name}.`, 'fail', { body: message(e) });
		} finally {
			busy[t.id] = false;
		}
	}
	async function shrink(s: Saver) {
		busy[s.title_id] = true;
		try {
			const r = await api.post<{ files: number }>('/harbor/space-savers/front', { title_id: s.title_id });
			s.asked = true;
			toasts.push(`${s.name}: ${r.files === 1 ? 'its file goes' : `${r.files} files go`} to the front of the shrink line.`, 'info');
		} catch (e) {
			toasts.push(e instanceof Error ? e.message : 'Angler could not ask the shrinker.', 'fail');
		} finally {
			busy[s.title_id] = false;
		}
	}
	const EMPTY = {
		doubles: ['Nothing is held twice', 'When the same movie or episode is here in two files, it shows here.'],
		low: ['Every movie is better than DVD quality', ''],
		posters: ['Every title has its poster', ''],
		big: ['Nothing in the library yet', '']
	} as const;
	const WHY = {
		doubles: 'Open one, keep the copy you want and remove the other. Angler never removes these by itself.',
		low: 'Movies you only have in DVD quality or worse, best loved first. Angler looks for 1080p at most.',
		posters: 'Angler reads the title again and takes the poster it finds. If the title itself is wrong, open it and pick the right one.',
		big: 'Shrinking keeps the picture and makes the file smaller. Files that are already packed small say so.'
	} as const;
</script>

{#snippet art(id: number, name: string)}<a class="c" href={to(`/library/${id}`)} tabindex="-1" aria-hidden="true"><HarborTide src={byId.get(id)?.artwork?.[0]} {name} width={44} /></a>{/snippet}

<section class="tidy" data-testid="harbor-tidy">
	<HarborTitle title="Tidy up" {sub}>
		{#snippet actions()}{#if tab === 'low' && low.length > 1}<button class="hb-btn y" type="button" onclick={() => void findBetter(low)}>Look for better copies of all</button>{/if}{/snippet}
	</HarborTitle>

	{#if !manage}
		<p class="hb-empty">Only people who look after the library can tidy it.</p>
	{:else}
		<nav class="hb-tabs" aria-label="What to tidy">
			{#each TIDY_TABS as t (t.id)}<a href={to(t.id === 'doubles' ? '/library/tidy' : `/library/tidy?show=${t.id}`)} aria-current={tab === t.id ? 'page' : undefined} data-sveltekit-noscroll data-testid="harbor-tidy-{t.id}">{t.name}{#if loaded && counts[t.id]}<span class="n">{counts[t.id].toLocaleString('en-US')}</span>{/if}</a>{/each}
		</nav>

		{#if !loaded}
			<p class="hb-empty" aria-busy="true">Looking over the library…</p>
		{:else if failed}
			<div class="hb-empty"><b>Angler could not read the library just now</b>Try again in a minute.</div>
		{:else if !total}
			<div class="hb-empty"><b>{EMPTY[tab][0]}</b>{EMPTY[tab][1]}</div>
		{:else}
			<p class="why">{WHY[tab]}</p>
			<div class="hb-deck" role="list" aria-label={TIDY_TABS.find((t) => t.id === tab)?.name}>
				{#if tab === 'doubles'}
					{#each doubles.slice(0, limit) as d (`${d.kind}:${d.title_id}:${d.what}`)}
						<div class="hb-row" role="listitem">
							{@render art(d.title_id, d.name)}
							<div class="g">
								<a href={to(`/library/${d.title_id}`)}><b>{d.name}{#if d.what && d.kind === 'copies' && d.what !== 'the movie'}<span>{` ${d.what}`}</span>{/if}</b></a>
								<small title={d.files.map((f) => f.name).join('\n')}>{d.kind === 'titles' ? 'Added twice' : `${d.files.length} copies: ${d.files.map((f) => gb(f.size)).filter(Boolean).join(' and ')}`}</small>
							</div>
							{#if d.kind === 'titles'}<a class="hb-btn" href={to(`/library/${d.other_id}`)}>See the other one</a>{:else}<a class="hb-btn" href={to(`/library/${d.title_id}?tab=library`)}>Choose which to keep</a>{/if}
						</div>
					{/each}
				{:else if tab === 'low'}
					{#each low.slice(0, limit) as t (t.id)}
						<div class="hb-row" role="listitem">
							{@render art(t.id, t.name)}
							<a class="g" href={to(`/library/${t.id}`)}><b>{t.name}{#if t.year}<span>{` ${t.year}`}</span>{/if}</b><small>{bestHeight(t)}p{t.score ? `, scored ${t.score.toFixed(1)}` : ''}</small></a>
							<button class="hb-btn" type="button" disabled={busy[t.id]} onclick={() => void findBetter([t])}>{busy[t.id] ? 'Looking…' : 'Look for better'}</button>
						</div>
					{/each}
				{:else if tab === 'posters'}
					{#each bare.slice(0, limit) as t (t.id)}
						<div class="hb-row" role="listitem">
							{@render art(t.id, t.name)}
							<a class="g" href={to(`/library/${t.id}`)}><b>{t.name}</b><small>{t.year ?? 'No year known'}</small></a>
							<button class="hb-btn" type="button" disabled={busy[t.id]} onclick={() => void getPoster(t)}>{busy[t.id] ? 'Looking…' : 'Get its poster'}</button>
						</div>
					{/each}
				{:else}
					{#each big.slice(0, limit) as b (b.id)}
						{@const s = b.saver}
						<div class="hb-row" role="listitem">
							{@render art(b.id, b.name)}
							<a class="g" href={to(`/library/${b.id}`)}><b>{b.name}</b><small>{gb(b.size)}{s && s.files > 1 ? ` in ${s.files} files` : ''}{s && s.could_save > 0 ? `, about ${gb(s.could_save)} to save` : ''}</small></a>
							{#if !s}<span class="val">Already packed small</span>
							{:else if !s.can_shrink}<a class="hb-btn" href={to(`/library/${b.id}?tab=library`)}>Choose a smaller copy</a>
							{:else if s.asked}<span class="val on">First in line</span>
							{:else}<button class="hb-btn" type="button" disabled={busy[b.id] || !shrinker} title={shrinker ? undefined : "Angler can't reach the shrinker yet"} onclick={() => void shrink(s)}>{busy[b.id] ? 'Asking…' : 'Shrink it first'}</button>{/if}
						</div>
					{/each}
				{/if}
			</div>
			{#if total > limit}<div class="more"><button class="hb-btn" type="button" onclick={() => (limit += 100)}>Show more ({(total - limit).toLocaleString('en-US')} left)</button></div>{/if}
		{/if}
	{/if}
</section>

<style>
	.tidy { min-width: 0; padding-bottom: 64px; font-family: var(--font-ui); color: var(--text); }
	.hb-tabs { margin-bottom: 16px; }
	.n { margin-inline-start: 7px; color: var(--text-muted); font-size: var(--fs-2); font-weight: 400; }
	.why { max-width: 80ch; margin: 0 0 14px; color: var(--text-muted); font: 400 var(--fs-2)/1.5 var(--font-ui); }
	.hb-row .c { width: 44px; }
	.val { flex: none; color: var(--text-muted); font: 400 var(--fs-2)/1.2 var(--font-ui); }
	.val.on { color: var(--accent-text); }
	.more { display: grid; place-items: center; padding-top: 24px; }
	@media (max-width: 767px) {
		.hb-row { flex-wrap: wrap; }
		.g { flex-basis: calc(100% - 64px); }
		.hb-row > :is(.hb-btn, .val) { margin-inline-start: 59px; }
		.hb-row > .hb-btn { flex: 1; }
	}
</style>
