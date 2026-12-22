// Harbor's music, books, audiobooks and manga extras (redesign 3, the music
// and books pick page; Ben said yes to all 11 on 2026-11-30). The backend is
// app/backend/harbor/media: books, audiobook checks, songs and playlists are
// answered by Glowfin's helper on Tower (Chaptarr, Lidarr and Soulseek do
// the work until the switch-over), the rest by Harbor itself.
import { to } from '#lib/core/paths.ts';

export type BookFormat = { id: string; added: number; size: number; ext?: string; words?: string; seconds?: number; narrator?: string; missing?: number; chapters?: number };
export type BookEntry = {
	id: string;
	name: string;
	author: string;
	series: string;
	seriesIndex: number | null;
	year: number | null;
	ol: string;
	ebook: BookFormat | null;
	audiobook: BookFormat | null;
	added: number;
	/** "missing" when the audiobook has chapters missing. */
	flag: string;
};
export type BookAsk = { id: string; key: string; name: string; author: string; cover: string | null; types: string[]; state: string; words: string };
export type BookShelf = {
	books: BookEntry[];
	asked: BookAsk[];
	counts: { all: number; ebooks: number; audiobooks: number; both: number; asked: number };
	bytes: number;
	chaptarr: boolean;
	scanned: number;
};
export type RunBook = { name: string; index: number | null; id: string | null; ebook: boolean; audiobook: boolean; gap?: boolean };
export type BookPage = BookEntry & {
	desc: string;
	story: string;
	request: { id: string; types: string[]; state: string; words: string; problem?: string } | null;
	series_books: RunBook[];
};
export type BookCopy = {
	guid: string;
	indexerId: number;
	bookId: number;
	name: string;
	size: number;
	site: string;
	seeders: number | null;
	protocol: string;
	ok: boolean;
	why: string[];
	narrator: string;
	hours: number;
};
export type AudioCheck = { id: string; name: string; author: string; what: 'missing' | 'narrator' | 'folder' | 'names'; words: string; fix: 'copy' | 'move' | 'name'; to?: string };
export type AudioFixed = { id: string; name: string; words: string; done: string; at: number; undo: unknown };
export type AudioChecks = { needs: AudioCheck[]; fixed: AudioFixed[]; narrators: string[]; words: string };
export type Song = { id: number; title: string; artist: string; album: string; cover: string; seconds: number; explicit?: boolean; here?: boolean; asked?: string };
export type PlaylistSong = { id: number; title: string; artist: string; album: string; cover: string; seconds: number; here: boolean };
export type PlaylistDraft = { draft: string; name: string; songs: PlaylistSong[]; lost: { artist: string; title: string }[]; here: number };
export type PlaylistRow = { id: string; name: string; words: string; bar: number; done: boolean; songs: number; here: number; missing: number; keep?: boolean };

export type SwitchNight = { day: string; asked: string; found: number; sites: number; failed?: string[]; note?: string };
export type SwitchCard = { kind: string; name: string; by: string; old: boolean; state: 'green' | 'amber' | 'red'; line: string; nights: SwitchNight[] | null; green: number; ready: boolean };
export type SwitchView = { cards: SwitchCard[]; ran?: string; watch_only: boolean; note: string };

export type FollowArtist = { id: number; name: string; following: boolean; albums: number };
export type FollowAuthor = { name: string; books: number; following: boolean };
export type FollowingView = { artists: FollowArtist[]; authors: FollowAuthor[]; manga: string[]; authors_error?: string };
export type NewsItem = { kind: 'album' | 'book' | 'manga'; id?: number; name: string; line: string; here: boolean; can_undo: boolean; at: string; title?: string };

export type DropCard = { kind: 'music' | 'books' | 'manga' | 'video'; name: string; folder: string; waiting: number; sorted: { text: string; at: string }[]; needs: string[]; note?: string; error?: string };

export type MangaGridChapter = { number: number; label: string; source: string; official: boolean; main: boolean; new: boolean; title?: string };
export type MangaGrid = {
	title: string;
	chapters: MangaGridChapter[];
	missing: string[];
	sources: { source: string; chapters: number; main: boolean }[];
	total?: number;
	following: boolean;
	sites: string[];
	checked?: string;
	usual?: string;
	next?: string;
	volumes: number;
};
export type MangaComing = { title: string; chapter: string; date: string; usual: string };
export type BookDate = { date: string; name: string; author: string; format: string; here: boolean };

/** Which chip a book falls under. */
export type BookChip = 'all' | 'ebooks' | 'audiobooks' | 'both' | 'missing' | 'asked';

export function bookMatches(b: BookEntry, chip: BookChip, q: string): boolean {
	if (chip === 'ebooks' && !b.ebook) return false;
	if (chip === 'audiobooks' && !b.audiobook) return false;
	if (chip === 'both' && !(b.ebook && b.audiobook)) return false;
	if (chip === 'missing' && b.flag !== 'missing') return false;
	if (chip === 'asked') return false;
	const s = q.trim().toLowerCase();
	return !s || b.name.toLowerCase().includes(s) || b.author.toLowerCase().includes(s) || b.series.toLowerCase().includes(s);
}

/** The cover of a book on the shelf, through Harbor (the helper makes it). */
export function bookCover(id: string, w = 320): string {
	return to(`/api/v1/harbor/media/cover/${encodeURIComponent(id)}?w=${w}`);
}

