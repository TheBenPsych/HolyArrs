import { describe, expect, it } from 'vitest';
import { blocks, fillLine, firstBlock, mangaSay, mangaTide, nextLine } from './manga-page.ts';
import type { GridCell, MangaGrid } from './media.ts';

const nums = (n: number) => Array.from({ length: n }, (_, i) => ({ number: i + 1 }));
const grid = (o: Record<string, unknown> = {}) => ({ chapters: nums(380), missing: [], volumes: 0, total: 380, sources: [], usual: '', next: '', ...o }) as unknown as MangaGrid;
const cells = (n: number, o: Partial<GridCell> & { at?: number } = {}) => nums(n).map((c) => ({ ...c, label: String(c.number), kind: 'here', isNew: false, reading: c.number === o.at })) as unknown as GridCell[];

describe('one manga', () => {
	it('says where it stands', () => {
		expect(mangaSay(grid()).sentence).toBe('All 380 chapters are on Glowfin.');
		expect(mangaSay(grid({ chapters: nums(376), missing: [1, 2, 3, 4] }))).toEqual({ tone: 'need', sentence: '376 of 380 chapters are on Glowfin, 4 missing.' });
		expect(mangaSay(grid({ chapters: [], volumes: 2, total: 0 })).sentence).toBe('2 volumes are on Glowfin.');
		expect(mangaTide(grid()).p).toBeNull();
		expect(mangaTide(grid({ chapters: nums(190), total: 380 })).p).toBeCloseTo(0.5);
	});
	it('says who filled the gaps', () => {
		expect(fillLine(grid({ sources: [{ source: 'MangaDex', chapters: 338, main: true }, { source: 'MANGA Plus', chapters: 42 }] }))).toBe('42 chapters came from MANGA Plus, because MangaDex did not have them.');
		expect(fillLine(grid({ sources: [{ source: 'MangaDex', chapters: 380, main: true }] }))).toBe('');
	});
	it('says when the next one comes', () => {
		expect(nextLine(grid({ usual: 'Fridays', next: '2026-12-25' }))).toBe('New chapters come out on Fridays, the next about December 25.');
		expect(nextLine(grid())).toBe('');
	});
	it('cuts a long series in hundreds and opens where you are', () => {
		expect(blocks(cells(120)).map((b) => b.label)).toEqual(['All']);
		const long = blocks(cells(380, { at: 123 }));
		expect(long.map((b) => b.label)).toEqual(['1 to 100', '101 to 200', '201 to 300', '301 to 380']);
		expect(long.every((b) => b.cells.length <= 100)).toBe(true);
		expect(firstBlock(long)).toBe(long[1].id);
		expect(firstBlock(blocks(cells(380)))).toBe(long[3].id);
	});
});
