// Harbor's Calendar (redesign 4, batch 3, Ben 2026-12-21): what comes out on
// which day, when it is usually here, and the sentence at the top. Pure, so it
// is testable without a browser.
import { entryDay, entryHref, entryKey, itemDot, missingToSearch, ymd } from '#lib/discover/index.ts';
import type { CalendarEntry, TitleView } from '#lib/core/types.ts';
import type { BoardCard } from './board.ts';
import { clockWords, roundHalfHour } from './activity.ts';
import type { BookDate, MangaComing } from './media.ts';
import { shelfOf } from './shelves.ts';
import { leftShort } from './tonight.ts';

export type CalView = 'days' | 'month';
export type CalChip = 'all' | 'movies' | 'shows' | 'anime' | 'music' | 'books' | 'manga';

/** When a show's episodes usually arrive after they air. */
export interface Usual {
	title_id: number;
	delay_min: number;
	samples: number;
}

/** One thing on one day; several episodes of a show on a day are one. */
export interface CalItem {
	key: string;
	day: string;
	chip: CalChip;
	name: string;
	poster?: string;
	href: string;
	/** "S4 E2", "In cinemas". */
	what: string;
	/** "Here", "Here around 9 PM", "Not here yet". */
	when: string;
	tone: 'here' | 'coming' | 'soon' | 'late' | 'info';
	/** 0 to 1 while it downloads. */
	progress?: number;
	/** For the order inside a day. */
	at: number;
	/** What Look again searches for. */
	missing: CalendarEntry[];
}

export const readCalView = (v: string | null): CalView => (v === 'month' ? 'month' : 'days');

/** Which tab an entry belongs to. */
export function calChipOf(e: Pick<CalendarEntry, 'kind' | 'title_id'>, titles: Map<number, TitleView>): CalChip {
	if (e.kind === 'album') return 'music';
	if (e.kind === 'episode') {
		const t = titles.get(e.title_id);
		return t && shelfOf(t) === 'anime' ? 'anime' : 'shows';
	}
	return 'movies';
}

const day = (k: string) => new Date(`${k}T12:00:00`);
const daysApart = (a: string, b: string) => Math.round((day(b).getTime() - day(a).getTime()) / 86_400_000);

/** "Today", "Tomorrow", "Friday", "Jan 16": a day in a sentence. */
export function dayName(k: string, now: Date): string {
	const n = daysApart(ymd(now), k);
	if (n === 0) return 'today';
	if (n === 1) return 'tomorrow';
	if (n === -1) return 'yesterday';
	if (n > 1 && n < 7) return day(k).toLocaleDateString('en-US', { weekday: 'long' });
	return day(k).toLocaleDateString('en-US', { month: 'short', day: 'numeric', ...(day(k).getFullYear() !== now.getFullYear() && Math.abs(n) > 180 ? { year: 'numeric' } : {}) });
}

function whatOf(es: CalendarEntry[]): string {
	const e = es[0];
	if (e.kind === 'album') return e.album ?? 'New album';
	if (e.kind === 'cinema') return 'In cinemas';
	if (e.kind === 'physical') return 'Out on disc';
	if (e.kind === 'digital') return 'Out to watch at home';
	const n = es.filter((x) => x.season != null && x.episode != null).sort((a, b) => a.season! - b.season! || a.episode! - b.episode!);
	const code = (x: CalendarEntry) => (x.season === 0 ? `Special ${x.episode}` : `S${x.season} E${x.episode}`);
	if (!n.length) return e.episode_name || 'New episode';
	if (n.length === 1) return code(n[0]);
	const run = n.every((x, i) => !i || (x.season === n[0].season && x.episode === n[i - 1].episode! + 1));
	return run && n[0].season ? `${code(n[0])} to E${n.at(-1)!.episode}` : `${n.length} episodes`;
}

/** When something that is not out yet, or came out a moment ago, is usually here. */
function soonWords(e: CalendarEntry, usual: Usual | undefined, now: Date): string {
	if (e.kind === 'cinema') return e.home_date && e.home_date.slice(0, 10) > ymd(now) ? `At home ${/^\d/.test(e.home_date) ? dayName(e.home_date.slice(0, 10), now) : ''}`.trim() : '';
	if (e.kind === 'physical') return '';
	if (e.kind === 'episode' && usual && usual.samples >= 2) {
		const at = roundHalfHour(new Date(Date.parse(e.date) + usual.delay_min * 60_000));
		const n = daysApart(entryDay(e), ymd(at));
		// The time only means something when the air time itself is known.
		if (n <= 0) return e.timed ? `Here around ${clockWords(at)}` : 'Here that day';
		if (n === 1) return e.timed ? `Here by ${clockWords(at)} the next day` : 'Here the next day';
		return `Usually here ${n} days later`;
	}
	return e.kind === 'episode' && e.timed ? `Out at ${clockWords(new Date(e.date))}` : '';
}

