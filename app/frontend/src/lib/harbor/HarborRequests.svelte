<!-- Angler's Requests (picked by Ben). Its name is a sentence that says how
     things are. Needs your yes: one card a request, with what you would weigh
     (HarborAskCard). On its way: one card each with its four steps. Then what
     arrived, what was turned down (with "Yes after all") and the people who ask
     (HarborAskers); the menu holds the lists, so there are no tabs. ?ask=<id>
     opens one request's story over it (HarborAskStory). HolyArrs's own page
     stays at ?old=1. -->
<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import Icon from '#lib/ui/Icon.svelte';
	import { api } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import type { Ask, TitleView } from '#lib/core/types.ts';
	import { libraryGrid } from '#lib/mediafiles/index.ts';
	import HarborAskCard from './HarborAskCard.svelte';
	import HarborAskStory from './HarborAskStory.svelte';
	import HarborAskers from './HarborAskers.svelte';
	import HarborProblemDrawer from './HarborProblemDrawer.svelte';
	import HarborTide from './HarborTide.svelte';
	import { problemItems, type ProblemItem } from './activity.ts';
	import { sameDay } from './board.ts';
	import { createBoardData } from './board-data.svelte.ts';
	import { createFixes } from './fixes.svelte.ts';
	import { createGetting } from './getting.svelte.ts';
	import { gliding } from './glide.svelte.ts';
	import { parseReqTab, requestsTitle, wayOf, wayTitle, weekNote, type ReqTab } from './requests.ts';
	import { ago } from './today.ts';

	const data = createBoardData();
	const getting = createGetting(() => void data.load());
	const fixes = createFixes(() => data.load());
	const approver = $derived(data.approver);

	const told = $derived(data.asks.find((a) => String(a.id) === page.url.searchParams.get('ask')));
	/** The list in the address; a link to one request opens the list it is on. */
	const tab = $derived<ReqTab>(told ? (told.state === 'available' ? 'arrived' : told.state === 'turned_down' ? 'down' : told.state === 'asked' ? 'now' : 'way') : parseReqTab(page.url.searchParams.get('tab')));
	let limit = $state(40);
	// The menu opens the other lists: each starts at its top.
	$effect(() => {
		void tab;
		limit = 40;
	});
	let titles = $state.raw(new Map<number, TitleView>());
	let open = $state<ProblemItem | null>(null);

	// ---------- Weekly limits, for "Jake's fourth of 5" ----------
	type L = { user_id: number; movies_per_week: number | null; shows_per_week: number | null; music_per_week: number | null; no_limit: boolean };
	type House = { movies_per_week: number; shows_per_week?: number; music_per_week?: number };
	let limits = $state.raw(new Map<number, L>());
	let house = $state.raw<House | null>(null);
	function limitFor(a: Ask): number {
		const own = a.asked_by ? limits.get(a.asked_by.id) : undefined;
		if (own?.no_limit) return 0;
		const k = a.kind === 'show' ? 'shows_per_week' : a.kind === 'artist' ? 'music_per_week' : 'movies_per_week';
		return own?.[k] ?? house?.[k] ?? 0;
	}

	onMount(() => {
		void data.load();
		if (session.can('users')) {
			void api.get<{ limits: L[] }>('/ask-limits').then((r) => (limits = new Map((r.limits ?? []).map((x) => [x.user_id, x]))), () => {});
			void api.get<House>('/settings/asks').then((r) => (house = r), () => {});
		}
		// Only to name what a stuck download is; the page does not wait for it.
		if (data.manager) void libraryGrid().then((ts) => (titles = new Map(ts.map((t) => [t.id, t]))), () => {});
	});

	const now = $derived(data.now);
	const waiting = $derived(data.asks.filter((a) => a.state === 'asked').sort((x, y) => Date.parse(x.asked_at) - Date.parse(y.asked_at)));
	const cardOf = $derived(new Map(data.cards.filter((c) => c.askId != null).map((c) => [c.askId!, c])));
	const PLACE = { trouble: 0, inspection: 1, coming: 2, looking: 3, out: 4 };
	const placeOf = (a: Ask) => {
		const c = cardOf.get(a.id);
		if (c?.trouble || (!c && a.problem)) return PLACE.trouble;
		if (c?.lane === 'inspection') return PLACE.inspection;
		if (c?.lane === 'coming') return PLACE.coming;
		return c?.notOut || a.step?.kind === 'not_out' ? PLACE.out : PLACE.looking;
	};
	/** Approved and not here yet: stuck first, then the closest to landing. */
	const way = $derived(
		data.asks
			.filter((a) => a.state === 'approved')
			.map((a) => ({ a, p: placeOf(a), eta: cardOf.get(a.id)?.eta ?? Infinity }))
			.sort((x, y) => x.p - y.p || x.eta - y.eta || Date.parse(y.a.decided_at ?? y.a.asked_at) - Date.parse(x.a.decided_at ?? x.a.asked_at))
			.map((x) => x.a)
	);
	const here = $derived(data.asks.filter((a) => a.state === 'available').sort((x, y) => Date.parse(y.available_at ?? '') - Date.parse(x.available_at ?? '')));
	const today = $derived(here.filter((a) => a.available_at && sameDay(new Date(a.available_at), now)));
	const down = $derived(data.asks.filter((a) => a.state === 'turned_down').sort((x, y) => Date.parse(y.decided_at ?? '') - Date.parse(x.decided_at ?? '')));
	const before = $derived(here.filter((a) => !today.includes(a)));
	const problems = $derived(data.manager ? problemItems(data.downloads, data.decisions, titles, now.getTime()) : []);
	const problemOf = (a: Ask) => (a.title_id ? problems.find((p) => p.titleId === a.title_id) : undefined);

	const who = (a: Ask) => a.asked_by?.name || 'Someone';
	const heading = $derived(
		{
			now: requestsTitle(waiting.length, approver),
			way: wayTitle(way.length),
			arrived: today.length ? `${today.length} arrived today` : 'Arrived',
			down: 'Turned down',
			people: 'Who can ask'
		}[tab]
	);
	/** Nothing waits, or this person only asks: what is on its way shows on the first page too. */
	const wayHere = $derived(tab === 'way' || (tab === 'now' && (!approver || !waiting.length)));
	const tabHref = (t: ReqTab) => to(t === 'now' ? '/requests' : `/requests?tab=${t}`);
	// ---------- One request's story, from its address ----------
	let shut = $state(0);
	$effect(() => {
		if (told) untrack(() => (shut = 0));
	});
	function closeStory() {
		shut = told?.id ?? 0;
		void goto(tabHref(tab), { reset: false, replace: true });
	}
	const slide = (id: number) => (gliding.keys.includes(`ask-${id}`) ? `tide-ask-${id}` : '');
	const story = (a: Ask) => to(`/requests?ask=${a.id}`);
	const titleHref = (a: Ask) => (a.title_id ? to(`/library/${a.title_id}`) : story(a));
