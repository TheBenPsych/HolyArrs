// Harbor's Library pages (redesign 3, part 2; redrawn in redesign 4, batch 4).
// Movies, Shows, Anime, Music and Manga all work the same way: pictures or a
// list, filters as tabs, and covers that are only in full colour as far as the
// title is here. Extras Ben said yes to: an A to Z jump bar, space by kind,
// and each page remembers pictures or list. Plain logic only, so it is testable.
import type { TitleView } from '#lib/core/types.ts';
import { gb, isNewThisWeek, shelfOf, stillAiring, type ShelfId } from './shelves.ts';

const plural = (n: number, one: string, many = `${one}s`) => `${n.toLocaleString('en-US')} ${n === 1 ? one : many}`;

// ---------- Pictures or list, remembered per page ----------

export type LibView = 'pictures' | 'list';

const viewKey = (k: ShelfId) => `harbor.library.view.${k}`;

export function loadView(k: ShelfId, store: Pick<Storage, 'getItem'> | null = safeStore()): LibView {
	try {
		return store?.getItem(viewKey(k)) === 'list' ? 'list' : 'pictures';
	} catch {
		return 'pictures';
	}
}

export function saveView(k: ShelfId, v: LibView, store: Pick<Storage, 'setItem'> | null = safeStore()): void {
	try {
		store?.setItem(viewKey(k), v);
	} catch {
		/* private window: the choice still holds for this visit */
	}
}

function safeStore(): Storage | null {
	try {
		return typeof localStorage === 'undefined' ? null : localStorage;
	} catch {
		return null;
	}
}

// ---------- What is going on with a title ----------

/** Episodes (or songs) that are out, for a show or an artist. */
export function airedOf(t: TitleView): number {
	if (t.kind === 'show' && t.show) return Math.max(0, t.show.episodes - (t.show.not_out_yet ?? 0));
	if (t.kind === 'artist' && t.artist) return Math.max(0, t.artist.tracks - (t.artist.not_out_yet ?? 0));
	return 1;
}

export function hereOf(t: TitleView): number {
	if (t.kind === 'show') return t.show?.in_library ?? 0;
	if (t.kind === 'artist') return t.artist?.in_library ?? 0;
	return t.slots.some((s) => s.state === 'in_library' || s.state === 'better_wanted' || !!s.file) ? 1 : 0;
}

/** How many episodes, songs or copies are coming in right now. */
export function comingOf(t: TitleView): number {
	if (t.kind === 'show') return t.show?.downloading ?? 0;
	if (t.kind === 'artist') return t.artist?.downloading ?? 0;
	return t.slots.some((s) => s.download?.active || s.state === 'downloading' || s.state === 'importing' || s.state === 'chosen') ? 1 : 0;
}

/** How many are out, followed and not here. */
export function missingOf(t: TitleView): number {
	if (!t.keep_up_to_date) return 0;
	if (t.kind === 'show') return Math.max(0, t.show?.missing ?? 0);
	if (t.kind === 'artist') return Math.max(0, t.artist?.missing ?? 0);
	if (hereOf(t) || comingOf(t)) return 0;
	return t.slots.some((s) => s.state === 'wanted' || s.state === 'failed' || s.state === 'searching' || s.state === 'stalled') ? 1 : 0;
}

export function isEnded(t: TitleView): boolean {
	return t.kind === 'show' && /end|cancel/i.test(t.show?.status ?? '') && !stillAiring(t);
}

/**
 * How far a cover is filled with colour. A download fills it with a moving
 * waterline; a show shows how much of what has come out is here, without the
 * line; a movie that is not here is grey. p is null for full colour.
 */
