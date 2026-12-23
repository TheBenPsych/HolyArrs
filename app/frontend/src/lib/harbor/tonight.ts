// Home's row of covers (redesign 4, R2, picked by Ben 2026-12-21): what landed
// today, a "now" marker, what is coming and when, then what Harbor is still
// looking for, all in the order it lands. And the one sentence above it. Pure,
// so it is testable without a browser.
import { rowWhat, sameDay, type BoardCard } from './board.ts';
import { finishAt, whenHere } from './finish.ts';
import { clock } from './today.ts';
import { entryDay, ymd } from '#lib/discover/index.ts';
import type { CalendarEntry } from '#lib/core/types.ts';

export interface Stop {
	key: string;
	name: string;
	poster?: string;
	href: string;
	/** "S2 E4", "3 episodes". */
	what: string;
	/** Over the cover: the time it landed or lands, "Looking", "Paused". */
	when: string;
	/** Under the name: who asked, "4 min left", when it looks again. */
	note: string;
	/** 0 to 1 while it downloads. */
	progress?: number;
}

export interface Tonight {
	landed: Stop[];
	coming: Stop[];
	looking: Stop[];
	/** Every title on its way, also the ones the row has no room for. */
	onWay: number;
	/** The ones among them that are really moving, so a paused one does not "land by 9 PM". */
	moving: number;
}

const LANDED_MAX = 6;
const COMING_MAX = 12;
const LOOKING_MAX = 5;

/** "4 min left", "1 h 10 min left", "under a minute left". */
export function leftShort(sec: number): string {
	if (sec < 60) return 'under a minute left';
	const m = Math.round(sec / 60);
	if (m < 60) return `${m} min left`;
	const h = Math.floor(m / 60);
	if (h >= 48) return `${Math.round(h / 24)} days left`;
	return m % 60 ? `${h} h ${m % 60} min left` : `${h} h left`;
}

/** Cards of one title belong together: six episodes of a show are one cover. */
function byTitle(cards: BoardCard[]): BoardCard[][] {
	const groups = new Map<string, BoardCard[]>();
	for (const c of cards) {
		const k = c.titleId ? `t${c.titleId}` : `${c.kind}:${c.name}`;
		const g = groups.get(k);
		if (g) g.push(c);
		else groups.set(k, [c]);
	}
	return [...groups.values()];
}

function whatOf(g: BoardCard[]): string {
	if (g.length === 1) return g[0].what ?? '';
	const word = g[0].kind === 'show' ? 'episodes' : g[0].kind === 'music' ? 'albums' : 'copies';
	return `${g.length} ${word}`;
}

function together(g: BoardCard[]): number {
	const sized = g.filter((c) => c.size);
	if (sized.length === g.length) {
		const all = g.reduce((n, c) => n + c.size!, 0);
		return g.reduce((n, c) => n + c.size! * (c.progress ?? 0), 0) / all;
	}
	return g.reduce((n, c) => n + (c.progress ?? 0), 0) / g.length;
}

const why = (c: BoardCard) => (c.who ? `${c.who.split(/[,;]/)[0].trim()} asked` : c.kind === 'show' ? 'You follow it' : '');

/** tonight sorts the Board's cards into the row. held: downloads are paused, or the download app is not answering. */
export function tonight(cards: BoardCard[], now: Date, held = false): Tonight {
	const fine = cards.filter((c) => !c.trouble);
	const landed = byTitle(fine.filter((c) => c.lane === 'landed' && c.at && sameDay(new Date(c.at), now)))
		.map((g) => ({ g, at: Math.max(...g.map((c) => Date.parse(c.at!))) }))
		.sort((a, b) => a.at - b.at)
		.slice(-LANDED_MAX)
		.map(({ g, at }): Stop => ({ key: g[0].key, name: g[0].name, poster: g[0].poster, href: g[0].titleId ? `/library/${g[0].titleId}` : g[0].href, what: whatOf(g), when: clock(new Date(at)), note: why(g[0]) }));

	const moving = byTitle(fine.filter((c) => c.lane === 'coming' || c.lane === 'inspection')).map((g) => {
		const on = g.filter((c) => c.lane === 'coming');
		const etas = on.map((c) => c.eta ?? 0);
		const eta = on.length && etas.every((e) => e > 0) ? Math.max(...etas) : null;
		return { g, on, eta, paused: held || (on.length > 0 && on.every((c) => c.paused)) };
	});
	// Being filed first (it is here any moment), then by time left, then the ones nobody can tell.
	const place = (m: (typeof moving)[number]) => (!m.on.length ? 0 : m.paused || m.eta == null ? Infinity : m.eta);
	moving.sort((a, b) => place(a) - place(b));
	const coming = moving.slice(0, COMING_MAX).map(({ g, on, eta, paused }): Stop => ({
		key: g[0].key,
		name: g[0].name,
		poster: g[0].poster,
		href: g[0].titleId ? `/library/${g[0].titleId}` : g[0].href,
		what: whatOf(g),
		when: !on.length ? 'Any moment' : paused ? 'Paused' : eta == null ? 'On its way' : whenHere(new Date(now.getTime() + eta * 1000), now),
		note: !on.length ? 'Putting it in its folder' : paused ? 'Waiting to go on' : eta == null ? 'No time known yet' : leftShort(eta),
		progress: on.length ? together(on) : 1
	}));

	const looking = byTitle(fine.filter((c) => c.lane === 'looking' && !c.notOut))
		.slice(0, LOOKING_MAX)
		.map((g): Stop => {
			const next = Date.parse(g[0].nextLook ?? '');
			return { key: g[0].key, name: g[0].name, poster: g[0].poster, href: g[0].href, what: whatOf(g), when: 'Looking', note: next > now.getTime() ? `Tries again at ${whenHere(new Date(next), now)}` : 'Searching the sites now' };
		});
	return { landed, coming, looking, onWay: moving.length, moving: held ? moving.length : moving.filter((m) => !m.paused).length };
}

