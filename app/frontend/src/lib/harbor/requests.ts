// Harbor's Requests: the plain rules behind the page. Each approved request
// is tracked like a parcel with four steps, each waiting one says how big it
// is, how many its person asked for this week and when it is out. Pure, so
// testable without a browser.
import type { Ask } from '#lib/core/types.ts';
import type { BoardCard } from './board.ts';
import { sameDay } from './board.ts';
import { whenHere } from './finish.ts';
import { dayWords } from './finding.ts';
import { ago } from './today.ts';
import { leftShort } from './tonight.ts';

export type ReqTab = 'now' | 'way' | 'arrived' | 'down' | 'people';

/** The tab in the address; the old page's names still work. */
export function parseReqTab(v: string | null): ReqTab {
	if (v === 'way' || v === 'arrived' || v === 'down' || v === 'people') return v;
	return v === 'everyone' ? 'people' : 'now';
}

const s = (n: number) => (n === 1 ? '' : 's');

/** The page's name says how things are. */
export function requestsTitle(waiting: number, approver: boolean): string {
	if (!approver) return waiting ? `${waiting} request${s(waiting)} waiting for a yes` : 'Your requests';
	if (!waiting) return 'Every request has an answer';
	return waiting === 1 ? '1 needs your yes' : `${waiting} need your yes`;
}

export function wayTitle(n: number): string {
	return n ? `${n} on ${n === 1 ? 'its' : 'their'} way` : 'Nothing is on its way';
}

/** The reports page's name. */
export function reportsTitle(open: number, manager: boolean): string {
	if (!open) return manager ? 'No problems reported' : 'Problems you reported';
	return `${open} reported problem${s(open)}`;
}

/** What to say when a search started from a report ends; null when its outcome is not known. */
export function endedWords(name: string, outcome: string | undefined): { text: string; tone: 'ok' | 'info' | 'fail' } | null {
	if (outcome === 'none') return { text: `No better copy of ${name} yet. Angler keeps looking.`, tone: 'info' };
	if (outcome === 'failed') return { text: `The search for ${name} did not work`, tone: 'fail' };
	return outcome ? { text: `Found another copy of ${name}`, tone: 'ok' } : null;
}

export interface Stop4 {
	label: string;
	at: 'done' | 'here' | 'bad' | 'todo';
	/** 0 to 1: how far the line to the next stop is filled. */
	progress?: number;
}

const clock = (iso: string | Date, now: Date) => whenHere(new Date(iso), now);

/** The four stops of an approved request: approved, a copy found, downloaded, on Glowfin. */
export function track(a: Pick<Ask, 'state' | 'step' | 'problem' | 'available_at'>, card: BoardCard | undefined, now: Date): Stop4[] {
	const yes: Stop4 = { label: 'Approved', at: 'done' };
	const last = (label = 'On Glowfin'): Stop4 => ({ label, at: 'todo' });
	if (a.state === 'available' || card?.lane === 'landed') {
		const at = a.available_at ?? card?.at;
		return [yes, { label: 'Copy found', at: 'done' }, { label: 'Downloaded', at: 'done' }, { label: at ? `Here ${sameDay(new Date(at), now) ? 'at ' : 'since '}${sameDay(new Date(at), now) ? clock(at, now) : dayWords(at, now)}` : 'On Glowfin', at: 'done' }];
	}
	const trouble = card?.trouble || (card ? '' : a.problem) || '';
	if (card?.lane === 'coming') {
		if (trouble) return [yes, { label: 'Copy found', at: 'done' }, { label: trouble, at: 'bad' }, last()];
		const label = card.paused ? 'Paused' : card.eta ? leftShort(card.eta) : card.progress ? 'Downloading' : 'Waiting in line';
		const by = !card.paused && card.eta ? new Date(Math.ceil((now.getTime() + card.eta * 1000) / 300_000) * 300_000) : null;
		return [yes, { label: 'Copy found', at: 'done' }, { label, at: 'here', progress: card.progress ?? 0 }, last(by ? `Here by ${whenHere(by, now)}` : undefined)];
	}
	if (card?.lane === 'inspection') {
		if (trouble) return [yes, { label: 'Copy found', at: 'done' }, { label: trouble, at: 'bad' }, last()];
		return [yes, { label: 'Copy found', at: 'done' }, { label: 'Downloaded', at: 'done' }, { label: 'Being put away', at: 'here' }];
	}
	if (trouble) return [yes, { label: trouble, at: 'bad' }, { label: 'Download', at: 'todo' }, last()];
	const out = a.step?.kind === 'not_out' ? (a.step.out_at ? `Out ${dayWords(a.step.out_at, now)}` : 'Not out yet') : '';
	const next = card?.nextLook ?? a.step?.next_search;
	const label = out || (next && new Date(next) > now ? `Tries again ${whenHere(new Date(next), now).replace(/^(\d)/, 'at $1')}` : 'Looking for a copy');
	return [yes, { label, at: 'here' }, { label: 'Download', at: 'todo' }, last()];
}

export interface StoryStop {
	name: string;
	sub: string;
	at: Stop4['at'];
	progress?: number;
}

