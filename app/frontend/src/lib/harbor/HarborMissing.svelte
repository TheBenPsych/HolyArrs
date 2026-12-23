<!-- Harbor's Missing page (redesign 3, part 2; redrawn in redesign 4, batch 4).
     Everything not here yet, from every kind, in one list, and a name that
     says how much that is. Tabs: Missing, Specials, Could be better (here, but
     below the quality rule) and Waiting to come out. Covers are grey because
     nothing of it is here. Each row says when it came out, when Harbor last
     looked and why that found nothing, with a Look now button. It replaces the
     missing-episode pages of the old apps. -->
<script lang="ts">
	import HarborTide from './HarborTide.svelte';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import Icon from '#lib/ui/Icon.svelte';
	import Menu, { type MenuItem } from '#lib/ui/Menu.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { live } from '#lib/core/live.svelte.ts';
	import type { TitleView } from '#lib/core/types.ts';
	import { libraryGrid } from '#lib/mediafiles/index.ts';
	import type { MangaView } from './manga.ts';
	import { shelfOf, type ShelfId } from './shelves.ts';
	import { KIND_NAME, MISSING_TAB_NAME, lastLookWords, missingTitle, readMissingTab, whenWords, type MissingRow, type MissingTab } from './library.ts';

	const PAGE = 100;

	let betterCut = $state(false);
	let rows = $state<MissingRow[]>([]);
	let titles = $state(new Map<number, TitleView>());
	let manga = $state<MangaView | null>(null);
	let loaded = $state(false);
	let failed = $state('');
	let looking = $state(new Set<number>());
	let lookingAll = $state(false);
	let limit = $state(PAGE);

	const params = $derived(page.url.searchParams);
	const tab = $derived<MissingTab>(readMissingTab(params.get('tab')));
	const kindParam = $derived(params.get('only'));
	const kind = $derived<ShelfId | 'all'>((['movie', 'show', 'anime', 'artist', 'manga'] as string[]).includes(kindParam ?? '') ? (kindParam as ShelfId) : 'all');

	interface Line {
		key: string;
		tab: MissingTab;
		id: number;
		kind: ShelfId;
		name: string;
		art?: string;
		what: string;
		when: string;
		look: string;
		href: string;
		manga?: boolean;
	}

	const lines = $derived.by<Line[]>(() => {
		const out: Line[] = [];
		for (const r of rows) {
			const t = titles.get(r.title_id);
			if (!t) continue;
			const k = shelfOf(t);
			if (!k) continue;
			out.push({
				key: `${r.tab}-${r.title_id}`,
				tab: r.tab,
				id: t.id,
				kind: k,
				name: t.name,
				art: t.artwork?.[0],
				what: r.what || (t.kind === 'movie' && t.year ? String(t.year) : ''),
				when: whenWords(t.kind, r.aired_at),
				look: lastLookWords(r),
				href: to(`/library/${t.id}`)
			});
		}
		// Manga volumes or chapters with gaps count as missing too.
		for (const s of manga?.series ?? []) {
			if (!s.gaps?.length) continue;
			out.push({ key: `manga-${s.series}`, tab: 'missing', id: 0, kind: 'manga', name: s.series, what: `${s.gaps.length} ${s.gaps.length === 1 ? 'gap' : 'gaps'}`, when: '', look: 'Angler fills gaps from a second site', href: to(`/library/manga?q=${encodeURIComponent(s.series)}`), manga: true });
		}
		return out;
	});
	const tabOf = (l: Line) => l.tab;
	const tabCounts = $derived(
		(['missing', 'specials', 'better', 'waiting'] as MissingTab[]).reduce((m, x) => ((m[x] = lines.filter((l) => tabOf(l) === x).length), m), {} as Record<MissingTab, number>)
	);
	const inTab = $derived(lines.filter((l) => tabOf(l) === tab));
	const kindsHere = $derived((['movie', 'show', 'anime', 'artist', 'manga'] as ShelfId[]).filter((k) => inTab.some((l) => l.kind === k)));
	// Could be better has its own line in the menu.
	const TABS: MissingTab[] = ['missing', 'specials', 'waiting'];
	const UNDER: Record<MissingTab, string> = {
		missing: 'Angler keeps looking by itself, every few hours',
		specials: 'Angler hunts story specials by itself, there is nothing you need to do',
		better: 'These are here, but below what their quality rule asks for',
		waiting: 'Each one comes in by itself once it is out'
	};
	const lower = (x: string) => x.charAt(0).toLowerCase() + x.slice(1);
	const facts = (l: Line) => (l.what ? [l.what, lower(l.when)].filter(Boolean).join(', ') : l.when);
	const shown = $derived(inTab.filter((l) => kind === 'all' || l.kind === kind));

	async function load() {
		try {
			const [m, ts] = await Promise.all([api.get<{ rows: MissingRow[]; better_cut?: boolean }>('/harbor/missing'), libraryGrid()]);
			rows = m.rows ?? [];
			betterCut = !!m.better_cut;
			titles = new Map(ts.map((t) => [t.id, t]));
			failed = '';
		} catch (e) {
			failed = message(e);
		} finally {
			loaded = true;
		}
	}
	onMount(() => {
		void load();
		void api.get<MangaView>('/harbor/manga').then((m) => (manga = m), () => {});
		let timer: ReturnType<typeof setTimeout> | undefined;
		const soon = () => {
			clearTimeout(timer);
			timer = setTimeout(load, 1500);
		};
		const offs = [live.on('slot', soon), live.on('resync', soon)];
		return () => (offs.forEach((off) => off()), clearTimeout(timer));
	});
	$effect(() => {
		void tab;
		void kind;
		limit = PAGE;
	});

	function href(set: Record<string, string | null>): string {
		const u = new URL(page.url.href);
		for (const [k, v] of Object.entries(set)) {
			if (v) u.searchParams.set(k, v);
			else u.searchParams.delete(k);
		}
		return u.pathname + u.search;
	}

	async function lookNow(l: Line) {
		if (l.manga) return;
		looking = new Set([...looking, l.id]);
		try {
			await api.post(`/titles/${l.id}/search`, {});
			toasts.push(`Angler is looking for ${l.name} now.`, 'info');
		} catch (e) {
			toasts.push(`Angler could not start looking for ${l.name}.`, 'fail', { body: message(e) });
		} finally {
			const n = new Set(looking);
			n.delete(l.id);
			looking = n;
		}
	}
	async function lookAll() {
		if (lookingAll) return;
		lookingAll = true;
		try {
			await api.post(tab === 'better' ? '/search/better' : '/search/missing', undefined);
			toasts.push(tab === 'better' ? 'Angler is looking for better copies of everything here.' : 'Angler is looking for everything that is missing.', 'info');
		} catch (e) {
			toasts.push('Angler could not start looking.', 'fail', { body: message(e) });
		} finally {
			lookingAll = false;
		}
	}
	function moreItems(l: Line): MenuItem[] {
		if (l.manga) return [{ label: 'Open the series', href: l.href }];
		return [
			{ label: 'Open the page', icon: 'arrowUpRight', href: l.href },
			{ label: 'Choose a copy', icon: 'grid', href: `${l.href}?tab=library` },
			{ label: 'Stop following', icon: 'x', onselect: () => void stopFollowing(l) }
		];
	}
	async function stopFollowing(l: Line) {
		try {
			await api.put(`/titles/${l.id}`, { keep_up_to_date: false });
			toasts.push(`Angler stopped following ${l.name}. It leaves the Missing list.`, 'ok');
			await load();
		} catch (e) {
			toasts.push('That did not work.', 'fail', { body: message(e) });
		}
	}