/** "2.1 TB", "640 GB", "12 MB". */
export function sizeWords(bytes: number): string {
	if (!bytes || bytes < 0) return '0 MB';
	const gb = bytes / 1024 ** 3;
	if (gb >= 1024) return `${(gb / 1024).toFixed(1)} TB`;
	if (gb >= 1) return `${gb >= 100 ? Math.round(gb) : gb.toFixed(1)} GB`;
	return `${Math.max(1, Math.round(bytes / 1024 ** 2))} MB`;
}

/** "3:45" from seconds. */
export function clock(seconds: number): string {
	const s = Math.max(0, Math.round(seconds || 0));
	return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`;
}

/** Book number in a series: "1", "2.5". */
export function seriesNumber(n: number | null): string {
	return n === null || n === undefined ? '' : String(n);
}

/** The words under a copy: "1.2 GB · AudioBook Bay · 14 sharing". */
export function copyLine(c: BookCopy): string {
	const bits = [sizeWords(c.size)];
	if (c.site) bits.push(c.site);
	if (c.protocol === 'torrent' && c.seeders !== null && c.seeders !== undefined) bits.push(c.seeders === 1 ? '1 sharing' : `${c.seeders} sharing`);
	if (c.hours > 0) bits.push(c.hours === 1 ? '1 day old' : `${c.hours} days old`);
	return bits.join(' · ');
}

/** Ticked songs that are not here yet: the ones "Get" will ask for. */
export function toGet(songs: PlaylistSong[], ticked: Set<number>): number {
	return songs.filter((s) => !s.here && ticked.has(s.id)).length;
}

/** Dots for the last nights of a switch-over card, oldest first, at most 7. */
export function nightDots(nights: SwitchNight[] | null): ('ok' | 'bad')[] {
	return (nights ?? []).slice(-7).map((n) => (n.found > 0 ? 'ok' : 'bad'));
}

/** Manga chapters in rows of the grid: chapters plus the missing ones, in number order. */
export type GridCell = { label: string; kind: 'main' | 'gap' | 'missing'; reading: boolean; number: number; source?: string; isNew?: boolean };
export function gridCells(g: MangaGrid, readingAt: number | null): GridCell[] {
	const cells: GridCell[] = g.chapters.map((c) => ({ label: c.label, kind: c.main ? 'main' : 'gap', reading: readingAt !== null && Math.floor(c.number) === Math.floor(readingAt), number: c.number, source: c.source, isNew: c.new }));
	for (const m of g.missing) cells.push({ label: m, kind: 'missing', reading: false, number: Number(m) });
	return cells.sort((a, b) => a.number - b.number);
}

/** "208 of 211 chapters are here." */
export function gridLine(g: MangaGrid): string {
	const here = g.chapters.length;
	const of = Math.max(g.total ?? 0, here + g.missing.length);
	const main = g.sources.find((s) => s.main)?.source;
	const others = g.sources.filter((s) => !s.main);
	let line = of > here ? `${here.toLocaleString('en-US')} of ${of.toLocaleString('en-US')} chapters are here.` : `${here.toLocaleString('en-US')} ${here === 1 ? 'chapter is' : 'chapters are'} here.`;
	if (main && others.length) {
		const n = others.reduce((a, s) => a + s.chapters, 0);
		line += ` ${n === 1 ? '1 chapter' : `${n} chapters`} missing on ${main} came from ${others.map((s) => s.source).join(' and ')}.`;
	}
	return line;
}

/** Practice score (fixer pick 1): what Harbor would have picked next to what the old apps picked. */
export type PracticeResult = 'same' | 'better' | 'worse' | 'nothing' | 'notthere' | 'waiting' | 'failed';
export type PracticeRow = { key: string; at: string; app: string; kind: string; title: string; episode?: string; old_name: string; old_quality?: string; harbor?: string; result: PracticeResult; why?: string };
export type PracticeScore = { kind: string; same: number; better: number; worse: number; nothing: number; not_there: number; waiting: number; scored: number; state: 'green' | 'amber' | 'red' | 'grey'; line: string; ready: boolean };
export type PracticeView = { scores: Record<string, PracticeScore>; rows: PracticeRow[]; ran?: string; started?: string; note?: string };

export const practiceWords: Record<PracticeResult, string> = {
	same: 'Same',
	better: 'Harbor better',
	worse: 'Harbor worse',
	nothing: 'Harbor found nothing',
	notthere: 'Not in Harbor yet',
	waiting: 'Looking…',
	failed: "Couldn't check"
};

/** Glowfin's connection test (fixer pick 2): every call the helper makes, tried on Harbor. */
export type LinkCheck = { app: string; name: string; ok: boolean; note?: string };
export type LinkTest = { apps: Record<string, { by: string; checks: LinkCheck[]; ok: boolean; note?: string }>; ran?: string };

/** Switch over one app at a time (fixer pick 3). */
export type SwitchCheck = { name: string; ok: boolean; line: string; must: boolean; link?: string };
export type SwitchApp = { app: string; name: string; job: string; state: 'old' | 'moving' | 'harbor' | 'later'; line: string; checks?: SwitchCheck[]; can_move: boolean; can_back: boolean; since?: string };