</script>

<svelte:head><title>Requests · Angler</title></svelte:head>

{#snippet name(a: Ask)}{a.name}{#if a.season_words || a.album_words}{' '}<span>{a.season_words || a.album_words}</span>{/if}{/snippet}

{#snippet done(list: Ask[])}
	<section class="hb-deck" data-testid="harbor-request-list">
		{#each list as a (a.id)}
			<div class="hb-row" class:ask={tab === 'down' && approver} id="ask-{a.id}">
				<a class="c" href={titleHref(a)} tabindex="-1" aria-hidden="true"><HarborTide src={a.poster} name={a.name} dim={tab === 'down'} width={50} move={slide(a.id)} /></a>
				<a class="g" href={titleHref(a)}><b>{@render name(a)}</b><small>{who(a)} asked. {tab === 'arrived' ? `Arrived ${ago(a.available_at, now)}` : `Turned down ${ago(a.decided_at, now)}${a.note ? `: ${a.note}` : ''}`}</small></a>
				{#if tab === 'down' && approver}<div class="hb-acts"><button type="button" class="hb-btn" onclick={() => data.answerSoon(a.id, true)}>Yes after all</button></div>
				{:else}<a class="hb-ib" href={story(a)} aria-label="The story of {a.name}" title="Its story"><Icon name="clock" size={19} /></a>{/if}
			</div>
		{/each}
	</section>
{/snippet}

<section class="hr" data-testid="harbor-requests">
	<header class="hb-head">
		<h1>{data.loaded || tab === 'people' ? heading : 'Requests'}</h1>
		{#if approver && tab === 'now' && data.loaded}
			<div class="hb-links">
				{#if waiting.length > 1}<button type="button" class="hb-btn" onclick={() => data.answerSoon(waiting.map((a) => a.id), true)} data-testid="harbor-approve-all">Yes to all {waiting.length}</button>{/if}
				<a class="hb-btn" href={tabHref('people')}>Who can ask</a>
			</div>
		{/if}
	</header>

	{#if tab === 'people' && approver}
		<HarborAskers />
	{:else if data.failed && !data.loaded}
		<div class="hb-empty"><b>Angler could not read the requests</b>{data.failed} <button type="button" class="hb-btn" onclick={() => void data.load()}>Try again</button></div>
	{:else if !data.loaded}
		<p class="hb-empty">Reading the requests…</p>
	{:else if tab === 'now' || tab === 'way'}
		{#if tab === 'now' && waiting.length}
			<div class="asks" data-testid="harbor-needs-you">
				{#each waiting as a (a.id)}
					<HarborAskCard ask={a} week={approver ? weekNote(a, data.asks, limitFor(a), now) : { text: '', near: false }} {getting} {now} {approver} onanswer={(yes, how, note) => data.answerSoon(a.id, yes, how, note)} />
				{/each}
			</div>
		{:else if tab === 'now' && approver && way.length}
			<p class="calm">New ones show up here. This is what is on its way.</p>
		{/if}
		{#if wayHere && way.length}
			{#if tab === 'now' && !approver && waiting.length}<h2 class="hb-sect">On its way</h2>{/if}
			<div class="ways" data-testid="harbor-request-list">
				{#each way as a (a.id)}
					{@const c = cardOf.get(a.id)}
					{@const steps = wayOf(a, c, now)}
					{@const at = steps.find((x) => x.at === 'bad') ?? steps.findLast((x) => x.at === 'here')}
					{@const p = at?.at === 'bad' ? problemOf(a) : undefined}
					<article class="wy" id="ask-{a.id}">
						<div class="top">
							<a class="c" href={titleHref(a)} tabindex="-1" aria-hidden="true"><HarborTide src={a.poster} name={a.name} dim={c?.lane !== 'coming' && c?.lane !== 'inspection'} width={46} move={slide(a.id)} /></a>
							<div class="n"><a href={titleHref(a)}><b>{@render name(a)}</b></a><small class:bad={at?.at === 'bad'}>{at ? [at.name, at.sub].filter(Boolean).join(': ') : ''}</small></div>
							{#if p}<button type="button" class="hb-btn" onclick={() => (open = p)}>Choose a copy</button>
							{:else if at?.at === 'bad' && a.title_id && data.manager}<a class="hb-btn" href={to(`/library/${a.title_id}?tab=library`)}>Choose a copy</a>
							{:else}<a class="hb-ib" href={story(a)} aria-label="More about {a.name}" title="Its story, and more to do"><Icon name="more" size={20} /></a>{/if}
						</div>
						<ol>
							{#each steps as x, i (i)}<li class={x.at}><b>{x.name}</b>{#if x.sub}<small>{x.sub}</small>{/if}{#if x.progress}<i style:--v="{Math.round(x.progress * 100)}%"></i>{/if}</li>{/each}
						</ol>
					</article>
				{/each}
			</div>
		{/if}
		{#if !way.length && (tab === 'way' || !waiting.length)}
			<div class="hb-empty"><b>{tab === 'way' ? 'Nothing right now' : 'All caught up'}</b>{approver ? 'New requests show up here, and what you say yes to is under On its way.' : 'Ask for something in Find and follow it here.'}</div>
			{#if !approver}<a class="hb-btn y" href={to('/discover')}>Open Find</a>{/if}
		{/if}
	{:else if tab === 'arrived'}
		{#if today.length}<h2 class="hb-sect first">Today</h2>{@render done(today)}{/if}
		{#if before.length}<h2 class="hb-sect" class:first={!today.length}>Before today</h2>{@render done(before.slice(0, limit))}{/if}
		{#if before.length > limit}<button type="button" class="hb-btn more" onclick={() => (limit += 40)}>Show {Math.min(40, before.length - limit)} more</button>{/if}
		{#if !here.length}<div class="hb-empty"><b>Nothing has arrived yet</b>Requests move here once they are on Glowfin.</div>{/if}
	{:else}
		{#if down.length}{@render done(down.slice(0, limit))}
		{:else}<div class="hb-empty"><b>Nothing was turned down</b>A request you say no to waits here, in case you change your mind.</div>{/if}
		{#if down.length > limit}<button type="button" class="hb-btn more" onclick={() => (limit += 40)}>Show {Math.min(40, down.length - limit)} more</button>{/if}
	{/if}
</section>

{#if told && told.id !== shut}{#key told.id}<HarborAskStory ask={told} card={cardOf.get(told.id)} {now} {approver} onanswer={(yes) => data.answerSoon(told.id, yes)} onclose={closeStory} />{/key}{/if}
<HarborProblemDrawer bind:problem={open} {fixes} />

<style>
	.hr { min-width: 0; padding-bottom: 64px; font-family: var(--font-ui); }
	.asks { display: grid; gap: 12px; }
	.calm { margin: -10px 0 20px; color: var(--text-muted); font: 400 var(--fs-3)/1.45 var(--font-ui); }
	.first { margin-top: 0; }
	.more { margin-top: 14px; }
	.ways { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 400px), 1fr)); gap: 12px; align-items: stretch; }
	.wy { min-width: 0; padding: 18px; border-radius: var(--r-c); background: var(--surface-1); scroll-margin-top: 90px; }
	.wy:target { box-shadow: var(--focus-ring); }
	.top { display: flex; align-items: center; gap: 14px; }
	.top .c { width: 46px; flex: none; }
	.n { flex: 1; min-width: 0; }
	.n a { color: inherit; text-decoration: none; }
	.n a:hover b { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 3px; }
	.n a:focus-visible { outline: none; border-radius: var(--r-s); box-shadow: var(--focus-ring); }
	.wy b { font: 500 var(--fs-3)/1.3 var(--font-ui); overflow-wrap: anywhere; }
	.wy b span { color: var(--text-muted); font-weight: 400; }
	.wy small { display: block; margin-top: 2px; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); overflow-wrap: anywhere; }
	.wy small.bad, li.bad small { color: var(--fail-text); }
	/* The four steps, one under the other, joined by a line that is lit as far as it got. */
	ol { margin: 18px 0 0; padding: 0; list-style: none; }
	li { --c: var(--ok); position: relative; min-height: 46px; padding: 0 0 14px 38px; }
	li:last-child { min-height: 0; padding-bottom: 0; }
	li::before { content: ''; position: absolute; left: 7px; top: 3px; z-index: 1; width: 14px; height: 14px; border-radius: 50%; background: var(--c); }
	li:not(:last-child)::after { content: ''; position: absolute; left: 13px; top: 12px; bottom: -8px; width: 2px; background: var(--surface-3); }
	li.done:not(:last-child)::after { background: var(--ok); }
	li.here::before { box-shadow: 0 0 0 4px var(--ok-soft); }
	li.todo { --c: var(--surface-3); }
	li.todo b { color: var(--text-muted); }
	li.bad { --c: var(--fail); }
	li.bad::before { box-shadow: 0 0 0 4px var(--fail-soft); }
	li i { display: block; max-width: 280px; height: 5px; margin-top: 8px; overflow: hidden; border-radius: var(--r-pill); background: var(--surface-3); }
	li i::after { content: ''; display: block; width: var(--v); height: 100%; border-radius: var(--r-pill); background: var(--ok); }
	@media (max-width: 767px) { .wy { padding: 16px; } .top { flex-wrap: wrap; } .top > .hb-btn { width: 100%; } }
</style>
