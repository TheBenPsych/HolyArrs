import { describe, expect, it } from 'vitest';
import { bookCounts, bookLine, booksState, booksTitle, bookSay, bookWords, formatLine, readBookChip, runLine, runWords, toAsk } from './books.ts';
import type { BookEntry, BookPage, BookShelf } from './media.ts';

const entry = (o: Partial<BookEntry> = {}): BookEntry => ({ id: 'b1', name: 'Dune', author: 'Frank Herbert', series: '', seriesIndex: null, year: 1965, ol: 'OL1W', ebook: { id: 'b1', added: 1, size: 1 }, audiobook: null, added: 1, flag: '', ...o }) as BookEntry;
const page = (o: Record<string, unknown> = {}) => ({ ...entry(), request: null, series_books: [], ...o }) as unknown as BookPage;
const shelf = (books: BookEntry[]) => ({ books, asked: [], counts: { all: books.length, ebooks: 0, audiobooks: 0, both: 0, asked: 0 } }) as unknown as BookShelf;

describe('the shelf', () => {
	it('says how many, and what is wrong', () => {
		expect(booksTitle(shelf([]))).toBe('No books yet');
		expect(booksTitle(shelf([entry()]))).toBe('1 book');
		expect(booksTitle(shelf([entry(), entry({ flag: 'missing' })]))).toBe('2 books');
		expect(booksState(shelf([entry(), entry({ flag: 'missing' })]))).toContain('1 has chapters missing');
		expect(bookCounts(shelf([entry(), entry({ flag: 'missing' })])).missing).toBe(1);
	});
	it('chapters missing speaks before the author', () => {
		expect(bookWords(entry()).text).toBe('Frank Herbert');
		expect(bookWords(entry({ flag: 'missing' }))).toEqual({ text: 'Chapters missing', tone: 'wait' });
	});
	it('an unknown tab opens all books', () => {
		expect(readBookChip('nonsense')).toBe('all');
		expect(readBookChip('missing')).toBe('missing');
	});
});

describe('one book', () => {
	const audio = { id: 'a1', added: 1, size: 1, words: 'M4B · 18 hours' };
	it('says which of the two is here', () => {
		expect(bookSay(page({ audiobook: audio }))).toEqual({ tone: 'landed', sentence: 'The ebook and the audiobook are on Glowfin.' });
		expect(bookSay(page()).sentence).toBe('The ebook is on Glowfin. There is no audiobook here yet.');
		expect(bookSay(page({ ebook: null })).sentence).toBe('There is no ebook or audiobook here yet.');
		expect(bookSay(page({ audiobook: { ...audio, missing: 3 } }))).toEqual({ tone: 'need', sentence: 'The ebook and the audiobook are on Glowfin. 3 chapters of the audiobook are missing.' });
	});
	it('knows when the other one is on its way', () => {
		const asked = page({ request: { types: ['audiobook'], state: 'searching', words: 'Looking for a copy' } });
		expect(bookSay(asked)).toEqual({ tone: 'moving', sentence: 'The ebook is on Glowfin. Angler is looking for the audiobook.' });
		expect(toAsk(asked)).toEqual([]);
		expect(toAsk(page())).toEqual(['audiobook']);
		expect(formatLine(asked, 'audiobook')).toEqual({ text: 'Looking for a copy', tone: 'here' });
		expect(formatLine(page({ audiobook: audio }), 'audiobook').text).toBe('M4B, 18 hours');
	});
	it('reads its series', () => {
		expect(bookLine({ year: 2010, series: 'Hierarchy', seriesIndex: 1 })).toBe('book, 2010, Hierarchy 1');
		const run = [{ name: 'a', index: 1, id: 'x', ebook: true, audiobook: true }, { name: 'b', index: 2, id: null, ebook: false, audiobook: false, gap: true }] as Parameters<typeof runLine>[0];
		expect(runLine(run)).toBe('1 of 2 here');
		expect(runWords(run[1])).toEqual({ text: 'Not here', tone: 'wait' });
	});
});
