// History's day by day list (redesign 4, batch 3, Ben 2026-12-21). Twelve
// episodes of one show that arrive the same day are one line that opens.
// Pure, so it is testable without a browser.
import { byDayGroups, SHELF_PLACE, sizeShort, type HistoryLine } from './activity.ts';

/** One line of the list: one event, or several of the same kind for the same title on one day. */
export interface PastItem {
	key: string;
	head: string;
	sub: string;
	at: string;
	titleId: number | null;
	tone: HistoryLine['tone'];
	kind: HistoryLine['kind'];
	undo: boolean;
	/** The events behind it, newest first. */
	lines: HistoryLine[];
}

export interface PastDay {
	day: string;
	/** "Today", "Saturday". */
	label: string;
	/** "December 19"; '' for today and yesterday. */
	date: string;
	/** "9 arrived, 41 GB"; '' when nothing arrived. */
	total: string;
	items: PastItem[];
}

const ARRIVED = new Set(['import_done', 'import_partly_done']);

/** The sentence for several events of one kind; null when that kind never folds. */
function foldedHead(l: HistoryLine, n: number, eps: boolean): string | null {
	const of = `${n} ${eps ? 'episodes' : 'files'} of ${l.name}`;
	const copies = `${n} copies of ${l.name}`;
	switch (l.what) {
		case 'import_done':
			return `${of} arrived in ${l.kind ? SHELF_PLACE[l.kind] : 'the Library'}`;
		case 'file_replaced':
			return `${of} got a better copy`;
		case 'release_turned_down':
			return `Skipped ${copies}`;
		case 'download_failed':
		case 'download_vanished':
			return `${n} downloads of ${l.name} failed`;
		case 'import_failed':
		case 'import_rejected':
			return `${copies} were turned away`;
		case 'subtitle_saved':
		case 'subtitle_upgraded':
			return `Found subtitles for ${of}`;
		case 'subtitle_synced':
			return `Fixed the subtitle timing for ${of}`;
		case 'episodes_removed':
		case 'movie_file_removed':
		case 'file_held':
			return `Removed ${of} from the disk`;
		case 'download_removed':
			return `Removed ${n} downloads of ${l.name}`;
	}
	return null;
}

/** "S4 E1 to E12"; "S4 E1, S4 E3 and 5 more"; '' when they have no numbers. */
export function episodeRange(codes: string[]): string {
	const read = [...new Set(codes.filter(Boolean))].map((c) => ({ c, m: /^S(\d+) E(\d+)$/.exec(c) }));
	if (!read.length) return '';
	if (read.every((x) => x.m)) {
		const n = read.map((x) => ({ c: x.c, s: Number(x.m![1]), e: Number(x.m![2]) })).sort((a, b) => a.s - b.s || a.e - b.e);
		if (n.length > 1 && n.every((x, i) => !i || (x.s === n[0].s && x.e === n[i - 1].e + 1))) return `${n[0].c} to E${n.at(-1)!.e}`;
		read.splice(0, read.length, ...n.map((x) => ({ c: x.c, m: null })));
	}
	const some = read.slice(0, 3).map((x) => x.c);
	return read.length > 3 ? `${some.join(', ')} and ${read.length - 3} more` : some.join(', ');
}

/** Folds one day's lines. The order is that of each group's newest event. */
export function foldDay(lines: HistoryLine[]): PastItem[] {
	const groups = new Map<string, HistoryLine[]>();
	for (const l of lines) {
		const k = l.titleId && foldedHead(l, 2, true) ? `${l.what}-${l.titleId}` : l.key;
		const g = groups.get(k);
		if (g) g.push(l);
		else groups.set(k, [l]);
	}
	return [...groups.values()].map((g): PastItem => {
		const one = g[0];
		const base = { key: one.key, at: one.at, titleId: one.titleId, tone: one.tone, kind: one.kind, undo: g.some((l) => l.undo), lines: g };
		if (g.length === 1) return { ...base, head: one.head, sub: one.sub };
		const eps = g.every((l) => l.ep);
		const size = g.reduce((n, l) => n + l.bytes, 0);
		return { ...base, head: foldedHead(one, g.length, eps)!, sub: [episodeRange(g.map((l) => l.ep)), size ? sizeShort(size) : ''].filter(Boolean).join(', ') };
	});
}

/** Every day with its folded lines and what arrived in all. */
export function pastDays(lines: HistoryLine[], now = new Date()): PastDay[] {
	return byDayGroups(lines, now).map((d) => {
		const came = d.items.filter((l) => ARRIVED.has(l.what));
		const size = came.reduce((n, l) => n + l.bytes, 0);
		const [label, ...date] = d.label.split(', ');
		return { day: d.day, label, date: date.join(', '), total: came.length ? [`${came.length} arrived`, size ? sizeShort(size) : ''].filter(Boolean).join(', ') : '', items: foldDay(d.items) };
	});
}

/** History's name: what arrived today, in a sentence. */
export function pastTitle(today: number, yesterday: number): string {
	const files = (n: number) => `${n} new ${n === 1 ? 'file' : 'files'}`;
	if (today) return `${files(today)} today`;
	if (yesterday) return `Nothing new today, ${files(yesterday)} yesterday`;
	return 'Nothing new today or yesterday';
}

/** "Gone for good tomorrow", "Gone for good in 5 days", "Stays until you empty the bin". */
export function goneWords(expires: string | undefined, now = new Date()): string {
	const t = expires ? Date.parse(expires) : NaN;
	if (!Number.isFinite(t)) return 'Stays until you empty the bin';
	const h = (t - now.getTime()) / 3_600_000;
	if (h <= 24) return 'Gone for good within a day';
	return `Gone for good in ${Math.round(h / 24)} days`;
}

export interface BinGroup<T> {
	key: string;
	name: string;
	titleId: number;
	/** The title itself was removed too, so it has no page. */
	titleGone: boolean;
	replaced: boolean;
	size: number;
	/** The first of its files to go. */
	expires?: string;
	files: T[];
}

/** The recycle bin by title, old copies apart from removed files, the ones that go first on top. */
export function binGroups<T extends { title_id: number; title: string; title_deleted: boolean; size: number; expires_at?: string; replaced?: boolean }>(files: T[]): BinGroup<T>[] {
	const m = new Map<string, BinGroup<T>>();
	for (const f of files) {
		const key = `${f.title_id || f.title}-${f.replaced ? 'old' : 'gone'}`;
		const g = m.get(key) ?? { key, name: f.title, titleId: f.title_id, titleGone: f.title_deleted, replaced: !!f.replaced, size: 0, expires: undefined, files: [] };
		g.size += f.size;
		if (f.expires_at && (!g.expires || f.expires_at < g.expires)) g.expires = f.expires_at;
		g.files.push(f);
		m.set(key, g);
	}
	return [...m.values()].sort((a, b) => (a.expires ?? '9').localeCompare(b.expires ?? '9') || b.size - a.size);
}
