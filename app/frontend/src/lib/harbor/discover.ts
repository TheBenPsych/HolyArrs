// Harbor's Discover and Requests (redesign 3, part 3; Ben approved batch 4
// on 2026-11-30). The plain rules behind the pages, kept apart from the
// Svelte files so they are testable without a browser.
import type { Ask } from '#lib/core/types.ts';

// ---------- Discover ----------

export type DKind = 'all' | 'movie' | 'show' | 'anime' | 'music' | 'manga';

export const DKINDS: { id: DKind; label: string; one: string; color: string }[] = [
	{ id: 'all', label: 'Everything', one: '', color: 'var(--sea-discover)' },
	{ id: 'movie', label: 'Movies', one: 'Movie', color: 'var(--sea-movies)' },
	{ id: 'show', label: 'Shows', one: 'Show', color: 'var(--sea-shows)' },
	{ id: 'anime', label: 'Anime', one: 'Anime', color: 'var(--sea-anime)' },
	{ id: 'music', label: 'Music', one: 'Music', color: 'var(--sea-music)' },
	{ id: 'manga', label: 'Manga', one: 'Manga', color: 'var(--sea-manga)' }
];
export const kindLook = (k: DKind) => DKINDS.find((x) => x.id === k) ?? DKINDS[0];

export const parseDKind = (v: string | null): DKind => (DKINDS.some((k) => k.id === v) ? (v as DKind) : 'all');

/** One cover on a Discover row (the server's /discover answer). */
export interface DItem {
	tmdb_id: string;
	kind: 'movie' | 'show';
	name: string;
	year?: number;
	poster?: string;
	overview?: string;
	genres?: string[];
	in_library: boolean;
	title_id?: number;
	ask: { id?: number; state: string } | null;
}

export type Badge = 'here' | 'asked' | null;

/** "Here" when it is in the Library, "Asked" while a request is open. */
export function badgeOf(i: Pick<DItem, 'in_library' | 'title_id' | 'ask'>): Badge {
	if (i.in_library || i.title_id) return 'here';
	if (i.ask && (i.ask.state === 'asked' || i.ask.state === 'approved')) return 'asked';
	return null;
}

/** Hide what you already have (Ben's Yes): drops covers already Here. */
export function hideHave<T extends Pick<DItem, 'in_library' | 'title_id' | 'ask'>>(items: T[], on: boolean): T[] {
	return on ? items.filter((i) => badgeOf(i) !== 'here') : items;
}

/** The "New on Netflix" style rows (Ben's Yes), with TMDB's US service ids. */
export const NEW_ON: { id: number; name: string }[] = [
	{ id: 8, name: 'Netflix' },
	{ id: 337, name: 'Disney+' },
	{ id: 1899, name: 'Max' },
	{ id: 9, name: 'Prime Video' },
	{ id: 350, name: 'Apple TV+' }
];

/** A Discover row: where its covers come from. */
export interface RowPlan {
	key: string;
	title: string;
	note?: string;
	/** The /discover query (without the leading ?). */
	query: string;
}

/** The rows for one kind, top to bottom. because: Library titles for the "Because you have…" rows. */
export function rowPlan(kind: DKind, because: { id: number; name: string; kind: string }[]): RowPlan[] {
	if (kind === 'music' || kind === 'manga') return [];
	if (kind === 'anime') return [{ key: 'anime', title: 'Anime this season', note: 'Airing now in Japan', query: 'row=harbor_anime_season&kind=show' }];
	const k = kind === 'all' ? '' : `&kind=${kind}`;
	const rows: RowPlan[] = [
		{ key: 'popular', title: 'Popular right now', note: kind === 'all' ? 'All kinds' : undefined, query: `row=trending${k}` },
		{ key: 'soon', title: 'Coming soon', note: 'Ask now, it arrives when it comes out', query: `row=upcoming${k}` }
	];
	if (kind === 'all') rows.push({ key: 'anime', title: 'Anime this season', query: 'row=harbor_anime_season&kind=show' });
	for (const b of because.filter((t) => kind === 'all' || t.kind === kind).slice(0, 3)) {
		rows.push({ key: `because-${b.id}`, title: `Because you have ${b.name}`, query: `row=similar&id=${b.id}` });
	}
	for (const s of NEW_ON) rows.push({ key: `new-${s.id}`, title: `New on ${s.name}`, query: `row=harbor_new_on&services=${s.id}&region=US${k}` });
	return rows;
}

