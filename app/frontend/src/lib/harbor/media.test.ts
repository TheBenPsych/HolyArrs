import { describe, expect, it } from 'vitest';
import { bookMatches, copyLine, gridCells, sizeWords, switchGroups, switchTitle, toGet, type BookCopy, type BookEntry, type MangaGrid, type SwitchApp } from './media.ts';

const book = (over: Partial<BookEntry> = {}): BookEntry => ({ id: 'b1', name: 'Fourth Wing', author: 'Rebecca Yarros', series: 'The Empyrean', seriesIndex: 1, year: 2023, ol: 'OL1W', ebook: { id: 'b1', added: 1, size: 1 }, audiobook: null, added: 1, flag: '', ...over });

describe('books', () => {
	it('chips pick by format', () => {
		expect(bookMatches(book(), 'ebooks', '')).toBe(true);
		expect(bookMatches(book(), 'audiobooks', '')).toBe(false);
		expect(bookMatches(book({ audiobook: { id: 'a1', added: 1, size: 1 } }), 'both', '')).toBe(true);
		expect(bookMatches(book({ flag: 'missing' }), 'missing', '')).toBe(true);
		expect(bookMatches(book(), 'missing', '')).toBe(false);
		expect(bookMatches(book(), 'all', 'yarros')).toBe(true);
		expect(bookMatches(book(), 'all', 'sanderson')).toBe(false);
	});
	it('sizes read plainly', () => {
		expect(sizeWords(2.1 * 1024 ** 4)).toBe('2.1 TB');
		expect(sizeWords(12 * 1024 ** 2)).toBe('12 MB');
	});
	it('a copy says size, site and sharers', () => {
		const c: BookCopy = { guid: 'g', indexerId: 1, bookId: 2, name: 'x', size: 1024 ** 3, site: 'Bay', seeders: 14, protocol: 'torrent', ok: true, why: [], narrator: '', hours: 0 };
		expect(copyLine(c)).toBe('1.0 GB · Bay · 14 sharing');
	});
});

describe('playlists and switch-over', () => {
	it('counts only ticked songs that are missing', () => {
		const songs = [1, 2, 3].map((id) => ({ id, title: '', artist: '', album: '', cover: '', seconds: 0, here: id === 1 }));
		expect(toGet(songs, new Set([1, 2]))).toBe(1);
	});
});

describe('manga grid', () => {
	const g: MangaGrid = {
		title: 'Chainsaw Man',
		chapters: [
			{ number: 1, label: '1', source: 'MangaDex', official: false, main: true, new: false },
			{ number: 2, label: '2', source: 'Other', official: false, main: false, new: false },
			{ number: 4, label: '4', source: 'MangaDex', official: false, main: true, new: true }
		],
		missing: ['3'],
		sources: [
			{ source: 'MangaDex', chapters: 2, main: true },
			{ source: 'Other', chapters: 1, main: false }
		],
		following: true,
		sites: [],
		volumes: 0
	};
	it('puts missing chapters in order and marks where Ben reads', () => {
		const c = gridCells(g, 2);
		expect(c.map((x) => x.label)).toEqual(['1', '2', '3', '4']);
		expect(c[2].kind).toBe('missing');
		expect(c[1].reading).toBe(true);
	});
});

describe('moving off the old apps', () => {
	const app = (key: string, state: string) => ({ key, name: key, state }) as unknown as SwitchApp;
	it('puts the first app still to move on its own', () => {
		const g = switchGroups([app('Radarr', 'harbor'), app('Sonarr', 'old'), app('Lidarr', 'old')]);
		expect(g.next?.name).toBe('Sonarr');
		expect(g.after.map((a) => a.name)).toEqual(['Lidarr']);
		expect(g.moved.map((a) => a.name)).toEqual(['Radarr']);
	});
	it('an app in the middle of its move comes first', () => {
		expect(switchGroups([app('Sonarr', 'old'), app('Lidarr', 'moving')]).next?.name).toBe('Lidarr');
	});
	it('says how far along it is', () => {
		expect(switchTitle([app('Radarr', 'harbor'), app('Sonarr', 'old')])).toBe('1 of 2 apps moved, Sonarr is next');
		expect(switchTitle([app('Radarr', 'old')])).toBe('No app is moved yet, Radarr is next');
		expect(switchTitle([app('Radarr', 'moving')])).toBe('No app is moved yet, Radarr is moving now');
		expect(switchTitle([app('Radarr', 'harbor')])).toBe('Every app is moved');
	});
});
