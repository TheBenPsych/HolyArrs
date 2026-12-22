<!-- Harbor's Requests (redesign 4, batch 2, Ben 2026-12-21). Its name is a
     sentence that says how things are. First the ones that need your yes, each
     a card with what you would weigh (HarborAskCard); under them every approved
     one tracked like a parcel, with four stops. This replaces the Board. The
     other tabs: what arrived, what was turned down (with "Approve after all"),
     and the people who ask (HarborAskers). ?ask=<id> opens one request's story
     over it (HarborAskStory). HolyArrs's own page stays at ?old=1. -->
<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { page } from '$app/state';
	import { goto, replaceState } from '$app/navigation';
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
	import { parseReqTab, requestsTitle, track, underTitle, weekNote, type ReqTab } from './requests.ts';
	import { ago } from './today.ts';

	const data = createBoardData();
	const getting = createGetting(() => void data.load());
	const fixes = createFixes(() => data.load());
	const approver = $derived(data.approver);

	let tab = $state<ReqTab>(parseReqTab(page.url.searchParams.get('tab')));
	let limit = $state(40);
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
	const moving = $derived([...way, ...today]);
	const problems = $derived(data.manager ? problemItems(data.downloads, data.decisions, titles, now.getTime()) : []);
	const problemOf = (a: Ask) => (a.title_id ? problems.find((p) => p.titleId === a.title_id) : undefined);

	const who = (a: Ask) => a.asked_by?.name || 'Someone';
	const TABS = $derived<{ id: ReqTab; name: string; n?: number }[]>([
		{ id: 'now', name: 'Now', n: approver ? waiting.length : 0 },
		{ id: 'arrived', name: 'Arrived' },
		{ id: 'down', name: 'Turned down' },
		...(approver ? [{ id: 'people' as const, name: 'People' }] : [])
	]);
	const tabHref = (t: ReqTab) => to(t === 'now' ? '/requests' : `/requests?tab=${t}`);
	function setTab(t: ReqTab) {
		tab = t;
		limit = 40;
		replaceState(tabHref(t), page.state);
	}
	// ---------- One request's story, from its address ----------
	const told = $derived(data.asks.find((a) => String(a.id) === page.url.searchParams.get('ask')));
	let shut = $state(0);
	$effect(() => {
		if (told) untrack(() => ((shut = 0), (tab = told.state === 'available' ? 'arrived' : told.state === 'turned_down' ? 'down' : 'now')));
	});
	function closeStory() {
		shut = told?.id ?? 0;
		void goto(tabHref(tab), { reset: false, replace: true });
	}
	const slide = (id: number) => (gliding.keys.includes(`ask-${id}`) ? `tide-ask-${id}` : '');
	const story = (a: Ask) => to(`/requests?ask=${a.id}`);
	const titleHref = (a: Ask) => (a.title_id ? to(`/library/${a.title_id}`) : story(a));
</script>

<svelte:head><title>Requests · Harbor</title></svelte:head>