/** Library titles the "Because you have…" rows start from: the newest movies and shows, a mix of both. */
export function becauseSeeds(titles: { id: number; name: string; kind: string; added_at?: string }[], n = 3): { id: number; name: string; kind: string }[] {
	const newest = [...titles].filter((t) => t.kind === 'movie' || t.kind === 'show').sort((a, b) => (b.added_at ?? '').localeCompare(a.added_at ?? '') || b.id - a.id);
	const out: { id: number; name: string; kind: string }[] = [];
	const movies = newest.filter((t) => t.kind === 'movie');
	const shows = newest.filter((t) => t.kind === 'show');
	for (let i = 0; out.length < n && (i < movies.length || i < shows.length); i++) {
		if (shows[i] && out.length < n) out.push({ id: shows[i].id, name: shows[i].name, kind: 'show' });
		if (movies[i] && out.length < n) out.push({ id: movies[i].id, name: movies[i].name, kind: 'movie' });
	}
	return out;
}

/** One search result line, whatever its kind. */
export interface Found {
	key: string;
	kind: Exclude<DKind, 'all'>;
	name: string;
	sub: string;
	art?: string;
	state: 'here' | 'asked' | 'new';
	tmdb?: string;
	titleId?: number;
	mbid?: string;
	/** Manga only: the sites it was found on, as the manga engine gave them. */
	manga?: unknown;
}

/** Counts per kind for the chips over the results. */
export function foundCounts(list: Found[]): Record<DKind, number> {
	const c: Record<DKind, number> = { all: list.length, movie: 0, show: 0, anime: 0, music: 0, manga: 0 };
	for (const f of list) c[f.kind]++;
	return c;
}

/** Here first, then Asked, then the rest, keeping the search's own order inside each. */
export function sortFound(list: Found[]): Found[] {
	const rank = { asked: 0, here: 1, new: 2 } as const;
	return list.map((f, i) => ({ f, i })).sort((a, b) => rank[a.f.state] - rank[b.f.state] || a.i - b.i).map((x) => x.f);
}

// ---------- The Add box ----------

export type What = 'all' | 'future' | 'first' | 'pick';

export const WHAT_NAME: Record<What, string> = {
	all: 'Everything',
	future: 'New episodes only',
	first: 'Season 1 only',
	pick: 'Pick seasons'
};

/** The body for POST /shows (people who manage the Library add straight away). */
export function showAddBody(o: { id: string; what: What; folderId: number; rulesId: number; start: boolean }) {
	const some = o.what === 'first' || o.what === 'pick';
	return {
		id: o.id,
		follow: true,
		library_folder_id: o.folderId,
		pick_rules_id: o.rulesId,
		keep_up_to_date: true,
		seasons: o.what === 'future' ? 'future' : some ? 'none' : 'all',
		new_seasons: o.what === 'all' || o.what === 'future' ? 'all' : 'none',
		// Some seasons: they are switched on one by one first, then Harbor looks.
		search_on_add: some ? false : o.start
	};
}

/** The seasons a show's Add box keeps, for Season 1 only and Pick seasons. */
export function seasonsKept(what: What, picked: number[]): number[] {
	if (what === 'first') return [1];
	if (what === 'pick') return [...new Set(picked)].filter((n) => n > 0).sort((a, b) => a - b);
	return [];
}

/** The body for POST /asks (people who ask instead of adding). */
export function askBody(o: { kind: 'movie' | 'show'; tmdb: string; what: What; picked: number[] }) {
	if (o.kind === 'movie') return { id: `tmdb:${o.tmdb}`, follow: true };
	if (o.what === 'future') return { kind: 'show', id: `tmdb:${o.tmdb}`, future_only: true, follow: true };
	return { kind: 'show', id: `tmdb:${o.tmdb}`, seasons: seasonsKept(o.what, o.picked), follow: true };
}

/** "Also get the other 2 in the Dune collection" (Ben's Yes: add the whole collection). */
export function collectionLine(c: { name: string; parts: { tmdb_id: string; in_library?: boolean; title_id?: number; ask?: { state: string } | null }[] } | null | undefined, self: string): { name: string; missing: string[] } | null {
	if (!c) return null;
	const missing = c.parts.filter((p) => p.tmdb_id !== self && badgeOf({ in_library: !!p.in_library, title_id: p.title_id, ask: p.ask ?? null }) === null).map((p) => p.tmdb_id);
	return missing.length ? { name: c.name, missing } : null;
}