/** What Harbor's downloads say about a title right now. */
export type Coming = Pick<BoardCard, 'progress' | 'eta' | 'paused'>;

/** One card for the entries of one title on one day. */
export function calItem(es: CalendarEntry[], o: { titles: Map<number, TitleView>; usual: Map<number, Usual>; coming: Map<number, Coming>; now: Date }): CalItem {
	const e = es[0];
	const today = ymd(o.now);
	const dots = es.map((x) => itemDot(x, today));
	const here = dots.filter((d) => d === 'have').length;
	const missing = missingToSearch(es, today).filter((x) => x.kind !== 'cinema' && x.kind !== 'physical');
	const base = { key: `${entryDay(e)}-${entryKey(e)}`, day: entryDay(e), chip: calChipOf(e, o.titles), name: e.name, poster: e.poster, href: entryHref(e), what: whatOf(es), at: e.timed ? Date.parse(e.date) : day(entryDay(e)).getTime(), missing };
	if (here === es.length) return { ...base, when: 'Here', tone: 'here', missing: [] };
	if (dots.includes('getting')) {
		const c = o.coming.get(e.title_id);
		return { ...base, when: c?.paused ? 'Paused' : c?.eta ? leftShort(c.eta) : 'On its way', tone: 'coming', progress: c?.progress ?? 0 };
	}
	if (dots.includes('problem')) return { ...base, when: 'Needs a look', tone: 'late' };
	if (missing.length) {
		// Aired today: it is not late until its usual time has passed.
		const u = o.usual.get(e.title_id);
		const due = Date.parse(e.date) + (u && u.samples >= 2 ? u.delay_min : 24 * 60) * 60_000 + 6 * 3_600_000;
		if (due > o.now.getTime()) return { ...base, when: soonWords(e, u, o.now) || 'Looking for it', tone: 'soon' };
		return { ...base, when: here ? `${here} of ${es.length} here` : 'Not here yet', tone: 'late' };
	}
	if (here) return { ...base, when: `${here} of ${es.length} here`, tone: 'soon' };
	const w = soonWords(e, o.usual.get(e.title_id), o.now);
	return { ...base, when: dots.every((d) => d === 'notkept') ? 'Not kept up to date' : w, tone: e.kind === 'cinema' || e.kind === 'physical' || dots.every((d) => d === 'notkept') ? 'info' : 'soon' };
}

/** Every card, by day, in the order of the day. A film's cinema and home dates on one day are one. */
export function calItems(entries: CalendarEntry[], o: Parameters<typeof calItem>[1]): CalItem[] {
	const groups = new Map<string, CalendarEntry[]>();
	for (const e of entries) {
		const k = `${entryDay(e)}|${e.title_id || e.tmdb || e.name}|${e.kind === 'album' ? e.part_id : e.kind === 'episode' ? 'e' : 'm'}`;
		const g = groups.get(k);
		if (g) g.push(e);
		else groups.set(k, [e]);
	}
	return [...groups.values()].map((g) => calItem(g.some((e) => e.kind === 'digital') ? g.filter((e) => e.kind === 'digital') : g, o));
}

/** Books (from Chaptarr, through Glowfin's helper). */
export function bookItems(list: BookDate[]): CalItem[] {
	return list.filter((b) => b.date).map((b, i) => ({ key: `b${i}${b.date}${b.name}`, day: b.date.slice(0, 10), chip: 'books', name: b.name, href: '/books', what: `${b.author}, ${b.format === 'audiobook' ? 'audiobook' : 'ebook'}`, when: b.here ? 'Here' : '', tone: b.here ? 'here' : 'soon', at: day(b.date.slice(0, 10)).getTime(), missing: [] }));
}
/** Manga chapters, from when each followed series usually has a new one. */
export function mangaItems(list: MangaComing[]): CalItem[] {
	return list.map((m) => ({ key: `m${m.title}${m.date}`, day: m.date.slice(0, 10), chip: 'manga', name: m.title, href: `/library/manga/series?title=${encodeURIComponent(m.title)}`, what: `Chapter ${m.chapter}`, when: m.usual ? `Usually ${m.usual}` : 'Expected', tone: 'soon', at: day(m.date.slice(0, 10)).getTime(), missing: [] }));
}

export interface CalDay {
	key: string;
	/** The big line: "Today", "Tomorrow", "Friday". */
	name: string;
	/** The small line: "Monday, December 21". */
	date: string;
	items: CalItem[];
	/** Days with nothing between this one and the next with something. */
	quietUntil?: string;
}

