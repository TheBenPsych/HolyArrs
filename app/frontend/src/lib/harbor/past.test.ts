import { describe, expect, it } from 'vitest';
import { historyLine } from './activity.ts';
import { binGroups, episodeRange, goneWords, pastDays, pastTitle } from './past.ts';
import type { EventRecord } from '#lib/core/types.ts';

const now = new Date(2026, 11, 21, 20, 0);
const ev = (ID: number, Kind: string, o: Partial<EventRecord> = {}): EventRecord => ({ ID, At: new Date(2026, 11, 21, 18, 0, -ID).toISOString(), Kind, Summary: '', TitleID: 5, title_name: 'The Office', ...o });
const lines = (es: EventRecord[]) => es.map((e) => historyLine(e, new Map(), now));

describe('History', () => {
	it('folds the episodes of one show into one line, and adds up the day', () => {
		const [d] = pastDays(lines([ev(1, 'import_done', { episode: 'S04E03', Data: { size: 2e9 } }), ev(2, 'title_added', { TitleID: 6, title_name: 'Sinners' }), ev(3, 'import_done', { episode: 'S04E02', Data: { size: 2e9 } }), ev(4, 'import_done', { episode: 'S04E01', Data: { size: 2e9 } })]), now);
		expect(d.label).toBe('Today');
		expect(d.total).toBe('3 arrived, 6.0 GB');
		expect(d.items.map((i) => i.head)).toEqual(['3 episodes of The Office arrived in the Library', 'Sinners was added']);
		expect(d.items[0]).toMatchObject({ sub: 'S4 E1 to E3, 6.0 GB', undo: false });
		expect(d.items[0].lines).toHaveLength(3);
	});
	it('keeps one of a kind, and requests, on their own lines', () => {
		const [d] = pastDays(lines([ev(1, 'import_done', { episode: 'S04E03' }), ev(2, 'ask_made'), ev(3, 'ask_made'), ev(4, 'file_replaced', { episode: 'S01E01' })]), now);
		expect(d.items).toHaveLength(4);
		expect(d.items[3].undo).toBe(true);
	});
	it('offers Put it back for as long as Settings keeps files', () => {
		const old = ev(1, 'movie_file_removed', { At: new Date(2026, 11, 1).toISOString() });
		expect(historyLine(old, new Map(), now, 7).undo).toBe(false);
		expect(historyLine(old, new Map(), now, 30)).toMatchObject({ undo: true, sub: 'in the recycle bin for 30 days' });
		expect(historyLine(old, new Map(), now, 0)).toMatchObject({ undo: true, sub: 'in the recycle bin' });
	});
	it('names a run of episodes', () => {
		expect(episodeRange(['S1 E3', 'S1 E2'])).toBe('S1 E2 to E3');
		expect(episodeRange(['S1 E1', 'S1 E3', 'S2 E1', 'S2 E2', 'S2 E9'])).toBe('S1 E1, S1 E3, S2 E1 and 2 more');
		expect(episodeRange(['', ''])).toBe('');
	});
	it('says what arrived', () => {
		expect(pastTitle(1, 4)).toBe('1 new file today');
		expect(pastTitle(0, 4)).toBe('Nothing new today, 4 new files yesterday');
		expect(pastTitle(0, 0)).toBe('Nothing new today or yesterday');
	});
	it('sorts the bin by what goes first', () => {
		const f = (title_id: number, day: number, replaced = false) => ({ title_id, title: `T${title_id}`, title_deleted: false, size: 10, replaced, expires_at: `2026-12-${day}T00:00:00Z` });
		expect(binGroups([f(1, 28), f(2, 24), f(1, 26), f(1, 25, true)]).map((g) => [g.key, g.files.length, g.size])).toEqual([['2-gone', 1, 10], ['1-old', 1, 10], ['1-gone', 2, 20]]);
		expect(goneWords(new Date(2026, 11, 26, 20).toISOString(), now)).toBe('Gone for good in 5 days');
		expect(goneWords(undefined, now)).toBe('Stays until you empty the bin');
	});
});