// ---------- Requests ----------

export type RTab = 'needs' | 'way' | 'arrived' | 'down' | 'everyone';

export const RTAB_NAME: Record<RTab, string> = {
	needs: 'Needs you',
	way: 'On the way',
	arrived: 'Arrived',
	down: 'Turned down',
	everyone: 'Everyone'
};

export function tabOf(a: Pick<Ask, 'state'>): Exclude<RTab, 'everyone'> {
	if (a.state === 'asked') return 'needs';
	if (a.state === 'approved') return 'way';
	if (a.state === 'available') return 'arrived';
	return 'down';
}

export const parseRTab = (v: string | null): RTab => (v && v in RTAB_NAME ? (v as RTab) : 'needs');

/** Short reasons to turn a request down (Ben's Yes); the person sees it in Glowfin. */
export const TURN_DOWN_REASONS = ['It is already here', 'It is not out yet', 'It is too big', 'Not for this house'];

/** The kind word and colour on a request row. */
export function askKind(a: Pick<Ask, 'kind'>, anime = false): Exclude<DKind, 'all'> {
	if (a.kind === 'artist') return 'music';
	if (a.kind === 'show' && anime) return 'anime';
	return a.kind === 'show' ? 'show' : 'movie';
}

/** Where an approved request is now, in one word, with its colour. */
export function whereWord(lane: string | undefined, trouble: boolean): { word: string; tone: 'info' | 'wait' | 'fail' | 'ok' } {
	if (trouble) return { word: 'Problem', tone: 'fail' };
	switch (lane) {
		case 'coming':
		case 'inspection':
			return { word: 'Coming in', tone: 'info' };
		case 'landed':
			return { word: 'Arrived', tone: 'ok' };
		case 'looking':
			return { word: 'Looking', tone: 'info' };
		default:
			return { word: 'Waiting', tone: 'wait' };
	}
}

/** "2 hours ago", "40 min ago", "3 days ago". */
export function agoWords(iso: string | undefined, now: Date): string {
	if (!iso) return '';
	const s = Math.max(0, (now.getTime() - new Date(iso).getTime()) / 1000);
	if (s < 60) return 'just now';
	if (s < 3600) return `${Math.round(s / 60)} min ago`;
	if (s < 86400) {
		const h = Math.round(s / 3600);
		return `${h} ${h === 1 ? 'hour' : 'hours'} ago`;
	}
	const d = Math.round(s / 86400);
	return `${d} ${d === 1 ? 'day' : 'days'} ago`;
}

export function bytesWords(n: number): string {
	if (n <= 0) return '–';
	const gb = n / 1e9;
	if (gb >= 1000) return `${(gb / 1000).toFixed(1)} TB`;
	if (gb >= 10) return `${Math.round(gb)} GB`;
	return `${gb.toFixed(1)} GB`;
}

export const MOSTLY_WORD: Record<string, string> = { movie: 'Movies', show: 'Shows', anime: 'Anime', music: 'Music', '': '–' };

// ---------- Who can ask ----------

export type AskRule = 'owner' | 'auto' | 'approve' | 'cant';

export const ASK_RULE_NAME: Record<AskRule, string> = { owner: 'Owner', auto: 'Auto-approved', approve: 'You approve', cant: "Can't ask" };

/** What a person's requests do now, from their role and permissions. */
export function ruleOf(u: { role: string; perms: string[] }): AskRule {
	if (u.role === 'owner') return 'owner';
	if (!u.perms.includes('ask') && !u.perms.includes('approve')) return 'cant';
	return u.perms.includes('approve') || u.perms.includes('auto_approve') ? 'auto' : 'approve';
}

/** The permissions after picking a rule; everything else they had stays. */
export function permsFor(rule: Exclude<AskRule, 'owner'>, perms: string[]): string[] {
	const rest = perms.filter((p) => p !== 'ask' && p !== 'auto_approve');
	if (rule === 'auto') return [...rest, 'ask', 'auto_approve'];
	if (rule === 'approve') return [...rest, 'ask'];
	return rest;
}

/** A person's weekly limit in words: their own, else the house default; 0 is no limit. */
export function limitWords(own: number | null | undefined, house: number, noLimit: boolean): string {
	if (noLimit) return 'No limit';
	const n = own ?? house;
	return n > 0 ? `${n} a week` : 'No limit';
}