export function tideOf(t: TitleView): { p: number | null; dim: boolean; still: boolean } {
	const here = hereOf(t);
	if (t.kind === 'movie') {
		if (comingOf(t) > 0 && !here) return { p: Math.min(1, Math.max(0, t.slots.find((s) => s.download?.active)?.download?.progress ?? 0)), dim: true, still: false };
		return { p: null, dim: !here, still: true };
	}
	const aired = airedOf(t);
	if (!here) return { p: null, dim: true, still: true };
	return here < aired ? { p: here / aired, dim: true, still: true } : { p: null, dim: false, still: true };
}

const DAY = 86_400_000;
const weekday = (ms: number) => new Date(ms).toLocaleDateString('en-US', { weekday: 'short' });

function dayStart(ms: number): number {
	const d = new Date(ms);
	d.setHours(0, 0, 0, 0);
	return d.getTime();
}

/** The next episode comes out within a week: its day ("Tue"), else "". */
export function nextDay(t: TitleView, now = Date.now()): string {
	const at = t.show?.next_air_date ? Date.parse(t.show.next_air_date) : NaN;
	if (!Number.isFinite(at)) return '';
	const days = Math.round((dayStart(at) - dayStart(now)) / DAY);
	if (days < 0 || days > 6) return '';
	return days === 0 ? 'today' : days === 1 ? 'tomorrow' : weekday(at);
}

function arrivedToday(t: TitleView, now: number): boolean {
	const at = Date.parse(t.last_activity ?? t.added_at ?? '');
	return Number.isFinite(at) && dayStart(at) === dayStart(now) && hereOf(t) > 0;
}

export type TagTone = 'here' | 'coming' | 'wait' | '';

/** The second line under a cover: "4 seasons", "2025", "5 albums". */
export function underLine(t: TitleView): string {
	if (t.kind === 'show' && t.show) {
		const n = t.show.season_count ?? t.show.seasons?.filter((s) => s.number > 0).length ?? 0;
		return n ? plural(n, 'season') : t.year ? String(t.year) : '';
	}
	if (t.kind === 'artist' && t.artist) return plural(t.artist.included || t.artist.albums, 'album');
	return t.year ? String(t.year) : '';
}

/** The one line under a cover's name: what is going on with it, else its seasons or year. */
export function coverWords(t: TitleView, now = Date.now()): { text: string; tone: TagTone } {
	const coming = comingOf(t);
	if (coming > 0) {
		if (t.kind !== 'movie') return { text: `${coming.toLocaleString('en-US')} coming in`, tone: 'coming' };
		const p = t.slots.find((s) => s.download?.active)?.download?.progress;
		return { text: p ? `${Math.floor(Math.min(1, p) * 100)}% here` : 'Coming in', tone: 'coming' };
	}
	const missing = missingOf(t);
	if (missing > 0) return { text: t.kind === 'movie' ? 'Missing' : `${missing.toLocaleString('en-US')} missing`, tone: 'wait' };
	if (arrivedToday(t, now)) return { text: 'New today', tone: 'here' };
	const next = nextDay(t, now);
	if (next) return { text: `New episode ${next}`, tone: '' };
	return { text: underLine(t), tone: '' };
}

/** The list's "here" column: "38 of 38", "16 of 20 songs", "Here". */
export function hereWords(t: TitleView): string {
	if (t.kind === 'show') return `${hereOf(t)} of ${airedOf(t)}`;
	if (t.kind === 'artist') return `${hereOf(t)} of ${plural(airedOf(t), 'song')}`;
	return hereOf(t) ? 'Here' : 'Not here';
}

/** The list's last column: one plain line and its colour. */
export function nextWords(t: TitleView, now = Date.now()): { text: string; tone: TagTone } {
	const w = coverWords(t, now);
	if (w.text !== underLine(t)) return w;
	if (t.kind === 'movie' && t.slots.some((s) => s.state === 'not_out_yet')) return { text: 'Not out yet', tone: '' };
	if (isEnded(t) && hereOf(t) >= airedOf(t)) return { text: 'All here, ended', tone: '' };
	if (!t.keep_up_to_date) return { text: 'Not followed', tone: '' };
	if (hereOf(t) >= airedOf(t)) return { text: 'All here', tone: '' };
	return { text: hereWords(t), tone: '' };
}

