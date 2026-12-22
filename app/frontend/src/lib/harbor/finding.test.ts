import { describe, expect, it } from 'vitest';
import { coverOf, coverOfBook, factLine, freeOf, lengthWords, moodOn, notOutLine, rowEnd, seasonsLine, sizeLine, sizeOf, soonWords, standing, tabOfCover, toggleMood, whatOf, type Cover } from './finding.ts';
import type { BoardCard } from './board.ts';

const now = new Date('2026-12-21T18:00:00');
const movie: Cover = { key: 'movie:1', kind: 'movie', name: 'Paddington 2', year: 2017, was: 'new' };
const show: Cover = { key: 'show:2', kind: 'show', name: 'Severance', year: 2022, was: 'new' };
const card = (o: Partial<BoardCard>): BoardCard => ({ key: 'ask-1', lane: 'looking', name: 'x', kind: 'movie', who: '', line: '', byItself: false, href: '', ...o });

describe('what a cover says', () => {
	it('live news wins over what the page read', () => {
		expect(standing({ ...movie, was: 'asked' }, { approver: true, live: card({ lane: 'coming', eta: 1020, progress: 0.4 }) })).toMatchObject({ at: 'coming', words: '17 min left', progress: 0.4 });
		expect(standing(movie, { approver: true, live: card({ lane: 'inspection', trouble: 'no room' }) }).at).toBe('trouble');
	});
	it('says who has to answer', () => {
		expect(standing({ ...movie, was: 'asked' }, { approver: true }).words).toBe('Waiting for your yes');
		expect(standing(movie, { approver: false, mine: 'asked' }).words).toBe('Waiting for a yes');
	});
	it('does not claim a movie is on Glowfin when its file is missing', () => {
		expect(standing({ ...movie, was: 'here' }, { approver: true, whole: false }).words).toBe('Looking for a copy');
		expect(standing({ ...movie, was: 'here' }, { approver: true, whole: true }).words).toBe('On Glowfin');
		expect(standing(movie, { approver: true }).words).toBe('');
	});
	it('a book says who wrote it, and is known by its own key', () => {
		const found = { key: 'ol:OL1W', name: 'Dune', author: 'Frank Herbert', year: 1965 };
		expect(coverOfBook(found)).toMatchObject({ key: 'book:ol:OL1W', kind: 'book', was: 'new', bookKey: 'ol:OL1W' });
		expect(coverOfBook({ ...found, have: 'b7' })).toMatchObject({ was: 'here', bookId: 'b7' });
		expect(coverOfBook({ ...found, asked: 'Looking for a copy' }).was).toBe('approved');
		expect(factLine(coverOfBook(found), null)).toMatch(/^Frank Herbert/);
	});
	it('reads a row item', () => {
		const c = coverOf({ tmdb_id: '9', kind: 'show', name: 'Frieren', genres: ['Animation'], lang: 'ja', in_library: false, ask: { state: 'approved' } });
		expect(c.was).toBe('approved');
		expect(tabOfCover(c)).toBe('anime');
	});
});

describe('mood chips', () => {
	it('put words in the box and take them out', () => {
		const a = toggleMood('', 'scary');
		const b = toggleMood(a, 'from the 90s');
		expect(b).toBe('scary from the 90s');
		expect(moodOn(b, 'scary')).toBe(true);
		expect(toggleMood(b, 'from the 90s')).toBe('scary');
		expect(toggleMood('from the 90s', 'scary')).toBe('scary from the 90s');
		expect(moodOn('spacebar', 'space')).toBe(false);
	});
});

describe('an open title', () => {
	it('has a facts line', () => {
		expect(factLine(movie, { runtime_minutes: 104, genres: ['Family', 'Comedy', 'Adventure'], score: 7.76 })).toBe('2017, 1 h 44 min, Family, Comedy, rated 7.8');
		expect(factLine(show, { seasons: [{ number: 0, episode_count: 3 }, { number: 1, episode_count: 9 }] })).toBe('2022, 1 season');
		expect(lengthWords(120)).toBe('2 h');
	});
	it('says when it is not out', () => {
		expect(notOutLine(movie, { dates: { digital: '2027-01-12' } }, now)).toContain('until Jan 12');
		expect(notOutLine(movie, { dates: { theaters: '2027-01-09' } }, now)).toContain('In cinemas from Jan 9');
		expect(notOutLine(movie, { dates: { theaters: '2027-01-09', digital: '2026-11-01' } }, now)).toBeNull();
		expect(notOutLine({ ...show, out: '2027-01-15' }, null, now)).toContain('Starts Jan 15');
		expect(notOutLine(show, { dates: { first_air: '2022-02-18' } }, now)).toBeNull();
	});
	it('says how big it will be', () => {
		const d = { seasons: [{ number: 1, episode_count: 9 }, { number: 2, episode_count: 10 }] };
		const sizes = { movie: 8e9, show: 1.5e9, anime: 5e8 };
		expect(sizeOf(show, d, 'all', sizes)).toBe(19 * 1.5e9);
		expect(sizeOf(show, d, [2], sizes)).toBe(15e9);
		expect(sizeOf({ ...show, anime: true }, d, [1], sizes)).toBe(4.5e9);
		expect(sizeOf(movie, null, 'all', sizes, 2)).toBe(24e9);
		expect(sizeOf(movie, null, 'all', null)).toBe(0);
		expect(sizeLine(28.5e9, 8.2285e12)?.text).toBe('About 29 GB. Space left after that: 8.2 TB.');
		expect(sizeLine(28.5e9, 20e9)).toEqual({ text: 'About 29 GB. Only 20 GB is left.', tight: true });
		expect(sizeLine(0, 20e9)).toBeNull();
	});
	it('reads the free space of the chosen folder, else the largest', () => {
		const f = [{ id: 1, free_space: 5 }, { id: 2, free_space: 0 }, { id: 3, free_space: 9 }];
		expect(freeOf(f, 1)).toBe(5);
		expect(freeOf(f, 2)).toBe(9);
		expect(freeOf([], 1)).toBeNull();
	});
	it('reads a season pick', () => {
		expect(whatOf([1, 2], [1, 2])).toBe('all');
		expect(whatOf([1, 2], [])).toBe('future');
		expect(seasonsLine([1, 2, 3], [3, 1])).toBe('Only seasons 1 and 3.');
		expect(seasonsLine([1, 2, 3], [2])).toBe('Only season 2.');
		expect(seasonsLine([], [])).toBe('New episodes come in by themselves.');
	});
	it('opens under its own line of covers', () => {
		expect(rowEnd(0, 6, 20)).toBe(6);
		expect(rowEnd(7, 6, 20)).toBe(12);
		expect(rowEnd(19, 6, 20)).toBe(20);
	});
	it('says the day of Out soon', () => {
		expect(soonWords('2026-12-22', now)).toBe('Tomorrow');
		expect(soonWords('2027-01-09', now)).toBe('Sat, Jan 9');
	});
});
