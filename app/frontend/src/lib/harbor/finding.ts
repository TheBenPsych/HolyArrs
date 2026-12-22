// Harbor's one Discover page (redesign 4, batch 2, Ben 2026-12-21): the plain
// rules behind it. What a cover says, what the words under an open title say,
// how big it will be and what space is left. Kept apart from the Svelte files
// so they are testable without a browser.
import type { Ask } from '#lib/core/types.ts';
import type { BoardCard } from './board.ts';
import { bytesWords, type DItem, type DKind } from './discover.ts';
import { leftShort } from './tonight.ts';

export type CoverKind = 'movie' | 'show' | 'artist' | 'book' | 'manga';

/** One cover on Discover, whatever it is and wherever it was found. */
export interface Cover {
	key: string;
	kind: CoverKind;
	name: string;
	year?: number;
	art?: string;
	wide?: string;
	story?: string;
	genres?: string[];
	anime?: boolean;
	tmdb?: string;
	mbid?: string;
	titleId?: number;
	/** What the server said when the page was read; live news wins over it. */
	was: 'new' | 'here' | 'asked' | 'approved';
	/** The day it comes out, for Out soon. */
	out?: string;
	/** Manga only: the sites it was found on, as the manga engine gave them. */
	on?: unknown[];
	/** Books only: who wrote it, its key in the book search, and its page here when it is on the shelf. */
	author?: string;
	bookKey?: string;
	bookId?: string;
}

/** One answer of the book search (Glowfin's helper asks Open Library, then its backups). */
export interface FoundBook { key: string; name: string; author: string; year?: number | null; cover?: string | null; have?: string | null; asked?: string | null }

export const coverOfBook = (b: FoundBook): Cover => ({
	key: coverKey('book', b.key), kind: 'book', name: b.name, author: b.author, year: b.year ?? undefined, art: b.cover ?? undefined, bookKey: b.key, bookId: b.have ?? undefined,
	was: b.have ? 'here' : b.asked ? 'approved' : 'new'
});

export const isAnime = (i: { lang?: string; original_language?: string; genres?: string[] }): boolean =>
	(i.lang ?? i.original_language) === 'ja' && (i.genres ?? []).some((g) => /anim/i.test(g));

export const coverKey = (kind: string, id: string | number | undefined) => `${kind}:${id ?? ''}`;

export function coverOf(i: DItem & { lang?: string; backdrop?: string; out?: string }): Cover {
	const state = i.ask?.state;
	return {
		key: coverKey(i.kind, i.tmdb_id), kind: i.kind, name: i.name, year: i.year, art: i.poster, wide: i.backdrop, story: i.overview, genres: i.genres,
		anime: isAnime(i), tmdb: i.tmdb_id, titleId: i.title_id, out: i.out,
		was: i.in_library || i.title_id ? 'here' : state === 'asked' ? 'asked' : state === 'approved' ? 'approved' : 'new'
	};
}

/** Where a cover belongs among the tabs. */
export const tabOfCover = (c: Pick<Cover, 'kind' | 'anime'>): Exclude<DKind, 'all'> => (c.anime ? 'anime' : c.kind === 'artist' ? 'music' : c.kind);

export type Standing = 'new' | 'asked' | 'looking' | 'coming' | 'trouble' | 'here';

export interface State {
	at: Standing;
	/** The words under the cover; '' when there is nothing to say. */
	words: string;
	/** 0 to 1 while it downloads. */
	progress?: number;
	card?: BoardCard;
	askId?: number;
}

/**
 * standing says where a title is now. live: its card on Home and Downloads;
 * mine: what was pressed here a moment ago; whole: a movie in the Library
 * whose file is there (undefined: not known, so nothing is claimed).
 */