/** One request told from the start: who asked, who said yes or no, then where it is now. */
export function storyOf(a: Pick<Ask, 'state' | 'step' | 'problem' | 'available_at' | 'asked_by' | 'asked_at' | 'people' | 'decided_by' | 'decided_at' | 'auto_approved' | 'note'>, card: BoardCard | undefined, now: Date): StoryStop[] {
	const before = new Date(now.getFullYear(), now.getMonth(), now.getDate() - 1);
	const when = (iso?: string) => {
		if (!iso) return '';
		const d = new Date(iso);
		if (sameDay(d, now)) return `today at ${clock(iso, now)}`;
		return sameDay(d, before) ? 'yesterday' : d.toLocaleDateString('en-US', { month: 'long', day: 'numeric' });
	};
	const others = [...new Set((a.people ?? []).filter((p) => p.id !== a.asked_by?.id).map((p) => p.name))];
	const also = others.length ? `. ${new Intl.ListFormat('en-US').format(others)} ${others.length === 1 ? 'wants' : 'want'} it too` : '';
	const asked: StoryStop = { name: `${a.asked_by?.name || 'Someone'} asked`, sub: `${when(a.asked_at)}${also}`.replace(/^[ty]/, (c) => c.toUpperCase()), at: 'done' };
	const by = [a.decided_by?.name, when(a.decided_at)].filter(Boolean).join(', ');
	if (a.state === 'asked') return [asked, { name: 'Waiting for a yes', sub: '', at: 'here' }];
	if (a.state === 'turned_down') return [asked, { name: 'Turned down', sub: a.note ? `${by}: ${a.note}` : by, at: 'bad' }];
	const [, ...stops] = track(a, card, now);
	return [asked, { name: 'Approved', sub: a.auto_approved ? 'By itself, no yes needed' : by, at: 'done' }, ...stops.map((x) => ({ name: x.label, sub: '', at: x.at, progress: x.progress }))];
}

/** An approved request as four steps with a line under each: asked, a copy, the download, on Glowfin. */
export function wayOf(a: Parameters<typeof track>[0] & Pick<Ask, 'asked_by' | 'asked_at'>, card: BoardCard | undefined, now: Date): StoryStop[] {
	const [, copy, load, last] = track(a, card, now);
	const p = load.progress;
	const pct = load.at === 'here' && p ? `${Math.round(p * 100)}%` : '';
	const plain = (x: Stop4, own: string) => (x.label === own ? '' : x.label);
	return [
		{ name: 'Asked', sub: `${a.asked_by?.name || 'Someone'}, ${ago(a.asked_at, now)}`, at: 'done' },
		{ name: copy.at === 'done' ? 'Copy found' : 'Finding a copy', sub: copy.label === 'Looking for a copy' ? 'Asking the search sites' : plain(copy, 'Copy found'), at: copy.at },
		{ name: load.at === 'done' ? 'Downloaded' : load.at === 'here' ? 'Downloading' : 'Download', sub: [pct, ['Downloading', 'Downloaded', 'Download'].includes(load.label) ? '' : load.label].filter(Boolean).join(', '), at: load.at, ...(p != null ? { progress: p } : {}) },
		{ name: 'On Glowfin', sub: plain(last, 'On Glowfin'), at: last.at }
	];
}

/** Monday, midnight, on the person's own clock: when the weekly limits start again. */
export function weekStart(now: Date): Date {
	const d = new Date(now.getFullYear(), now.getMonth(), now.getDate());
	d.setDate(d.getDate() - ((d.getDay() + 6) % 7));
	return d;
}

const ORDER = ['', 'first', 'second', 'third', 'fourth', 'fifth', 'sixth', 'seventh', 'eighth', 'ninth', 'tenth'];
const nth = (n: number) => ORDER[n] ?? `number ${n}`;
const MANY: Record<string, string> = { movie: 'movies', show: 'shows', artist: 'artists' };

/**
 * weekNote: "Sam's first request this week", or with a limit "Jake's fourth of
 * 5 movies this week". near: it is the last one or close to it. '' when the
 * request is from an earlier week.
 */
export function weekNote(a: Pick<Ask, 'id' | 'kind' | 'asked_at' | 'asked_by'>, all: Pick<Ask, 'id' | 'kind' | 'asked_at' | 'asked_by'>[], limit: number, now: Date): { text: string; near: boolean } {
	const from = weekStart(now).getTime();
	const t = Date.parse(a.asked_at);
	if (!(t >= from)) return { text: '', near: false };
	const own = all.filter((x) => x.asked_by?.id === a.asked_by?.id && Date.parse(x.asked_at) >= from && (Date.parse(x.asked_at) < t || (Date.parse(x.asked_at) === t && x.id <= a.id)));
	const who = a.asked_by?.name || 'Someone';
	if (limit <= 0) return { text: `${who}'s ${nth(own.length)} request this week`, near: false };
	const n = own.filter((x) => x.kind === a.kind).length;
	return { text: `${who}'s ${nth(n)} of ${limit} ${limit === 1 ? { movie: 'movie', show: 'show', artist: 'artist' }[a.kind] : MANY[a.kind]} this week`, near: n >= limit - 1 && limit > 1 };
}

/** "3 movies, 1 show this week", from the server's own count (movies, shows, music). */
export function usedWords(used: Record<string, number> | undefined): string {
	const say: [string, string, string][] = [['movies', 'movie', 'movies'], ['shows', 'show', 'shows'], ['music', 'artist', 'artists']];
	const bits = say.flatMap(([k, one, many]) => (used?.[k] ? [`${used[k]} ${used[k] === 1 ? one : many}`] : []));
	return bits.length ? `${bits.join(', ')} this week` : 'None this week';
}

/** The most the plus goes to before it means no limit. */
export const LIMIT_TOP = 20;
/** One step on a weekly limit; 0 is no limit, and sits above the top. */
export function stepLimit(n: number, by: 1 | -1): number {
	if (n <= 0) return by < 0 ? 10 : 0;
	if (by > 0) return n >= LIMIT_TOP ? 0 : n + 1;
	return Math.max(1, n - 1);
}
