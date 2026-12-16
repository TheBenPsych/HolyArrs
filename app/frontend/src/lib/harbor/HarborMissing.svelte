<!-- Harbor's Missing page (redesign 3, part 2; Ben approved batch 3 on
     2026-11-30). Everything not here yet, from every kind, in one list.
     Tabs: Missing, Could be better (here, but below the quality rule) and
     Waiting to come out. Each row says when it came out, when Harbor last
     looked and why that found nothing, with a Look now button. It replaces
     the missing-episode pages of the old apps. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import Icon from '#lib/ui/Icon.svelte';
	import Menu, { type MenuItem } from '#lib/ui/Menu.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { live } from '#lib/core/live.svelte.ts';
	import { sized } from '#lib/core/tmdb-image.ts';
	import type { TitleView } from '#lib/core/types.ts';
	import { libraryGrid } from '#lib/mediafiles/index.ts';
	import type { MangaView } from './manga.ts';
	import HarborGlyph from './HarborGlyph.svelte';
	import { shelfOf, type ShelfId } from './shelves.ts';
	import { KIND_LOOK, KIND_NAME, MISSING_TAB_NAME, lastLookWords, readMissingTab, whenWords, type MissingRow, type MissingTab } from './library.ts';

	const KIND_ONE: Record<ShelfId, string> = { movie: 'Movie', show: 'Show', anime: 'Anime', artist: 'Music', manga: 'Manga' };
	const PAGE = 100;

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
		failed: boolean;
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
				failed: !!r.failed,
				href: to(`/library/${t.id}`)
			});
		}
		// Manga volumes or chapters with gaps count as missing too.
		for (const s of manga?.series ?? []) {
			if (!s.gaps?.length) continue;
			out.push({ key: `manga-${s.series}`, tab: 'missing', id: 0, kind: 'manga', name: s.series, what: `${s.gaps.length} ${s.gaps.length === 1 ? 'gap' : 'gaps'}`, when: '', look: 'Harbor fills gaps from a second site', failed: false, href: to(`/library/manga?q=${encodeURIComponent(s.series)}`), manga: true });
		}
		return out;
	});
	const tabOf = (l: Line) => l.tab;
	const tabCounts = $derived(
		(['missing', 'specials', 'better', 'waiting'] as MissingTab[]).reduce((m, x) => ((m[x] = lines.filter((l) => tabOf(l) === x).length), m), {} as Record<MissingTab, number>)
	);
	const inTab = $derived(lines.filter((l) => tabOf(l) === tab));
	const kindsHere = $derived((['movie', 'show', 'anime', 'artist', 'manga'] as ShelfId[]).filter((k) => inTab.some((l) => l.kind === k)));
	const shown = $derived(inTab.filter((l) => kind === 'all' || l.kind === kind));

	async function load() {
		try {
			const [m, ts] = await Promise.all([api.get<{ rows: MissingRow[] }>('/harbor/missing'), libraryGrid()]);
			rows = m.rows ?? [];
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
			toasts.push(`Harbor is looking for ${l.name} now.`, 'info');
		} catch (e) {
			toasts.push(`Harbor could not start looking for ${l.name}.`, 'fail', { body: message(e) });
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
			toasts.push(tab === 'better' ? 'Harbor is looking for better copies of everything here.' : 'Harbor is looking for everything that is missing.', 'info');
		} catch (e) {
			toasts.push('Harbor could not start looking.', 'fail', { body: message(e) });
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
			toasts.push(`Harbor stopped following ${l.name}. It leaves the Missing list.`, 'ok');
			await load();
		} catch (e) {
			toasts.push('That did not work.', 'fail', { body: message(e) });
		}
	}
</script>