// ---------- Quick filter chips ----------

export type LibChip = 'all' | 'missing' | 'downloading' | 'new' | 'nosubs' | 'ended' | 'unfollowed';

export function chipsFor(k: ShelfId): LibChip[] {
	if (k === 'show' || k === 'anime') return ['all', 'missing', 'downloading', 'new', 'nosubs', 'ended', 'unfollowed'];
	if (k === 'manga') return ['all'];
	if (k === 'artist') return ['all', 'missing', 'downloading', 'new', 'unfollowed'];
	return ['all', 'missing', 'downloading', 'new', 'nosubs', 'unfollowed'];
}

export function chipName(c: LibChip): string {
	switch (c) {
		case 'missing':
			return 'Missing';
		case 'downloading':
			return 'Coming in';
		case 'new':
			return 'New this week';
		case 'nosubs':
			return 'No subtitles';
		case 'ended':
			return 'Ended';
		case 'unfollowed':
			return 'Not followed';
		default:
			return 'All';
	}
}

export function readChip(v: string | null, k: ShelfId): LibChip {
	const c = (v ?? 'all') as LibChip;
	return chipsFor(k).includes(c) ? c : 'all';
}

/** noSubs: the titles with a video that still needs subtitles (from the Subtitles page). */
export function passesChip(t: TitleView, c: LibChip, now = Date.now(), noSubs?: ReadonlySet<number>): boolean {
	switch (c) {
		case 'missing':
			return missingOf(t) > 0;
		case 'downloading':
			return comingOf(t) > 0;
		case 'new':
			return isNewThisWeek(t, now);
		case 'nosubs':
			return !!noSubs?.has(t.id);
		case 'ended':
			return isEnded(t);
		case 'unfollowed':
			return !t.keep_up_to_date;
		default:
			return true;
	}
}

export function chipCounts(ts: TitleView[], k: ShelfId, now = Date.now(), noSubs?: ReadonlySet<number>): Record<LibChip, number> {
	const out: Record<LibChip, number> = { all: 0, missing: 0, downloading: 0, new: 0, nosubs: 0, ended: 0, unfollowed: 0 };
	for (const t of ts) for (const c of chipsFor(k)) if (passesChip(t, c, now, noSubs)) out[c]++;
	return out;
}

// ---------- Sorting and the A to Z jump bar ----------

export type LibSort = 'added' | 'name' | 'year' | 'size';

export const LIB_SORT_NAME: Record<LibSort, string> = { added: 'Recently added', name: 'A to Z', year: 'Newest first', size: 'Biggest first' };

export function readLibSort(v: string | null): LibSort {
	return v && v in LIB_SORT_NAME ? (v as LibSort) : 'added';
}

const bareName = (n: string) => n.replace(/^(the|a|an)\s+/i, '');

/** The letter a title files under: "The Bear" under B, numbers and the rest under #. */
export function letterOf(name: string): string {
	const c = bareName(name.trim()).normalize('NFD').charAt(0).toUpperCase();
	return c >= 'A' && c <= 'Z' ? c : '#';
}

export const LETTERS = ['#', ...'ABCDEFGHIJKLMNOPQRSTUVWXYZ'];

export function sortLibrary(ts: TitleView[], by: LibSort): TitleView[] {
	const byName = (a: TitleView, b: TitleView) => {
		const la = letterOf(a.name), lb = letterOf(b.name);
		if (la !== lb) return la === '#' ? -1 : lb === '#' ? 1 : la < lb ? -1 : 1;
		return bareName(a.name).localeCompare(bareName(b.name), 'en', { sensitivity: 'base' });
	};
	const added = (t: TitleView) => (t.added_at ? Date.parse(t.added_at) || 0 : 0);
	const out = [...ts];
	switch (by) {
		case 'name':
			return out.sort(byName);
		case 'year':
			return out.sort((a, b) => (b.year ?? 0) - (a.year ?? 0) || byName(a, b));
		case 'size':
			return out.sort((a, b) => (b.size_bytes ?? 0) - (a.size_bytes ?? 0) || byName(a, b));
		default:
			return out.sort((a, b) => added(b) - added(a) || byName(a, b));
	}
}