/** The days from a to b (not included) that have something, and today always. */
export function calDays(items: CalItem[], from: string, to: string, now: Date): CalDay[] {
	const m = new Map<string, CalItem[]>();
	const today = ymd(now);
	if (today >= from && today < to) m.set(today, []);
	for (const i of items) if (i.day >= from && i.day < to) m.set(i.day, [...(m.get(i.day) ?? []), i]);
	return [...m.keys()].sort().map((k) => {
		const n = daysApart(today, k);
		const near = Math.abs(n) <= 1;
		const long = day(k).toLocaleDateString('en-US', { weekday: 'long' });
		return {
			key: k,
			name: near ? (n === 0 ? 'Today' : n === 1 ? 'Tomorrow' : 'Yesterday') : long,
			date: day(k).toLocaleDateString('en-US', { ...(near ? { weekday: 'long' } : {}), month: near ? 'short' : 'long', day: 'numeric' }),
			items: m.get(k)!.sort((a, b) => a.at - b.at || a.name.localeCompare(b.name))
		};
	});
}

export interface CalWeek {
	key: string;
	/** "In the next 7 days", "The week after", "January 6 to 12". */
	name: string;
	/** All seven days, the empty ones too. */
	days: (CalDay & { short: string })[];
	/** How many things come out in it. */
	count: number;
}

/** Whole weeks counted from today, not from a Monday: the first column is always today. back = weeks before it. */
export function calWeeks(items: CalItem[], back: number, on: number, now: Date): CalWeek[] {
	const at = (n: number) => new Date(now.getFullYear(), now.getMonth(), now.getDate() + n);
	const month = (d: Date) => d.toLocaleDateString('en-US', { month: 'long', day: 'numeric' });
	return Array.from({ length: back + on }, (_, i) => {
		const w = i - back;
		const have = new Map(calDays(items, ymd(at(w * 7)), ymd(at(w * 7 + 7)), now).map((d) => [d.key, d]));
		const days = Array.from({ length: 7 }, (_, n) => {
			const d = at(w * 7 + n);
			const key = ymd(d);
			const short = key === ymd(now) ? 'Today' : `${d.toLocaleDateString('en-US', { weekday: 'short' })} ${d.getDate()}`;
			return { ...(have.get(key) ?? { key, name: '', date: '', items: [] }), short };
		});
		const [a, b] = [at(w * 7), at(w * 7 + 6)];
		const name = w === 0 ? 'In the next 7 days' : w === 1 ? 'The week after' : w === -1 ? 'The last 7 days' : `${month(a)} to ${a.getMonth() === b.getMonth() ? b.getDate() : month(b)}`;
		return { key: days[0].key, name, days, count: days.reduce((n, d) => n + d.items.length, 0) };
	});
}

/** What came out in the days before today and is still not here. */
export const stillMissing = (items: CalItem[], now: Date): CalItem[] => items.filter((i) => i.tone === 'late' && i.missing.length && i.day < ymd(now)).sort((a, b) => b.at - a.at);

const and = (l: string[]) => (l.length < 2 ? (l[0] ?? '') : `${l.slice(0, -1).join(', ')} and ${l.at(-1)}`);

/** The Calendar's name: what comes out today, or the next thing that does. */
export function calTitle(items: CalItem[], now: Date): string {
	const today = ymd(now);
	const due = items.filter((i) => i.day === today);
	const names = [...new Set(due.map((i) => i.name))];
	if (names.length > 3) return `${names.length} things come out today`;
	if (names.length) return `Today: ${and(names)}`;
	const next = items.filter((i) => i.day > today).sort((a, b) => a.day.localeCompare(b.day) || a.at - b.at)[0];
	if (!next) return 'Nothing new is coming up';
	const w = dayName(next.day, now);
	return `Nothing today, ${next.name} ${w === 'tomorrow' ? w : `on ${w}`}`;
}

/** Under it: how much more comes in the next seven days. */
export function calUnder(items: CalItem[], now: Date): string {
	const today = ymd(now);
	const end = ymd(new Date(now.getFullYear(), now.getMonth(), now.getDate() + 7));
	const n = items.filter((i) => i.day > today && i.day < end).length;
	return n ? `${n} more in the next seven days` : 'Nothing else in the next seven days';
}

/** The whole weeks a month shows, Monday first. */
export function monthGrid(month: Date): Date[] {
	const first = new Date(month.getFullYear(), month.getMonth(), 1);
	const lead = (first.getDay() + 6) % 7;
	const days = new Date(month.getFullYear(), month.getMonth() + 1, 0).getDate();
	return Array.from({ length: Math.ceil((lead + days) / 7) * 7 }, (_, i) => new Date(first.getFullYear(), first.getMonth(), 1 - lead + i));
}