export function standing(c: Cover, o: { live?: BoardCard; ask?: Ask; mine?: 'got' | 'asked'; approver: boolean; whole?: boolean }): State {
	const card = o.live;
	const askId = card?.askId ?? o.ask?.id;
	if (card && card.lane === 'asked') return { at: 'asked', words: o.approver ? 'Waiting for your yes' : 'Waiting for a yes', card, askId };
	if (card?.trouble) return { at: 'trouble', words: 'Needs a look', card, askId };
	if (card?.lane === 'coming') return { at: 'coming', words: card.paused ? 'Paused' : card.eta ? leftShort(card.eta) : 'On its way', progress: card.progress ?? 0, card, askId };
	if (card?.lane === 'inspection') return { at: 'coming', words: 'Almost there', progress: 1, card, askId };
	if (card?.lane === 'looking') return { at: 'looking', words: card.notOut ? 'Comes in when it is out' : 'Looking for a copy', card, askId };
	if (card?.lane === 'landed') return { at: 'here', words: 'On Glowfin', card, askId };
	if (o.mine === 'asked') return { at: 'asked', words: o.approver ? 'Waiting for your yes' : 'Waiting for a yes', askId };
	if (o.mine === 'got') return { at: 'looking', words: 'Looking for a copy', askId };
	if (c.was === 'asked') return { at: 'asked', words: o.approver ? 'Waiting for your yes' : 'Waiting for a yes', askId };
	if (c.was === 'approved') return { at: 'looking', words: 'Looking for a copy', askId };
	if (c.was === 'here') return o.whole === false ? { at: 'looking', words: 'Looking for a copy' } : { at: 'here', words: c.kind === 'movie' || c.kind === 'show' || c.kind === 'book' ? 'On Glowfin' : 'In your Library' };
	return { at: 'new', words: '' };
}

// ---------- The box ----------

/** The chips under the box. Each puts plain words in it, so typing them yourself works the same. */
export const MOODS: { name: string; words: string; only?: DKind[] }[] = [
	{ name: 'Scary', words: 'scary' },
	{ name: 'Funny', words: 'funny' },
	{ name: 'Family', words: 'family' },
	{ name: 'Space', words: 'space' },
	{ name: 'Action', words: 'action' },
	{ name: 'Mystery', words: 'mystery' },
	{ name: 'From the 90s', words: 'from the 90s' },
	{ name: 'Under 2 hours', words: 'under 2 hours', only: ['all', 'movie'] },
	{ name: 'Rated 8 or more', words: 'rated 8 or more' }
];

const spaced = (s: string) => ` ${s.toLowerCase().trim().replace(/\s+/g, ' ')} `;

/** Whether a chip's words are in the box. */
export const moodOn = (text: string, words: string): boolean => spaced(text).includes(spaced(words));

/** The box after pressing a chip: its words come in, or go out again. Moods go in front of the rest ("scary" + "from the 90s"). */
export function toggleMood(text: string, words: string): string {
	const has = spaced(text);
	if (has.includes(spaced(words))) return has.replace(spaced(words), ' ').trim();
	const one = !words.includes(' ');
	return (one ? `${words} ${text.trim()}` : `${text.trim()} ${words}`).trim();
}

// ---------- What an open title says ----------

export interface Details {
	overview?: string;
	genres?: string[];
	runtime_minutes?: number;
	score?: number;
	backdrop?: string;
	backdrops?: string[];
	videos?: unknown[];
	seasons?: { number: number; episode_count: number; year?: number }[];
	next_episode?: { season: number; air_date?: string };
	dates?: { theaters?: string; digital?: string; first_air?: string };
	collection?: { name: string; parts: { tmdb_id: string; name: string; in_library?: boolean; title_id?: number; ask?: { state: string } | null }[] };
}

export function lengthWords(min: number | undefined): string {
	if (!min || min <= 0) return '';
	const h = Math.floor(min / 60);
	return h ? (min % 60 ? `${h} h ${min % 60} min` : `${h} h`) : `${min} min`;
}

/** "2024, 1 h 47 min, Comedy, rated 7.8". */
export function factLine(c: Pick<Cover, 'kind' | 'year' | 'genres' | 'author'>, d: Details | null): string {
	const bits: string[] = [c.author ?? ''];
	if (c.year) bits.push(String(c.year));
	const n = (d?.seasons ?? []).filter((s) => s.number > 0).length;
	if (c.kind === 'show' && n) bits.push(`${n} ${n === 1 ? 'season' : 'seasons'}`);
	if (c.kind === 'movie') bits.push(lengthWords(d?.runtime_minutes));
	bits.push(...(d?.genres ?? c.genres ?? []).slice(0, 2));
	if (d?.score) bits.push(`rated ${d.score.toFixed(1)}`);
	return bits.filter(Boolean).join(', ');
}

/** A day as "Jan 12", with the year when it is not this year or the next few months. */
export function dayWords(iso: string, now: Date): string {
	const d = /^\d{4}-\d{2}-\d{2}$/.test(iso) ? new Date(`${iso}T12:00:00`) : new Date(iso);
	const far = d.getFullYear() !== now.getFullYear() && Math.abs(d.getTime() - now.getTime()) > 120 * 86_400_000;
	return d.toLocaleDateString('en-US', { month: 'short', day: 'numeric', ...(far ? { year: 'numeric' } : {}) });
}