{#snippet name(a: Ask)}{a.name}{#if a.season_words || a.album_words}{' '}<span>{a.season_words || a.album_words}</span>{/if}{/snippet}

<section class="hr" data-testid="harbor-requests">
	<header class="hb-head">
		<div>
			<h1>{data.loaded ? requestsTitle(waiting.length, approver) : 'Requests'}</h1>
			{#if data.loaded}<p>{underTitle(way.length, today.length)}</p>{/if}
		</div>
		{#if approver && tab === 'now' && waiting.length > 1}<button type="button" class="hb-btn" onclick={() => data.answerSoon(waiting.map((a) => a.id), true)} data-testid="harbor-approve-all"><Icon name="check" size={17} />Approve all {waiting.length}</button>{/if}
	</header>

	<nav class="hb-tabs" aria-label="Requests">
		{#each TABS as t (t.id)}
			<a href={tabHref(t.id)} aria-current={tab === t.id ? 'page' : undefined} onclick={(e) => { if (e.ctrlKey || e.metaKey || e.shiftKey) return; e.preventDefault(); setTab(t.id); }}>{t.name}{#if t.n}<em>{t.n}</em>{/if}</a>
		{/each}
	</nav>

	{#if tab === 'people' && approver}
		<div class="below"><HarborAskers /></div>
	{:else if data.failed && !data.loaded}
		<div class="hb-empty"><b>Harbor could not read the requests</b>{data.failed} <button type="button" class="hb-btn" onclick={() => void data.load()}>Try again</button></div>
	{:else if !data.loaded}
		<p class="hb-empty">Reading the requests…</p>
	{:else if tab === 'now'}
		{#if waiting.length}
			<div class="asks" data-testid="harbor-needs-you">
				{#each waiting as a (a.id)}
					<HarborAskCard ask={a} week={approver ? weekNote(a, data.asks, limitFor(a), now) : { text: '', near: false }} {getting} {now} {approver} onanswer={(yes, how) => data.answerSoon(a.id, yes, how)} />
				{/each}
			</div>
		{/if}
		<h2 class="hb-sect">On the way<small>where each one is now</small></h2>
		{#if moving.length}
			<section class="hb-deck list" data-testid="harbor-request-list">
				{#each moving as a (a.id)}
					{@const c = cardOf.get(a.id)}
					{@const stops = track(a, c, now)}
					{@const bad = stops.some((s) => s.at === 'bad')}
					{@const p = bad ? problemOf(a) : undefined}
					<div class="trk" id="ask-{a.id}">
						<a class="c" href={titleHref(a)} tabindex="-1" aria-hidden="true"><HarborTide src={a.poster} name={a.name} progress={c?.lane === 'coming' ? (c.progress ?? 0) : null} dim={a.state !== 'available' && c?.lane !== 'coming' && c?.lane !== 'inspection'} width={56} move={slide(a.id)} /></a>
						<div class="n"><a href={titleHref(a)}><b>{@render name(a)}</b></a><small>{who(a)}</small></div>
						<ol>
							{#each stops as s, i (i)}<li class={s.at} style:--p={s.progress != null ? `${Math.round(s.progress * 100)}%` : undefined}>{s.label}</li>{/each}
						</ol>
						<div class="act">
							{#if p}<button type="button" class="hb-btn" onclick={() => (open = p)}>Choose a copy</button>
							{:else if bad && a.title_id && data.manager}<a class="hb-btn" href={to(`/library/${a.title_id}?tab=library`)}>Choose a copy</a>
							{:else}<a class="hb-ib" href={story(a)} aria-label="The story of {a.name}" title="Its story"><Icon name="clock" size={19} /></a>{/if}
						</div>
					</div>
				{/each}
			</section>
		{:else}
			<div class="hb-empty"><b>Nothing on the way</b>{approver ? 'Approved requests show up here.' : 'Ask for something on Discover and follow it here.'}</div>
			{#if !approver}<a class="hb-btn y" href={to('/discover')}>Open Discover</a>{/if}
		{/if}
	{:else}
		{@const list = tab === 'arrived' ? here : down}
		{#if list.length}
			<section class="hb-deck below" data-testid="harbor-request-list">
				{#each list.slice(0, limit) as a (a.id)}
					<div class="hb-row ask" id="ask-{a.id}">
						<a class="c" href={titleHref(a)} tabindex="-1" aria-hidden="true"><HarborTide src={a.poster} name={a.name} dim={tab === 'down'} width={50} move={slide(a.id)} /></a>
						<a class="g" href={titleHref(a)}><b>{@render name(a)}</b><small>{who(a)} asked. {tab === 'arrived' ? `Arrived ${ago(a.available_at, now)}` : `Turned down ${ago(a.decided_at, now)}${a.note ? `: ${a.note}` : ''}`}</small></a>
						{#if tab === 'down' && approver}<div class="hb-acts"><button type="button" class="hb-btn" onclick={() => data.answerSoon(a.id, true)}>Approve after all</button></div>
						{:else}<a class="hb-ib" href={story(a)} aria-label="The story of {a.name}" title="Its story"><Icon name="clock" size={19} /></a>{/if}
					</div>
				{/each}
			</section>
			{#if list.length > limit}<button type="button" class="hb-btn more" onclick={() => (limit += 40)}>Show {Math.min(40, list.length - limit)} more</button>{/if}
		{:else}
			<div class="hb-empty">{#if tab === 'arrived'}<b>Nothing has arrived yet</b>Requests move here once they are on Glowfin.{:else}<b>Nothing was turned down</b>A request you say no to waits here, in case you change your mind.{/if}</div>
		{/if}
	{/if}
</section>

{#if told && told.id !== shut}{#key told.id}<HarborAskStory ask={told} card={cardOf.get(told.id)} {now} {approver} onanswer={(yes) => data.answerSoon(told.id, yes)} onclose={closeStory} />{/key}{/if}
<HarborProblemDrawer bind:problem={open} {fixes} />

<style>
	.hr { min-width: 0; padding-bottom: 64px; font-family: var(--font-ui); }
	.below { margin-top: 22px; }
	.asks { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 420px), 1fr)); gap: 16px; margin-top: 22px; }
	/* One card opened to change it: the others keep their own height. */
	.asks:has(:global([aria-expanded='true'])) { align-items: start; }
	.list { padding-block: 4px; }
	.trk { display: grid; grid-template-columns: 56px minmax(150px, 1fr) minmax(0, 2.3fr) auto; gap: 10px 20px; align-items: center; padding: 14px 0; scroll-margin-top: 90px; }
	.trk + .trk { border-top: 1px solid var(--line); }
	.trk .n { min-width: 0; }
	.trk .n a { color: inherit; text-decoration: none; }
	.trk .n a:hover b { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 3px; }
	.trk b { color: var(--text); font: 500 var(--fs-3)/1.3 var(--font-ui); overflow-wrap: anywhere; }
	.trk b span { color: var(--text-muted); font-weight: 400; }
	.trk small { display: block; margin-top: 1px; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.act { min-width: 42px; display: flex; justify-content: flex-end; }
	/* The way it goes: four stops on one line, the line fills between two of them while it downloads. */
	ol { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); margin: 0; padding: 0; list-style: none; }
	li { position: relative; padding: 23px 12px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.35 var(--font-ui); overflow-wrap: anywhere; }
	li::before { content: ''; position: absolute; top: 3px; left: 0; z-index: 1; width: 12px; height: 12px; border-radius: 50%; background: var(--surface-3); }
	li::after { content: ''; position: absolute; top: 8px; left: 12px; right: 0; height: 2px; background: var(--line); }
	li:last-child::after { display: none; }
	li.done::before, li.done::after { background: var(--accent); }
	li.here { color: var(--text); }
	li.here::before { background: var(--accent); box-shadow: 0 0 0 4px var(--accent-soft); }
	li.here::after { background: linear-gradient(to right, var(--accent) var(--p, 0%), var(--line) 0); }
	li.bad { color: var(--fail-text); }
	li.bad::before { background: var(--fail); box-shadow: 0 0 0 4px var(--fail-soft); }
	.more { margin-top: 14px; }
	@media (max-width: 1100px) {
		.trk { grid-template-columns: 56px minmax(0, 1fr) auto; }
		.trk ol { grid-column: 2 / 4; grid-row: 2; }
	}
	@media (max-width: 767px) {
		.trk { grid-template-columns: 52px minmax(0, 1fr) auto; gap: 10px 14px; }
		.trk ol { grid-column: 1 / 4; }
		ol { grid-template-columns: 0.85fr 1fr 1.05fr 1.1fr; }
		li { padding-inline-end: 7px; font-size: var(--fs-1); }
		.hb-tabs { gap: 20px; }
	}
</style>
