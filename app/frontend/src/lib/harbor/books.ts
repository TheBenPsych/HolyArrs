// Harbor's Books pages (redesign 4, batch 5): the words on the shelf and on a
// book's own page. A book can be here twice, to read (the ebook) and to listen
// to (the audiobook), so every sentence says which. Pure functions.
import type { BookAsk, BookChip, BookEntry, BookFormat, BookPage, BookShelf, RunBook } from './media.ts';
import { sizeWords } from './media.ts';

export type Format = 'ebook' | 'audiobook';

export const BOOK_CHIPS: { id: BookChip; name: string }[] = [
	{ id: 'all', name: 'All' },
	{ id: 'ebooks', name: 'To read' },
	{ id: 'audiobooks', name: 'To listen to' },
	{ id: 'both', name: 'Both' },
	{ id: 'missing', name: 'Chapters missing' },
	{ id: 'asked', name: 'Asked for' }
];
export const readBookChip = (v: string | null): BookChip => BOOK_CHIPS.find((c) => c.id === v)?.id ?? 'all';

const count = (n: number, one: string) => `${n.toLocaleString('en-US')} ${n === 1 ? one : `${one}s`}`;
/** The helper joins facts with a dot; the pages use commas. */
export const commas = (s: string) => s.replaceAll(' · ', ', ');

/** How many books sit under each tab. */
export function bookCounts(s: BookShelf): Record<BookChip, number> {
	return { ...s.counts, missing: s.books.filter((b) => b.flag === 'missing').length };
}

/** "12 books, 1 with chapters missing". */
export function booksTitle(s: BookShelf): string {
	const n = s.counts.all;
	return n ? count(n, 'book') : 'No books yet';
}

/** The line under it: "21 GB, 27 to listen to, 1 has chapters missing". */
export function booksState(s: BookShelf): string {
	if (!s.counts.all) return 'To read and to listen to';
	const c = bookCounts(s);
	return [sizeWords(s.bytes), c.audiobooks ? `${c.audiobooks.toLocaleString('en-US')} to listen to` : '', c.missing ? `${c.missing.toLocaleString('en-US')} ${c.missing === 1 ? 'has' : 'have'} chapters missing` : ''].filter(Boolean).join(', ');
}

/** The line under a cover: chapters missing first, else who wrote it. */
export const bookWords = (b: BookEntry): { text: string; tone: string } => (b.flag === 'missing' ? { text: 'Chapters missing', tone: 'wait' } : { text: b.author, tone: '' });

const NAME: Record<Format, string> = { ebook: 'ebook', audiobook: 'audiobook' };
const coming = (b: Pick<BookPage, 'request'>, f: Format) => !!b.request && b.request.types.includes(f) && !['done', 'ready', 'no', 'cant'].includes(b.request.state);

/** Where a book stands, in one or two short sentences. */
export function bookSay(b: BookPage): { sentence: string; tone: 'landed' | 'moving' | 'need' | 'quiet' } {
	const gaps = b.audiobook?.missing ? ` ${count(b.audiobook.missing, 'chapter')} of the audiobook ${b.audiobook.missing === 1 ? 'is' : 'are'} missing.` : '';
	if (b.ebook && b.audiobook) return { tone: gaps ? 'need' : 'landed', sentence: `The ebook and the audiobook are on Glowfin.${gaps}` };
	const gone: Format[] = [...(b.ebook ? [] : ['ebook' as const]), ...(b.audiobook ? [] : ['audiobook' as const])];
	const looked = gone.filter((f) => coming(b, f));
	const tail = !looked.length ? ` There is no ${gone.map((f) => NAME[f]).join(' or ')} here yet.` : b.request?.state === 'downloading' ? ` The ${looked.map((f) => NAME[f]).join(' and the ')} is coming in now.` : ` Angler is looking for the ${looked.map((f) => NAME[f]).join(' and the ')}.`;
	if (gone.length === 2) return { tone: looked.length ? 'moving' : 'need', sentence: tail.trim() };
	return { tone: gaps ? 'need' : looked.length ? 'moving' : 'quiet', sentence: `The ${b.ebook ? 'ebook' : 'audiobook'} is on Glowfin.${gaps}${tail}` };
}

/** Which of the two can still be asked for. */
export const toAsk = (b: BookPage): Format[] => (['ebook', 'audiobook'] as const).filter((f) => !b[f] && !coming(b, f));

/** The line next to "Ebook" or "Audiobook" on a book's page. */
export function formatLine(b: BookPage, f: Format): { text: string; tone: '' | 'here' | 'wait' } {
	const have: BookFormat | null = b[f];
	if (have) return { text: commas(have.words || 'On Glowfin'), tone: '' };
	if (b.request?.types.includes(f)) return { text: b.request.problem || b.request.words || 'Asked for', tone: b.request.problem || b.request.state === 'cant' ? 'wait' : 'here' };
	return { text: 'Not here yet', tone: 'wait' };
}

/** "book, 2012, Hierarchy 1". */
export const bookLine = (b: Pick<BookEntry, 'year' | 'series' | 'seriesIndex'>): string => ['book', b.year ? String(b.year) : '', b.series ? `${b.series}${b.seriesIndex != null ? ` ${b.seriesIndex}` : ''}` : ''].filter(Boolean).join(', ');

/** One book of a series, and what is here of it. */
export function runWords(r: RunBook): { text: string; tone: '' | 'wait' } {
	if (r.gap || (!r.ebook && !r.audiobook)) return { text: 'Not here', tone: 'wait' };
	return { text: r.ebook && r.audiobook ? 'To read and to listen to' : r.ebook ? 'To read' : 'To listen to', tone: '' };
}

/** "The Stormlight Archive" with "3 of 4 here" after it. */
export function runLine(rs: RunBook[]): string {
	const here = rs.filter((r) => runWords(r).tone === '').length;
	return here === rs.length ? `all ${rs.length} here` : `${here} of ${rs.length} here`;
}

/** Whether nobody could find an asked-for book. */
export const askTrouble = (a: Pick<BookAsk, 'state'>): boolean => a.state === 'cant' || a.state === 'failed' || a.state === 'problem';