/** "Fri, Jan 9" over a cover of Out soon. */
export function soonWords(iso: string, now: Date): string {
	const d = new Date(`${iso}T12:00:00`);
	const days = Math.round((d.getTime() - now.getTime()) / 86_400_000);
	const day = d.toLocaleDateString('en-US', { weekday: 'short', month: 'short', day: 'numeric' });
	if (days <= 0) return 'Today';
	return days === 1 ? 'Tomorrow' : day;
}

/** Why a title that can be asked for will not come in right away; null when it can. */
export function notOutLine(c: Pick<Cover, 'kind' | 'out'>, d: Details | null, now: Date): string | null {
	const later = (iso: string | undefined) => !!iso && new Date(iso.length === 10 ? `${iso}T12:00:00` : iso) > now;
	if (c.kind === 'movie') {
		const dt = d?.dates;
		if (later(dt?.digital)) return `Not out to watch at home until ${dayWords(dt!.digital!, now)}. It waits, then comes in by itself.`;
		const cinema = dt?.theaters ?? c.out;
		if (!dt?.digital && later(cinema)) return `In cinemas from ${dayWords(cinema!, now)}. It comes in by itself once there is a copy to watch at home.`;
		return null;
	}
	if (c.kind === 'show') {
		const first = d?.dates?.first_air ?? c.out;
		if (later(first)) return `Starts ${dayWords(first!, now)}. Each episode comes in by itself after it airs.`;
	}
	return null;
}

/** Usual sizes here, in bytes: per movie, per episode of a show, per episode of anime. */
export interface Sizes { movie: number; show: number; anime: number }

/** About how big it will be; 0 when nobody can tell. more: other movies of the series that come along. */
export function sizeOf(c: Pick<Cover, 'kind' | 'anime'>, d: Details | null, seasons: number[] | 'all', sizes: Sizes | null, more = 0): number {
	if (!sizes) return 0;
	if (c.kind === 'movie') return sizes.movie * (1 + more);
	if (c.kind !== 'show') return 0;
	const one = (c.anime ? sizes.anime : sizes.show) || sizes.show;
	const eps = (d?.seasons ?? []).filter((s) => s.number > 0 && (seasons === 'all' || seasons.includes(s.number))).reduce((n, s) => n + s.episode_count, 0);
	return one * eps;
}

/** "About 29 GB. Space left after that: 8.2 TB." tight: it does not fit, or barely. */
export function sizeLine(size: number, free: number | null): { text: string; tight: boolean } | null {
	if (size <= 0) return null;
	const about = `About ${bytesWords(size)}.`;
	if (free == null || free <= 0) return { text: about, tight: false };
	if (size >= free) return { text: `${about} Only ${bytesWords(free)} is left.`, tight: true };
	return { text: `${about} Space left after that: ${bytesWords(free - size)}.`, tight: free - size < 50e9 };
}

/** The free space of the folder's disk; without a folder, the largest one. */
export function freeOf(folders: { id: number; free_space: number }[], id: number): number | null {
	const own = folders.find((f) => f.id === id)?.free_space;
	if (own && own > 0) return own;
	const all = folders.map((f) => f.free_space).filter((n) => n > 0);
	return all.length ? Math.max(...all) : null;
}

/** How a season pick reads to the server: every season, only what comes next, or some. */
export function whatOf(all: number[], picked: number[]): 'all' | 'future' | 'pick' {
	if (!picked.length) return all.length ? 'future' : 'all';
	return picked.length >= all.length ? 'all' : 'pick';
}

/** The sentence after the seasons: what else comes in. */
export function seasonsLine(all: number[], picked: number[]): string {
	const w = whatOf(all, picked);
	if (w === 'all') return 'New episodes come in by themselves.';
	if (w === 'future') return 'Only episodes that come out from now on.';
	const s = [...picked].sort((a, b) => a - b);
	return s.length === 1 ? `Only season ${s[0]}.` : `Only seasons ${s.slice(0, -1).join(', ')} and ${s.at(-1)}.`;
}

/** How many covers sit on one line of a wrapping grid, so an open title goes right under its own line. */
export function rowEnd(index: number, columns: number, total: number): number {
	if (columns < 1) return total;
	return Math.min(total, (Math.floor(index / columns) + 1) * columns);
}