/** The sentence at the top of Home. needs: null for people who neither approve nor look after the Library. asks: how many of them are requests. */
export function homeTitle(f: { needs: number | null; asks?: number; tower: boolean; cards: BoardCard[]; onWay: number; held: boolean; now: Date }): string {
	const coming = f.cards.filter((c) => !c.trouble && c.lane === 'coming');
	const at = finishAt(coming.filter((c) => !c.paused), f.now);
	const n = f.onWay;
	const way = f.held && n ? 'downloads are paused' : n ? (at ? `${n} landing by ${whenHere(at, f.now)}` : `${n} on the way`) : '';
	if (f.needs === null) return way ? `${way.charAt(0).toUpperCase()}${way.slice(1)}` : 'Nothing is on its way right now';
	if (f.needs && f.needs === f.asks) return `${f.needs} ${f.needs === 1 ? 'needs' : 'need'} your yes, ${way || 'nothing is on its way'}`;
	if (f.needs) return `${f.needs} ${f.needs === 1 ? 'thing needs' : 'things need'} you, ${way || 'nothing is on its way'}`;
	if (f.tower) return `Tower needs a look, ${way || 'nothing is on its way'}`;
	return way ? `Nothing needs you, ${way}` : 'All quiet. Nothing needs you.';
}

// ---------- This week ----------

export interface WeekDay {
	/** "2026-12-21" */
	key: string;
	/** "Mon" */
	label: string;
	date: number;
	items: { key: string; name: string; what: string; poster?: string; href: string }[];
}

/** weekStrip is today and the six days after it, each with what comes out that day (one line per title). */
export function weekStrip(calendar: CalendarEntry[], now: Date): WeekDay[] {
	const days: WeekDay[] = [...Array(7)].map((_, i) => {
		const d = new Date(now.getFullYear(), now.getMonth(), now.getDate() + i);
		return { key: ymd(d), label: d.toLocaleDateString('en-US', { weekday: 'short' }), date: d.getDate(), items: [] };
	});
	const seen = new Map<string, WeekDay['items'][number]>();
	for (const e of [...calendar].sort((a, b) => Date.parse(a.date) - Date.parse(b.date))) {
		const day = days.find((d) => d.key === entryDay(e));
		if (!day) continue;
		const key = `${day.key}-${e.title_id}-${e.name}`;
		const code = e.kind === 'episode' && e.season != null && e.episode != null ? rowWhat({ episodes: [{ slot_id: 0, season: e.season, episode: e.episode, label: '', state: '' }] }) : '';
		const same = seen.get(key);
		if (same) {
			// A second episode the same day joins the first one's line.
			if (e.kind === 'episode') same.what = same.what.replace(/^S\d+ E\d+/, 'More than one episode');
			continue;
		}
		const thing = e.kind === 'episode' ? code || 'New episode' : e.kind === 'album' ? (e.album ?? 'New album') : e.kind === 'cinema' ? 'In cinemas' : 'Out to watch at home';
		const item = {
			key,
			name: e.name,
			what: `${thing}${e.kind === 'episode' && e.timed ? `, ${clock(new Date(e.date))}` : ''}${e.state === 'in_library' ? ', here already' : ''}`,
			poster: e.poster,
			href: `/library/${e.title_id}`
		};
		seen.set(key, item);
		day.items.push(item);
	}
	return days;
}
