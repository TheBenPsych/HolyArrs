<!-- Harbor's Discover (redesign 3, part 3; Ben approved batch 4 on
     2026-11-30). Replaces Seerr and the "Add new" pages of Sonarr, Radarr
     and Lidarr: one big search box that finds every kind at once (movies,
     shows, anime, music and manga), kind buttons that narrow it, then rows.
     Covers say Here or Asked; everything else gets a small + that opens the
     Add box. Ben's extras: Hide what you already have, "Because you have…"
     rows, "New on Netflix" style rows. -->
<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { page } from '$app/state';
	import { replaceState } from '$app/navigation';
	import Icon from '#lib/ui/Icon.svelte';
	import { api } from '#lib/core/api.ts';
	import { detailPath, to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { sized } from '#lib/core/tmdb-image.ts';
	import type { Ask } from '#lib/core/types.ts';
	import { libraryBrief } from '#lib/mediafiles/index.ts';
	import { suggestHref, type SuggestAnswer, type SuggestRow } from '#lib/discover/index.ts';
	import HarborAddBox, { type AddPick } from './HarborAddBox.svelte';
	import { agoWords, badgeOf, becauseSeeds, DKINDS, foundCounts, hideHave, kindLook, parseDKind, rowPlan, sortFound, type DItem, type DKind, type Found, type RowPlan } from './discover.ts';
	import type { MangaSearch, MangaView } from './manga.ts';

	const HIDE_KEY = 'harbor.discover.hideHave';

	let kind = $state<DKind>(parseDKind(page.url.searchParams.get('kind')));
	let term = $state(page.url.searchParams.get('q') ?? '');
	let input = $state<HTMLInputElement>();
	let hide = $state(false);
	let because = $state<{ id: number; name: string; kind: string }[]>([]);
	let rows = $state<Record<string, DItem[] | 'loading' | 'failed'>>({});
	let asks = $state<Ask[]>([]);
	let found = $state<Found[] | null>(null);
	let looking = $state(false);
	let mangaOn = $state(false);
	let mangaFound = $state<Found[]>([]);
	let adding = $state<AddPick | null>(null);
	/** What was added or asked for on this visit, by key ("movie:123"). */
	let done = $state<Record<string, 'here' | 'asked'>>({});

	const manager = $derived(session.can('manage_library'));
	const mayAdd = $derived(session.can('ask') || manager || session.can('approve'));
	const words = $derived(term.trim());
	const plan = $derived<RowPlan[]>(rowPlan(kind, because));

	onMount(() => {
		try {
			hide = localStorage.getItem(HIDE_KEY) === '1';
		} catch {
			// Private windows: off.
		}
		void libraryBrief().then((ts) => (because = becauseSeeds(ts as { id: number; name: string; kind: string; added_at?: string }[])), () => {});
		if (session.can('approve')) void api.get<{ asks: Ask[] }>('/asks?state=asked').then((r) => (asks = r.asks ?? []), () => {});
		if (manager) void api.get<MangaView>('/harbor/manga').then((v) => (mangaOn = !!(v.on && v.engine)), () => {});
		const key = (e: KeyboardEvent) => {
			if (e.key === '/' && !(e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement || e.target instanceof HTMLSelectElement)) {
				e.preventDefault();
				input?.focus();
			}
		};
		addEventListener('keydown', key);
		return () => removeEventListener('keydown', key);
	});

	function setHide(v: boolean) {
		hide = v;
		try {
			localStorage.setItem(HIDE_KEY, v ? '1' : '0');
		} catch {
			// It lasts this visit.
		}
	}

	function setKind(k: DKind) {
		kind = k;
		keepAddress();
	}
	function keepAddress() {
		const u = new URL(page.url.href);
		if (kind === 'all') u.searchParams.delete('kind');
		else u.searchParams.set('kind', kind);
		if (words) u.searchParams.set('q', words);
		else u.searchParams.delete('q');
		replaceState(u, page.state);
	}

	// Rows: each loads on its own, so a slow one never holds up the rest.
	$effect(() => {
		if (words) return;
		for (const r of plan) {
			const q = r.query;
			if (untrack(() => rows[q]) !== undefined) continue;
			rows[q] = 'loading';
			api.get<{ items: DItem[] }>(`/discover?${q}`).then(
				(a) => (rows[q] = a.items ?? []),
				() => (rows[q] = 'failed')
			);
		}
	});

	// Search: 250 ms after the last key, every kind in one list.
	$effect(() => {
		const q = words;
		found = null;
		if ([...q].length < 2) return void (looking = false);
		looking = true;
		const ctl = new AbortController();
		const wait = setTimeout(async () => {
			try {
				const a = await api.get<SuggestAnswer>(`/search/suggest?q=${encodeURIComponent(q)}`, ctl.signal);
				found = sortFound((a.items ?? []).map(toFound).filter((f): f is Found => !!f));
			} catch {
				if (!ctl.signal.aborted) found = [];
			} finally {
				if (!ctl.signal.aborted) looking = false;
			}
		}, 250);
		const t = setTimeout(keepAddress, 600);
		return () => {
			clearTimeout(wait);
			clearTimeout(t);
			ctl.abort();
		};
	});
	// Manga asks every manga site, so it waits a little longer.
	$effect(() => {
		const q = words;
		mangaFound = [];
		if (!mangaOn || q.length < 3) return;
		const wait = setTimeout(() => {
			api.get<MangaSearch>(`/harbor/manga/search?q=${encodeURIComponent(q)}`).then(
				(r) => {
					if (words !== q) return;
					mangaFound = r.hits.slice(0, 4).map((h) => ({ key: `manga-${h.key}`, kind: 'manga' as const, name: h.title, sub: `${h.on.length} ${h.on.length === 1 ? 'site' : 'sites'}${h.official ? ' · official' : ''}`, art: h.cover ? to(h.cover) : undefined, state: 'new' as const, manga: h.on }));
				},
				() => {}
			);
		}, 1000);
		return () => clearTimeout(wait);
	});

	function toFound(r: SuggestRow): Found | null {
		if (r.kind === 'person' || r.kind === 'song') return null;
		const k: Found['kind'] = r.kind === 'artist' || r.kind === 'album' ? 'music' : (r as SuggestRow & { anime?: boolean }).anime ? 'anime' : r.kind;
		const state = r.state === 'have' ? 'here' : r.state === 'asked' ? 'asked' : 'new';
		return { key: `${r.kind}-${r.title_id ?? r.tmdb ?? r.mbid ?? r.name}`, kind: k, name: r.name, sub: r.sub ?? '', art: r.art, state, tmdb: r.tmdb, titleId: r.title_id, mbid: r.kind === 'artist' ? r.mbid : undefined, manga: r };
	}

	const allFound = $derived(found ? [...found, ...mangaFound] : null);
	const counts = $derived(foundCounts(allFound ?? []));
	const shownFound = $derived((allFound ?? []).filter((f) => (kind === 'all' || f.kind === kind) && !(hide && f.state === 'here')));

	const doneKey = (k: string, id: string | undefined) => `${k}:${id ?? ''}`;

	function cardState(i: DItem): 'here' | 'asked' | null {
		return done[doneKey(i.kind, i.tmdb_id)] ?? badgeOf(i);
	}
	function foundState(f: Found): Found['state'] {
		const key = f.kind === 'manga' ? doneKey('manga', `manga-${f.name}`) : f.kind === 'music' ? doneKey('artist', f.mbid) : doneKey((f.manga as SuggestRow).kind, f.tmdb);
		return done[key] ?? f.state;
	}
	function whoAsked(tmdb: string | undefined): Ask | undefined {
		return tmdb ? asks.find((a) => a.tmdb_id === tmdb) : undefined;
	}

	function openAdd(i: DItem) {
		adding = { kind: i.kind, name: i.name, year: i.year, art: i.poster, tmdb: i.tmdb_id, anime: (i.genres ?? []).includes('Animation') && i.kind === 'show' };
	}
	function openAddFound(f: Found) {
		const r = f.manga as SuggestRow | undefined;
		if (f.kind === 'manga') adding = { kind: 'manga', name: f.name, art: f.art, on: f.manga as unknown[] };
		else if (f.kind === 'music') adding = { kind: 'artist', name: f.name, art: f.art, mbid: f.mbid };
		else adding = { kind: r?.kind === 'show' ? 'show' : 'movie', name: f.name, art: f.art, tmdb: f.tmdb, anime: f.kind === 'anime', year: Number(/\d{4}/.exec(f.sub)?.[0]) || undefined };
	}
	function added(p: AddPick, state: 'here' | 'asked') {
		done = { ...done, [doneKey(p.kind, p.tmdb ?? p.mbid ?? `manga-${p.name}`)]: state };
	}

	const coverHref = (i: DItem) => (i.title_id ? to(`/library/${i.title_id}`) : to(detailPath(i.kind, i.tmdb_id)));
	const coverSub = (i: DItem, r: RowPlan) => {
		const when = r.key === 'soon' && i.kind === 'show' ? 'New season' : i.year ? String(i.year) : '';
		return [when, i.kind === 'show' ? 'Show' : 'Movie'].filter(Boolean).join(' · ');
	};
</script>

<section class="hd" data-testid="harbor-discover">
	<header class="hd-head">
		<span class="hd-ico" aria-hidden="true"><Icon name="compass" size={22} /></span>
		<h1>Discover</h1>
	</header>

	<label class="hd-search" class:on={!!words}>
		<Icon name="search" size={20} />
		<input bind:this={input} type="search" bind:value={term} placeholder="Find a movie, show, anime, artist or manga to add" autocomplete="off" spellcheck="false" enterkeyhint="search" aria-label="Find something to add" data-testid="harbor-discover-search" />
		{#if words && allFound}<span class="hd-count">{shownFound.length} found</span>{:else if !words}<kbd aria-hidden="true">/</kbd>{/if}
	</label>

	<div class="hd-bar">
		<div class="hd-chips" role="group" aria-label="Kind">
			{#each DKINDS as k (k.id)}
				<button type="button" class="hd-chip" class:on={kind === k.id} aria-pressed={kind === k.id} style:--c={k.color} onclick={() => setKind(k.id)}>{k.label}{#if words && allFound}<b>{counts[k.id]}</b>{/if}</button>
			{/each}
		</div>
		<span class="hd-grow"></span>
		<label class="hd-hide"><input type="checkbox" checked={hide} onchange={(e) => setHide(e.currentTarget.checked)} /><span class="hd-knob" aria-hidden="true"></span>Hide what I have</label>
	</div>

	{#if words}
		{#if !allFound}
			<p class="hd-empty">{looking ? 'Looking…' : 'Type two letters or more.'}</p>
		{:else if !shownFound.length}
			<p class="hd-empty">Nothing found for “{words}”{kind !== 'all' ? ` in ${kindLook(kind).label}` : ''}.</p>
		{:else}
			<ul class="hd-list" data-testid="harbor-discover-results">
				{#each shownFound as f (f.key)}
					{@const st = foundState(f)}
					{@const asked = st === 'asked' ? whoAsked(f.tmdb) : undefined}
					{@const look = kindLook(f.kind)}
					<li class="hd-row">
						<span class="hd-thumb">{#if f.art}<img src={f.kind === 'manga' ? f.art : sized(f.art, 'poster', 92)} alt="" loading="lazy" />{:else}<span>{f.name.slice(0, 1)}</span>{/if}</span>
						<span class="hd-words">
							{#if f.kind === 'manga'}<b>{f.name}</b>{:else}<a href={suggestHref(f.manga as SuggestRow)}>{f.name}</a>{/if}
							<small><i style:--c={look.color}></i><em style:color={look.color}>{look.one}</em>{f.sub.replace(/^(Movie|Show|Artist)( · )?/, '')}</small>
						</span>
						<span class="hd-act">
							{#if st === 'asked'}
								<span class="hd-said asked"><i></i>{asked ? `${asked.asked_by.name} asked ${agoWords(asked.asked_at, new Date())}` : 'Asked'}</span>
								<a class="hd-btn" href={to(asked ? `/requests?tab=needs#ask-${asked.id}` : '/requests')}>See request</a>
							{:else if st === 'here'}
								<span class="hd-said here"><i></i>Here</span>
								<a class="hd-btn" href={f.titleId ? to(`/library/${f.titleId}`) : suggestHref(f.manga as SuggestRow)}>Open</a>
							{:else if mayAdd && (f.kind !== 'manga' || manager) && (f.tmdb || f.mbid || f.kind === 'manga')}
								<button type="button" class="hd-btn add" onclick={() => openAddFound(f)}><Icon name="plus" size={16} />{manager ? 'Add' : 'Ask'}</button>
							{/if}
						</span>
					</li>
				{/each}
			</ul>
			{#if mangaOn && words.length >= 3 && !mangaFound.length && (kind === 'all' || kind === 'manga')}<p class="hd-note">Still asking the manga sites…</p>{/if}
		{/if}
	{:else if kind === 'music' || kind === 'manga'}
		<div class="hd-card">
			<span class="hd-card-ic" style:--c={kindLook(kind).color}><Icon name={kind === 'music' ? 'music' : 'image'} size={24} /></span>
			<div>
				<h2>{kind === 'music' ? 'Find an artist or album' : 'Find a manga'}</h2>
				<p>{kind === 'music' ? 'Type a name in the box above. For the charts and new albums, open Music charts.' : 'Type a name in the box above. Harbor asks every manga site you turned on.'}</p>
			</div>
			{#if kind === 'music'}<a class="hd-btn" href={to('/explore?type=music')}>Music charts</a>{:else if manager}<a class="hd-btn" href={to('/library?kind=manga')}>Your manga</a>{/if}
		</div>
	{:else}
		{#each plan as r (r.key)}
			{@const list = rows[r.query]}
			{@const items = Array.isArray(list) ? hideHave(list, hide) : []}
			{#if list === undefined || list === 'loading' || items.length > 0}
				<section class="hd-rowbox" data-testid="harbor-discover-row">
					<div class="hd-rowhead"><h2>{r.title}</h2>{#if r.note}<span>{r.note}</span>{/if}</div>
					<div class="hd-covers">
						{#if !Array.isArray(list)}
							{#each [0, 1, 2, 3, 4, 5, 6, 7] as n (n)}<span class="hd-cover sk" aria-hidden="true"><span class="hd-pic"></span></span>{/each}
						{:else}
							{#each items.slice(0, 20) as i (i.kind + i.tmdb_id)}
								{@const st = cardState(i)}
								<div class="hd-cover">
									<a class="hd-pic" href={coverHref(i)} aria-label={i.name}>
										{#if i.poster}<img src={sized(i.poster, 'poster', 180)} alt="" loading="lazy" decoding="async" />{:else}<span class="hd-noart">{i.name}</span>{/if}
										{#if st === 'here'}<span class="hd-badge here"><i></i>Here</span>{:else if st === 'asked'}<span class="hd-badge asked"><i></i>Asked</span>{/if}
									</a>
									{#if !st && mayAdd}<button type="button" class="hd-plus" aria-label="Add {i.name}" onclick={() => openAdd(i)}><Icon name="plus" size={18} /></button>{/if}
									<a class="hd-name" href={coverHref(i)}>{i.name}</a>
									<small>{coverSub(i, r)}</small>
								</div>
							{/each}
						{/if}
					</div>
				</section>
			{/if}
		{/each}
	{/if}
</section>

<HarborAddBox bind:pick={adding} ondone={added} />

<style>
	.hd { display: grid; grid-template-columns: minmax(0, 1fr); gap: 18px; min-width: 0; padding: 8px 0 64px; font-family: var(--font-ui); }
	.hd-head { display: flex; align-items: center; gap: 12px; }
	.hd-ico { width: 44px; height: 44px; display: grid; place-items: center; border-radius: var(--r-b); background: color-mix(in srgb, var(--sea-discover) 16%, transparent); color: var(--sea-discover); }
	.hd-head h1 { margin: 0; font: 600 var(--fs-6)/1.15 var(--font-ui); letter-spacing: -0.01em; }
	.hd-search { display: flex; align-items: center; gap: 14px; height: 60px; padding: 0 20px; border: 1px solid var(--line-strong); border-radius: var(--r-c); background: var(--surface-1); color: var(--text-muted); cursor: text; }
	.hd-search.on, .hd-search:focus-within { border-color: var(--accent); }
	.hd-search input { flex: 1; min-width: 0; border: 0; background: transparent; color: var(--text); font: 400 var(--fs-4)/1 var(--font-ui); outline: none; }
	.hd-search input::placeholder { color: var(--text-faint); }
	.hd-search input::-webkit-search-cancel-button { filter: grayscale(1); }
	.hd-count { color: var(--text-muted); font-size: var(--fs-3); white-space: nowrap; }
	kbd { padding: 2px 8px; border: 1px solid var(--line-strong); border-radius: var(--r-s); font: 500 var(--fs-2)/1.2 var(--font-ui); color: var(--text-faint); }
	.hd-bar { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
	.hd-grow { flex: 1; }
	.hd-chips { display: flex; gap: 10px; overflow-x: auto; scrollbar-width: none; }
	.hd-chip { flex: none; display: inline-flex; align-items: center; gap: 8px; height: 42px; padding: 0 18px; border-radius: var(--r-pill); border: 1px solid var(--line-strong); background: transparent; color: var(--text); font: 500 var(--fs-3)/1 var(--font-ui); cursor: pointer; }
	.hd-chip:hover { background: var(--surface-2); }
	.hd-chip.on { border-color: var(--c); background: color-mix(in srgb, var(--c) 16%, transparent); }
	.hd-chip b { color: var(--text-muted); font-weight: 500; }
	.hd-hide { display: inline-flex; align-items: center; gap: 10px; color: var(--text-muted); font: 500 var(--fs-2)/1 var(--font-ui); cursor: pointer; white-space: nowrap; }
	.hd-hide input { position: absolute; opacity: 0; width: 1px; height: 1px; }
	.hd-knob { position: relative; width: 42px; height: 24px; border-radius: var(--r-pill); background: var(--surface-3); }
	.hd-knob::after { content: ''; position: absolute; top: 3px; left: 3px; width: 18px; height: 18px; border-radius: 50%; background: #fff; transition: transform var(--speed-out); }
	.hd-hide input:checked + .hd-knob { background: var(--accent-fill); }
	.hd-hide input:checked + .hd-knob::after { transform: translateX(18px); }
	.hd-hide input:focus-visible + .hd-knob, .hd-chip:focus-visible, .hd-btn:focus-visible, .hd-plus:focus-visible, .hd-pic:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.hd-empty, .hd-note { margin: 12px 0; color: var(--text-muted); font-size: var(--fs-3); }
	.hd-list { list-style: none; margin: 0; padding: 0; border: 1px solid var(--line); border-radius: var(--r-c); background: var(--surface-1); overflow: hidden; }
	.hd-row { display: grid; grid-template-columns: 56px minmax(0, 1fr) auto; gap: 18px; align-items: center; min-height: 92px; padding: 12px 20px; border-top: 1px solid var(--line); }
	.hd-row:first-child { border-top: 0; }
	.hd-row:hover { background: var(--surface-2); }
	.hd-thumb { width: 56px; height: 84px; border-radius: var(--r-s); overflow: hidden; background: var(--surface-3); display: grid; place-items: center; color: var(--text-faint); font-weight: 600; }
	.hd-thumb img { width: 100%; height: 100%; object-fit: cover; }
	.hd-words { display: grid; gap: 6px; min-width: 0; }
	.hd-words a, .hd-words b { color: var(--text); font: 500 var(--fs-3)/1.25 var(--font-ui); text-decoration: none; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.hd-words a:hover { text-decoration: underline; }
	.hd-words small { display: flex; align-items: center; gap: 8px; color: var(--text-muted); font-size: var(--fs-2); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.hd-words i { width: 7px; height: 7px; border-radius: 50%; background: var(--c); flex: none; }
	.hd-words em { font-style: normal; }
	.hd-act { display: flex; align-items: center; gap: 14px; justify-content: flex-end; }
	.hd-said { display: inline-flex; align-items: center; gap: 8px; font-size: var(--fs-3); white-space: nowrap; }
	.hd-said i { width: 8px; height: 8px; border-radius: 50%; background: currentColor; }
	.hd-said.here { color: var(--ok-text); }
	.hd-said.asked { color: var(--sea-requests); }
	.hd-btn { display: inline-flex; align-items: center; gap: 7px; height: 40px; padding: 0 16px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: transparent; color: var(--text); font: 500 var(--fs-2)/1 var(--font-ui); text-decoration: none; white-space: nowrap; cursor: pointer; }
	.hd-btn:hover { background: var(--surface-3); }
	.hd-btn.add { border-color: transparent; background: var(--accent-fill); color: var(--accent-ink); font-weight: 600; }
	.hd-btn.add:hover { background: var(--accent-fill-hover); }
	.hd-rowbox { display: grid; gap: 12px; min-width: 0; }
	.hd-rowhead { display: flex; align-items: baseline; gap: 12px; }
	.hd-rowhead h2 { margin: 0; font: 600 var(--fs-4)/1.2 var(--font-ui); }
	.hd-rowhead span { color: var(--text-muted); font-size: var(--fs-3); }
	.hd-covers { display: grid; grid-auto-flow: column; grid-auto-columns: calc((100% - 7 * 18px) / 8); gap: 18px; overflow-x: auto; scroll-snap-type: x proximity; scrollbar-width: thin; padding-bottom: 6px; }
	.hd-cover { position: relative; display: grid; gap: 4px; min-width: 0; scroll-snap-align: start; }
	.hd-pic { position: relative; display: block; aspect-ratio: 2 / 3; border-radius: var(--r-b); overflow: hidden; background: var(--surface-2); }
	.hd-pic img { width: 100%; height: 100%; object-fit: cover; display: block; }
	.hd-noart { position: absolute; inset: auto 10px 14px; color: var(--text); font: 600 var(--fs-2)/1.25 var(--font-ui); text-align: center; }
	.hd-cover.sk .hd-pic { background: var(--surface-2); }
	.hd-badge { position: absolute; top: 10px; left: 10px; display: inline-flex; align-items: center; gap: 6px; height: 28px; padding: 0 10px; border-radius: var(--r-s); background: rgb(8 14 22 / 82%); font: 500 var(--fs-2)/1 var(--font-ui); }
	.hd-badge i { width: 7px; height: 7px; border-radius: 50%; background: currentColor; }
	.hd-badge.here { color: #4ad295; }
	.hd-badge.asked { color: #f472b6; }
	.hd-plus { position: absolute; top: 10px; right: 10px; width: 38px; height: 38px; display: grid; place-items: center; border: 0; border-radius: var(--r-b); background: rgb(8 14 22 / 82%); color: #fff; cursor: pointer; }
	.hd-plus:hover { background: var(--accent-fill); color: var(--accent-ink); }
	.hd-name { margin-top: 6px; color: var(--text); font: 500 var(--fs-3)/1.25 var(--font-ui); text-decoration: none; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.hd-name:hover { text-decoration: underline; }
	.hd-cover small { color: var(--text-muted); font-size: var(--fs-2); }
	.hd-card { display: flex; align-items: center; gap: 18px; padding: 24px; border: 1px solid var(--line); border-radius: var(--r-c); background: var(--surface-1); }
	.hd-card > div { flex: 1; }
	.hd-card h2 { margin: 0 0 4px; font: 600 var(--fs-4)/1.3 var(--font-ui); }
	.hd-card p { margin: 0; color: var(--text-muted); font-size: var(--fs-3); }
	.hd-card-ic { width: 52px; height: 52px; flex: none; display: grid; place-items: center; border-radius: var(--r-c); background: color-mix(in srgb, var(--c) 16%, transparent); color: var(--c); }
	@media (max-width: 1300px) { .hd-covers { grid-auto-columns: calc((100% - 5 * 16px) / 6); gap: 16px; } }
	@media (max-width: 1000px) { .hd-covers { grid-auto-columns: calc((100% - 3 * 14px) / 4); gap: 14px; } }
	@media (max-width: 767px) {
		.hd-ico { display: none; }
		.hd-search { height: 54px; padding: 0 14px; }
		.hd-search input { font-size: var(--fs-3); }
		kbd { display: none; }
		.hd-covers { grid-auto-columns: 40%; gap: 12px; }
		.hd-row { grid-template-columns: 48px minmax(0, 1fr); gap: 12px; padding: 12px 14px; }
		.hd-thumb { width: 48px; height: 72px; }
		.hd-act { grid-column: 1 / -1; justify-content: flex-start; }
		.hd-btn { height: 46px; padding: 0 18px; }
		.hd-plus { width: 44px; height: 44px; }
		.hd-card { flex-wrap: wrap; }
	}
</style>
