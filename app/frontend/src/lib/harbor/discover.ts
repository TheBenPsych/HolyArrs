// Harbor's Discover and Requests (redesign 3, part 3; the pages themselves are
// from redesign 4, batch 2). What a kind is called, what adding or asking
// sends, and who may ask. Kept apart from the Svelte files so it is testable
// without a browser. What the pages say is in finding.ts and requests.ts.

// ---------- Discover ----------

export type DKind = 'all' | 'movie' | 'show' | 'anime' | 'music' | 'book' | 'manga';

export const DKINDS: { id: DKind; label: string; one: string }[] = [
	{ id: 'all', label: 'Everything', one: '' },
	{ id: 'movie', label: 'Movies', one: 'Movie' },
	{ id: 'show', label: 'Shows', one: 'Show' },
	{ id: 'anime', label: 'Anime', one: 'Anime' },
	{ id: 'music', label: 'Music', one: 'Music' },
	{ id: 'book', label: 'Books', one: 'Book' },
	{ id: 'manga', label: 'Manga', one: 'Manga' }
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

/** The services of the "New on" row, with TMDB's US service ids. */
export const NEW_ON: { id: number; name: string }[] = [
	{ id: 8, name: 'Netflix' },
	{ id: 337, name: 'Disney+' },
	{ id: 1899, name: 'Max' },
	{ id: 9, name: 'Prime Video' },
	{ id: 350, name: 'Apple TV+' }
];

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

// ---------- Adding and asking ----------

export type What = 'all' | 'future' | 'pick';

/** The body for POST /shows (people who manage the Library add straight away). */
export function showAddBody(o: { id: string; what: What; picked?: number[]; folderId: number; rulesId: number; start: boolean }) {
	const some = o.what === 'pick';
	return {
		id: o.id,
		follow: true,
		library_folder_id: o.folderId,
		pick_rules_id: o.rulesId,
		keep_up_to_date: true,
		seasons: o.what === 'future' ? 'future' : some ? 'none' : 'all',
		// Some seasons go in the same ask, so Harbor adds, switches them on and looks in one go.
		...(some ? { season_numbers: seasonsKept(o.what, o.picked ?? []) } : {}),
		new_seasons: o.what === 'all' || o.what === 'future' ? 'all' : 'none',
		search_on_add: o.start
	};
}

/** The seasons of a pick of some. */
export function seasonsKept(what: What, picked: number[]): number[] {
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

export function bytesWords(n: number): string {
	if (n <= 0) return '–';
	const gb = n / 1e9;
	if (gb >= 1000) return `${(gb / 1000).toFixed(1)} TB`;
	if (gb >= 10) return `${Math.round(gb)} GB`;
	return `${gb.toFixed(1)} GB`;
}

// ---------- Who can ask ----------

export type AskRule = 'owner' | 'auto' | 'approve' | 'cant';

export const ASK_RULE_NAME: Record<AskRule, string> = { owner: 'Owner', auto: 'Always yes', approve: 'You decide', cant: "Can't ask" };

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