</script>

<section class="hm" data-testid="harbor-missing">
	<header class="hb-head">
		<div><h1>{loaded && !failed ? missingTitle(tab, inTab.length, betterCut) : 'Missing'}</h1><p data-testid="harbor-missing-under">{tab === 'better' && betterCut ? 'The list is too long to show whole, so these are the newest titles. Angler still looks for all of them' : UNDER[tab]}</p></div>
		{#if tab !== 'waiting' && inTab.length}
			<button type="button" class="hb-btn y" disabled={lookingAll} onclick={() => void lookAll()} data-testid="harbor-look-all"><Icon name="search" size={17} />{lookingAll ? 'Starting…' : 'Look for all now'}</button>
		{/if}
	</header>

	{#if tab !== 'better'}<nav class="hb-tabs" aria-label="Missing lists">
		{#each TABS as x (x)}
			<a href={href({ tab: x === 'missing' ? null : x, only: null, kind: null })} aria-current={tab === x ? 'page' : undefined} data-testid="harbor-missing-tab-{x}">{MISSING_TAB_NAME[x]}{#if loaded && tabCounts[x]}<span class="n">{tabCounts[x].toLocaleString('en-US')}</span>{/if}</a>
		{/each}
	</nav>{/if}

	{#if kindsHere.length > 1}
		<nav class="hb-chips kinds" aria-label="Kind">
			<a aria-current={kind === 'all' ? 'page' : undefined} href={href({ only: null })} data-sveltekit-noscroll>Everything<em>{inTab.length.toLocaleString('en-US')}</em></a>
			{#each kindsHere as k (k)}<a aria-current={kind === k ? 'page' : undefined} href={href({ only: k })} data-sveltekit-noscroll>{KIND_NAME[k]}<em>{inTab.filter((l) => l.kind === k).length.toLocaleString('en-US')}</em></a>{/each}
		</nav>
	{/if}

	{#if failed && !rows.length}
		<div class="hb-empty"><b>Angler could not load this list</b>{failed} <button type="button" class="hb-btn" onclick={() => ((loaded = false), void load())}>Try again</button></div>
	{:else if loaded && !shown.length}
		<div class="hb-empty"><b>{tab === 'missing' ? 'Everything Angler follows is here' : tab === 'specials' ? 'Every special Angler follows is here' : tab === 'better' ? 'Every copy meets its quality rule' : 'Nothing to wait for'}</b>{tab === 'waiting' ? 'Follow a show or ask for a movie that is not out yet, and it shows up here.' : ''}</div>
	{:else if shown.length}
		<div class="hb-deck" role="list" aria-label={MISSING_TAB_NAME[tab]}>
			{#each shown.slice(0, limit) as l (l.key)}
				<div class="hb-row" role="listitem" data-testid="harbor-missing-row">
					<a class="c" href={l.href} tabindex="-1" aria-hidden="true"><HarborTide src={l.art} name={l.name} width={44} dim={l.tab !== 'better' && !l.manga} square={l.kind === 'artist'} /></a>
					<div class="g">
						<a href={l.href}><b>{l.name}</b></a>
						{#if facts(l)}<small>{facts(l)}</small>{/if}
						{#if tab !== 'waiting' && l.look}<small class="look">{l.look}</small>{/if}
					</div>
					<div class="hb-acts">
						{#if tab !== 'waiting' && !l.manga}<button type="button" class="hb-btn" disabled={looking.has(l.id)} onclick={() => void lookNow(l)}>{looking.has(l.id) ? 'Looking…' : tab === 'better' ? 'Look for better' : 'Look now'}</button>
							<a class="hb-btn q wide" href="{l.href}?tab=library">Choose a copy</a>
							<button type="button" class="hb-btn q wide" onclick={() => void stopFollowing(l)}>Stop following</button>{/if}
						<span class="hb-menu dots" class:only-small={tab !== 'waiting' && !l.manga}><Menu label="More for {l.name}" items={moreItems(l)} width={200} /></span>
					</div>
				</div>
			{/each}
		</div>
		{#if shown.length > limit}<div class="more"><button type="button" class="hb-btn" onclick={() => (limit += PAGE)}>Show more ({(shown.length - limit).toLocaleString('en-US')} left)</button></div>{/if}
	{/if}
</section>

<style>
	.hm { min-width: 0; padding-bottom: 64px; font-family: var(--font-ui); }
	.hb-tabs { margin-bottom: 20px; }
	.hb-tabs .n { margin-inline-start: 7px; color: var(--text-muted); font-size: var(--fs-2); font-weight: 400; }
	.kinds { margin-bottom: 16px; }
	.hb-row .c { width: 44px; }
	/* On a wide screen the last look stands in its own column, so the eye can run down it. */
	.wide { display: none; }
	@media (min-width: 1100px) {
		.wide { display: inline-flex; padding-inline: 10px; }
		.only-small { display: none; }
		.g { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); column-gap: 20px; align-items: center; }
		.g > :is(a, small:not(.look)) { grid-column: 1; }
		.g .look { grid-column: 2; grid-row: 1 / span 2; margin: 0; }
	}
	.more { display: grid; place-items: center; padding-top: 24px; }
	@media (max-width: 767px) {
		.hb-head .hb-btn { width: 100%; }
		.hb-row { flex-wrap: wrap; align-items: flex-start; }
		.g { flex-basis: calc(100% - 64px); }
		.hb-acts { width: 100%; padding-inline-start: 59px; }
		.hb-acts .hb-btn { flex: 1; }
	}
</style>