/** Where each letter starts in a list sorted A to Z (letters with nothing are left out). */
export function letterStarts(ts: TitleView[]): Map<string, number> {
	const out = new Map<string, number>();
	ts.forEach((t, i) => {
		const l = letterOf(t.name);
		if (!out.has(l)) out.set(l, i);
	});
	return out;
}

// ---------- Space by kind ----------

export interface KindSpace {
	id: ShelfId;
	bytes: number;
}

/** How much space each kind uses, biggest first (kinds with nothing left out). */
export function spaceByKind(ts: TitleView[]): KindSpace[] {
	const by = new Map<ShelfId, number>();
	for (const t of ts) {
		const k = shelfOf(t);
		if (k) by.set(k, (by.get(k) ?? 0) + (t.size_bytes ?? 0));
	}
	return [...by.entries()].filter(([, b]) => b > 0).map(([id, bytes]) => ({ id, bytes })).sort((a, b) => b.bytes - a.bytes);
}

const COUNTED: Record<ShelfId, [string, string]> = { movie: ['movie', 'movies'], show: ['show', 'shows'], anime: ['anime', 'anime'], artist: ['artist', 'artists'], manga: ['series', 'series'] };

/** The page's name is how many there are: "24 movies". */
export function libTitle(k: ShelfId, n: number): string {
	return n ? plural(n, ...COUNTED[k]) : `No ${COUNTED[k][1]} yet`;
}

/** The line under it says how they are: "1 is missing", "3 have something missing", "nothing is missing". */
export function libState(k: ShelfId, ts: TitleView[]): string {
	const missing = ts.filter((t) => missingOf(t) > 0).length;
	if (missing) return k === 'movie' ? `${missing.toLocaleString('en-US')} ${missing === 1 ? 'is' : 'are'} missing` : `${missing.toLocaleString('en-US')} ${missing === 1 ? 'has' : 'have'} something missing`;
	const coming = ts.filter((t) => comingOf(t) > 0).length;
	return coming ? `${coming.toLocaleString('en-US')} coming in` : 'nothing is missing';
}

/** The Add button's words for each page. */
export const ADD_WORD: Record<ShelfId, string> = { movie: 'Add a movie', show: 'Add a show', anime: 'Add anime', artist: 'Add an artist', manga: 'Add manga' };
/** The Find field's words: "Find in Shows". */
export const KIND_NAME: Record<ShelfId, string> = { movie: 'Movies', show: 'Shows', anime: 'Anime', artist: 'Music', manga: 'Manga' };

// ---------- The Missing page ----------

/** One row from GET /harbor/missing. */
export interface MissingRow {
	title_id: number;
	tab: MissingTab;
	what: string;
	count: number;
	aired_at?: string;
	last_look?: string;
	next_look?: string;
	reason?: string;
	failed?: boolean;
}

export type MissingTab = 'missing' | 'specials' | 'better' | 'waiting';

export const MISSING_TAB_NAME: Record<MissingTab, string> = { missing: 'Missing', specials: 'Specials', better: 'Could be better', waiting: 'Waiting to come out' };

/** The Missing page's name says what the open tab holds. */
export function missingTitle(tab: MissingTab, n: number, cut = false): string {
	switch (tab) {
		case 'specials':
			return n ? `${plural(n, 'title')} ${n === 1 ? 'has' : 'have'} missing specials` : 'No specials are missing';
		case 'better':
			return n ? `${cut ? 'More than ' : ''}${plural(n, 'title')} could be better` : 'Every copy is good enough';
		case 'waiting':
			return n ? `${plural(n, 'title')} still to come out` : 'Nothing is waiting to come out';
		default:
			return n ? `${plural(n, 'title')} ${n === 1 ? 'has' : 'have'} something missing` : 'Nothing is missing';
	}
}