<section class="hm" data-testid="harbor-missing">
	<header class="mi-head">
		<span class="mi-ico" aria-hidden="true"><Icon name="partOwned" size={22} /></span>
		<h1>Missing</h1>
		<span class="mi-grow"></span>
		{#if tab !== 'waiting' && inTab.length}
			<button type="button" class="btn primary" disabled={lookingAll} onclick={() => void lookAll()} data-testid="harbor-look-all"><HarborGlyph name="wand" size={16} />{lookingAll ? 'Starting…' : 'Look for all now'}</button>
		{/if}
	</header>

	<nav class="mi-tabs" aria-label="Missing lists">
		{#each ['missing', 'specials', 'better', 'waiting'] as MissingTab[] as x (x)}
			<a href={href({ tab: x === 'missing' ? null : x, only: null, kind: null })} class:on={tab === x} aria-current={tab === x ? 'page' : undefined} data-testid="harbor-missing-tab-{x}">{MISSING_TAB_NAME[x]}{#if loaded}<b class={x}>{tabCounts[x] ?? 0}</b>{/if}</a>
		{/each}
	</nav>

	<div class="mi-bar">
		<div class="mi-chips" role="group" aria-label="Kind">
			<a class="mi-chip" class:on={kind === 'all'} href={href({ only: null })}>Everything</a>
			{#each kindsHere as k (k)}<a class="mi-chip" class:on={kind === k} href={href({ only: k })}>{KIND_NAME[k]}</a>{/each}
		</div>
		<span class="mi-grow"></span>
		<span class="mi-note">{tab === 'waiting' ? 'Harbor grabs each one by itself once it comes out' : tab === 'specials' ? 'Story specials Harbor hunts by itself. Nothing to do; they fill in on their own' : 'Harbor keeps looking by itself, every few hours'}</span>
	</div>

	{#if failed && !rows.length}
		<div class="mi-empty"><p>Harbor could not load this list: {failed}</p><button type="button" class="btn" onclick={() => ((loaded = false), void load())}>Try again</button></div>
	{:else if loaded && !shown.length}
		<p class="mi-empty">{tab === 'missing' ? 'Nothing is missing. Everything Harbor follows is here.' : tab === 'specials' ? 'No specials are missing.' : tab === 'better' ? 'Every copy already meets its quality rule.' : 'Nothing Harbor follows is waiting to come out.'}</p>
	{:else if shown.length}
		<div class="mi-table" role="table" aria-label={MISSING_TAB_NAME[tab]}>
			<div class="tr th" role="row"><span role="columnheader"></span><span role="columnheader">What</span><span role="columnheader" class="c-when">When</span><span role="columnheader" class="c-look">{tab === 'waiting' ? '' : 'Last look'}</span><span role="columnheader"></span></div>
			{#each shown.slice(0, limit) as l (l.key)}
				<div class="tr" role="row" data-testid="harbor-missing-row">
					<span class="c-art" role="cell">{#if l.art}<img src={sized(l.art, 'poster', 92)} alt="" loading="lazy" decoding="async" />{:else}<span class="mi-blank"></span>{/if}</span>
					<span class="c-what" role="cell"><a href={l.href}>{l.name}</a><small><i style:--c={KIND_LOOK[l.kind].color}></i><em style:color={KIND_LOOK[l.kind].color}>{KIND_ONE[l.kind]}</em>{l.what}</small></span>
					<span class="c-when" role="cell">{l.when}</span>
					<span class="c-look" role="cell" class:mi-bad={l.failed}>{tab === 'waiting' ? '' : l.look}</span>
					<span class="c-acts" role="cell">
						{#if tab !== 'waiting' && !l.manga}<button type="button" class="btn sm" disabled={looking.has(l.id)} onclick={() => void lookNow(l)}><HarborGlyph name="wand" size={15} />{looking.has(l.id) ? 'Looking…' : 'Look now'}</button>{/if}
						<Menu label="More for {l.name}" items={moreItems(l)} width={200} />
					</span>
				</div>
			{/each}
		</div>
		{#if shown.length > limit}<div class="mi-more"><button type="button" class="btn" onclick={() => (limit += PAGE)}>Show more ({(shown.length - limit).toLocaleString('en-US')} left)</button></div>{/if}
	{/if}
</section>

<style>
	.hm { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; min-width: 0; padding: 8px 0 64px; }
	.mi-grow { flex: 1; }
	.mi-head { display: flex; align-items: center; gap: 12px; }
	.mi-ico { width: 44px; height: 44px; display: grid; place-items: center; border-radius: 10px; background: color-mix(in srgb, var(--sea-missing) 16%, transparent); color: var(--sea-missing); }
	.mi-head h1 { margin: 0; font: 600 30px/1.15 var(--font-ui); letter-spacing: -0.01em; }
	.btn { display: inline-flex; align-items: center; gap: 7px; height: 40px; padding: 0 16px; border-radius: 8px; border: 1px solid var(--line-strong); background: var(--surface-2); color: var(--text); font: 500 14px/1 var(--font-ui); text-decoration: none; white-space: nowrap; cursor: pointer; }
	.btn:hover:not(:disabled) { background: var(--surface-3); }
	.btn:disabled { opacity: 0.55; cursor: default; }
	.btn.sm { height: 36px; padding: 0 14px; background: transparent; }
	.btn.primary { background: var(--accent-fill); border-color: transparent; color: var(--accent-ink); font-weight: 600; }
	.btn.primary:hover:not(:disabled) { background: var(--accent-fill-hover); }
	.btn:focus-visible, .mi-chip:focus-visible, .mi-tabs a:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.mi-tabs { display: flex; gap: 28px; border-bottom: 1px solid var(--line); overflow-x: auto; scrollbar-width: none; }
	.mi-tabs a { flex: none; display: flex; align-items: center; gap: 8px; padding: 6px 0 14px; border-bottom: 2px solid transparent; margin-bottom: -1px; color: var(--text-muted); font: 500 16px/1 var(--font-ui); text-decoration: none; }
	.mi-tabs a.on { color: var(--text); border-bottom-color: var(--text); }
	.mi-tabs b { min-width: 22px; height: 22px; padding: 0 6px; display: grid; place-items: center; border-radius: 999px; background: var(--surface-3); color: var(--text); font: 600 12px/1 var(--font-ui); }
	.mi-tabs a.on b.missing { background: var(--wait); color: #241800; }
	.mi-bar { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
	.mi-chips { display: flex; gap: 8px; overflow-x: auto; scrollbar-width: none; }
	.mi-chip { flex: none; display: inline-flex; align-items: center; height: 38px; padding: 0 16px; border-radius: 10px; border: 1px solid var(--line-strong); color: var(--text); font: 500 14px/1 var(--font-ui); text-decoration: none; }
	.mi-chip:hover { background: var(--surface-2); }
	.mi-chip.on { border-color: var(--sea-missing); background: color-mix(in srgb, var(--sea-missing) 14%, transparent); }
	.mi-note { color: var(--text-muted); font: 400 14px/1.3 var(--font-ui); }
	.mi-table { border: 1px solid var(--line); border-radius: 12px; overflow: hidden; background: var(--surface-1); }
	.tr { display: grid; grid-template-columns: 52px minmax(180px, 1.5fr) minmax(110px, 0.7fr) minmax(180px, 1.6fr) auto; gap: 16px; align-items: center; min-height: 72px; padding: 0 18px; border-top: 1px solid var(--line); font: 400 14.5px/1.35 var(--font-ui); color: var(--text); }
	.tr.th { min-height: 44px; border-top: 0; color: var(--text-faint); font-size: 13px; }
	.tr:not(.th):hover { background: var(--surface-2); }
	.c-art img, .c-art .mi-blank { width: 38px; height: 56px; object-fit: cover; border-radius: 4px; display: block; background: var(--surface-3); }
	.c-what { display: grid; gap: 3px; min-width: 0; }
	.c-what a { color: var(--text); font-weight: 500; text-decoration: none; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.c-what a:hover { text-decoration: underline; }
	.c-what small { display: flex; align-items: center; gap: 7px; color: var(--text-muted); font-size: 13px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.c-what small i { width: 7px; height: 7px; border-radius: 50%; background: var(--c); flex: none; }
	.c-what small em { font-style: normal; }
	.c-look.mi-bad { color: var(--fail-text); }
	.c-acts { display: flex; align-items: center; gap: 6px; justify-content: flex-end; }
	.mi-more { display: grid; place-items: center; }
	.mi-empty { display: grid; justify-items: start; gap: 10px; margin: 24px 0; color: var(--text-muted); font: 400 15px/1.4 var(--font-ui); }
	.mi-head h1 { flex: none; }
	@media (max-width: 767px) {
		.mi-ico { display: none; }
		.mi-head .btn.primary { height: 38px; padding: 0 12px; }
		.c-acts .btn.sm { width: 38px; padding: 0; justify-content: center; font-size: 0; gap: 0; }
		.mi-tabs { gap: 20px; }
		.mi-tabs a { font-size: 15px; }
	}
	@media (max-width: 900px) {
		.tr { grid-template-columns: 44px minmax(0, 1fr) auto; }
		.c-when, .c-look { display: none; }
		.mi-note { display: none; }
	}
</style>