export function readMissingTab(v: string | null): MissingTab {
	return v === 'specials' || v === 'better' || v === 'waiting' ? v : 'missing';
}

/** "Aired Sunday", "Aired last week", "Aired January", "Aired 2020", "Comes out Dec 9"; movies and albums say "Out". */
export function whenWords(kind: string, iso: string | undefined, now = Date.now()): string {
	const verb = kind === 'show' ? 'Aired' : 'Out';
	const at = iso ? Date.parse(iso) : NaN;
	if (!Number.isFinite(at)) return kind === 'artist' ? 'Album' : '';
	const days = Math.round((dayStart(now) - dayStart(at)) / DAY);
	const d = new Date(at);
	if (days < 0) return `Comes out ${d.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: d.getFullYear() === new Date(now).getFullYear() ? undefined : 'numeric' })}`;
	if (days === 0) return `${verb} today`;
	if (days === 1) return `${verb} yesterday`;
	if (days < 7) return `${verb} ${d.toLocaleDateString('en-US', { weekday: 'long' })}`;
	if (days < 14) return `${verb} last week`;
	if (d.getFullYear() === new Date(now).getFullYear()) return `${verb} ${d.toLocaleDateString('en-US', { month: 'long' })}`;
	if (days < 60) return `${verb} last month`;
	return `${verb} ${d.getFullYear()}`;
}

function agoWords(at: number, now: number): string {
	const mins = Math.round((now - at) / 60_000);
	if (mins < 2) return 'just now';
	if (mins < 60) return `${mins} minutes ago`;
	const hours = Math.round(mins / 60);
	if (hours < 6) return hours === 1 ? 'an hour ago' : `${hours} hours ago`;
	if (dayStart(at) === dayStart(now)) return new Date(at).getHours() < 12 ? 'this morning' : 'today';
	if (dayStart(at) === dayStart(now - DAY)) return 'yesterday';
	const days = Math.round((dayStart(now) - dayStart(at)) / DAY);
	return days < 30 ? `${days} days ago` : 'over a month ago';
}

/** The "Last look" column: when Harbor last looked and why that found nothing. */
export function lastLookWords(r: Pick<MissingRow, 'last_look' | 'next_look' | 'reason' | 'failed' | 'tab'>, now = Date.now()): string {
	if (r.tab === 'waiting') return 'Comes in by itself once it is out';
	const at = r.last_look ? Date.parse(r.last_look) : NaN;
	const next = r.next_look ? Date.parse(r.next_look) : NaN;
	const why = (r.reason ?? '').trim().replace(/\.$/, '');
	if (Number.isFinite(at)) {
		const when = `Looked ${agoWords(at, now)}`;
		if (why) return `${when}: ${why.charAt(0).toLowerCase()}${why.slice(1)}`;
		if (r.tab === 'better') return `${when}, nothing better yet`;
		return `${when}, none found yet`;
	}
	if (Number.isFinite(next) && next > now) return `Next look at ${new Date(next).toLocaleTimeString('en-US', { hour: 'numeric', minute: new Date(next).getMinutes() ? '2-digit' : undefined })}`;
	if (why) return why;
	return 'Not looked for yet';
}

// ---------- The Leaving soon page ----------

/** "3 titles leave in 7 days": how many, and how long the last of them has. days: whole days each one has left. */
export function leavingTitle(days: number[]): string {
	if (!days.length) return 'Nothing is leaving';
	const last = Math.max(...days);
	return `${plural(days.length, 'title')} ${days.length === 1 ? 'leaves' : 'leave'} ${last === 0 ? 'today' : last === 1 ? 'by tomorrow' : `within ${last} days`}`;
}
