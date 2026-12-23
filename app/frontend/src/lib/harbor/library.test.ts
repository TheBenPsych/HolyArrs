import { describe, expect, it } from 'vitest';
import type { TitleView } from '#lib/core/types.ts';
import { chipCounts, lastLookWords, leavingTitle, readMissingTab, whenWords, coverWords, tideOf, libState, libTitle, hereWords, letterOf, letterStarts, loadView, nextWords, passesChip, readChip, saveView, sortLibrary, spaceByKind, underLine } from './library.ts';

const base = (o: Partial<TitleView>): TitleView => ({ id: 1, kind: 'movie', name: 'X', ids: null, keep_up_to_date: true, why_added: '', release_gate: '', gate_delay_days: 0, stage: 'released', gate_open: true, gate_reason: '', artwork: [], versions: [], slots: [], ...o }) as TitleView;
const show = (o: Record<string, unknown>, t: Partial<TitleView> = {}) => base({ kind: 'show', show: { episodes: 10, not_out_yet: 0, missing: 0, in_library: 10, downloading: 0, status: 'continuing', seasons: [], season_count: 2, ...o } as unknown as TitleView['show'], ...t });
const here = { id: 1, version: '', version_id: 1, state: 'in_library', state_label: '' };

const NOW = Date.parse('2026-12-01T15:00:00');

describe('a cover', () => {
	it('is in full colour when everything is here, and says nothing special', () => {
		expect(tideOf(show({}))).toEqual({ p: null, dim: false, still: true });
		expect(coverWords(show({}), NOW)).toEqual({ text: '2 seasons', tone: '' });
	});
	it('fills with colour as far as a show is here', () => {
		const t = show({ in_library: 8, missing: 2 });
		expect(tideOf(t)).toEqual({ p: 0.8, dim: true, still: true });
		expect(coverWords(t, NOW)).toEqual({ text: '2 missing', tone: 'wait' });
		expect(coverWords(show({ in_library: 9, missing: 1, downloading: 1 }), NOW)).toEqual({ text: '1 coming in', tone: 'coming' });
	});
	it('says when the next episode comes out this week', () => {
		expect(coverWords(show({ next_air_date: '2026-12-03T02:00:00' }), NOW).text).toMatch(/^New episode (tomorrow|Thu)$/);
	});
	it('follows a movie from missing to here', () => {
		const at = (s: object) => base({ year: 2025, slots: [{ ...here, ...s }] as TitleView['slots'] });
		expect(coverWords(at({ state: 'wanted' }), NOW)).toEqual({ text: 'Missing', tone: 'wait' });
		expect(tideOf(at({ state: 'wanted' }))).toMatchObject({ p: null, dim: true });
		const half = at({ state: 'downloading', download: { active: true, progress: 0.48 } });
		expect(coverWords(half, NOW)).toEqual({ text: '48% here', tone: 'coming' });
		expect(tideOf(half)).toEqual({ p: 0.48, dim: true, still: false });
		expect(coverWords(at({}), NOW)).toEqual({ text: '2025', tone: '' });
	});
	it('does not nag about titles nobody follows', () => {
		const t = show({ in_library: 3, missing: 7 }, { keep_up_to_date: false });
		expect(coverWords(t, NOW).tone).toBe('');
		expect(nextWords(t, NOW).text).toBe('Not followed');
	});
});

describe('words', () => {
	it('fills the list columns', () => {
		expect(hereWords(show({ in_library: 23, episodes: 24 }))).toBe('23 of 24');
		expect(underLine(show({}))).toBe('2 seasons');
		expect(nextWords(show({ downloading: 1, in_library: 9 }), NOW)).toEqual({ text: '1 coming in', tone: 'coming' });
		expect(nextWords(show({ status: 'ended' }), NOW)).toEqual({ text: 'All here, ended', tone: '' });
		expect(nextWords(show({}), NOW)).toEqual({ text: 'All here', tone: '' });
	});
	it('names the page by how things are', () => {
		const wanted = base({ slots: [{ ...here, state: 'wanted' }] as TitleView['slots'] });
		const got = base({ slots: [here] as TitleView['slots'] });
		expect(libTitle('movie', 3)).toBe('3 movies');
		expect(libTitle('show', 1)).toBe('1 show');
		expect(libTitle('artist', 0)).toBe('No artists yet');
		expect(libState('movie', [got, got, wanted])).toBe('1 is missing');
		expect(libState('movie', [got, got])).toBe('nothing is missing');
		expect(libState('show', [show({}), show({ in_library: 8, missing: 2 })])).toBe('1 has something missing');
		expect(libState('show', [show({ in_library: 9, downloading: 1 })])).toBe('1 coming in');
	});
});

describe('chips', () => {
	it('counts and filters', () => {
		const ts = [show({}), show({ in_library: 8, missing: 2 }), show({ status: 'ended' }), show({}, { keep_up_to_date: false })];
		const c = chipCounts(ts, 'show', NOW);
		expect(c.all).toBe(4);
		expect(c.missing).toBe(1);
		expect(c.ended).toBe(1);
		expect(c.unfollowed).toBe(1);
		expect(passesChip(ts[1], 'missing', NOW)).toBe(true);
		expect(chipCounts(ts, 'show', NOW, new Set([1])).nosubs).toBe(4);
		expect(c.nosubs).toBe(0);
		expect(readChip('nosubs', 'artist')).toBe('all');
		expect(readChip('ended', 'movie')).toBe('all');
		expect(readChip('ended', 'anime')).toBe('ended');
	});
});

describe('A to Z', () => {
	it('files titles under their letter, leaving The out', () => {
		expect(letterOf('The Bear')).toBe('B');
		expect(letterOf('1917')).toBe('#');
		expect(letterOf('Élite')).toBe('E');
		const sorted = sortLibrary([base({ name: 'Shogun' }), base({ name: 'The Bear' }), base({ name: '1917' }), base({ name: 'Andor' })], 'name');
		expect(sorted.map((t) => t.name)).toEqual(['1917', 'Andor', 'The Bear', 'Shogun']);
		expect([...letterStarts(sorted).entries()]).toEqual([['#', 0], ['A', 1], ['B', 2], ['S', 3]]);
	});
});

describe('space and memory', () => {
	it('adds up space by kind, biggest first', () => {
		const s = spaceByKind([base({ size_bytes: 5 }), show({}, { size_bytes: 9 }), base({ kind: 'artist', size_bytes: 0 })]);
		expect(s).toEqual([{ id: 'show', bytes: 9 }, { id: 'movie', bytes: 5 }]);
	});
	it('remembers pictures or list per page', () => {
		const m = new Map<string, string>();
		const store = { getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => void m.set(k, v) };
		expect(loadView('show', store)).toBe('pictures');
		saveView('show', 'list', store);
		expect(loadView('show', store)).toBe('list');
		expect(loadView('movie', store)).toBe('pictures');
	});
});

describe('Missing page words', () => {
	it('says when it came out', () => {
		expect(whenWords('show', '2026-11-29T20:00:00', NOW)).toBe('Aired Sunday');
		expect(whenWords('show', '2026-11-20T20:00:00', NOW)).toBe('Aired last week');
		expect(whenWords('show', '2026-01-20T20:00:00', NOW)).toBe('Aired January');
		expect(whenWords('show', '2020-05-01', NOW)).toBe('Aired 2020');
		expect(whenWords('movie', '2026-11-30T10:00:00', NOW)).toBe('Out yesterday');
		expect(whenWords('show', '2026-12-09T10:00:00', NOW)).toBe('Comes out Dec 9');
		expect(whenWords('artist', undefined, NOW)).toBe('Album');
	});
	it('says when Angler last looked and why it found nothing', () => {
		expect(lastLookWords({ tab: 'missing', last_look: '2026-12-01T13:00:00' }, NOW)).toBe('Looked 2 hours ago, none found yet');
		expect(lastLookWords({ tab: 'missing', last_look: '2026-11-30T13:00:00', reason: 'Only fakes found.' }, NOW)).toBe('Looked yesterday: only fakes found');
		expect(lastLookWords({ tab: 'better', last_look: '2026-12-01T08:00:00' }, NOW)).toBe('Looked this morning, nothing better yet');
		expect(lastLookWords({ tab: 'missing', next_look: '2026-12-01T21:00:00' }, NOW)).toBe('Next look at 9 PM');
		expect(lastLookWords({ tab: 'waiting' }, NOW)).toBe('Comes in by itself once it is out');
	});
});

describe('readMissingTab', () => {
	it('knows the Specials tab (Ben 2026-12-15) and falls back to Missing', () => {
		expect(readMissingTab('specials')).toBe('specials');
		expect(readMissingTab('nope')).toBe('missing');
	});
});

describe('leaving soon', () => {
	it('says how many go and by when', () => {
		expect(leavingTitle([])).toBe('Nothing is leaving');
		expect(leavingTitle([0])).toBe('1 title leaves today');
		expect(leavingTitle([1, 7, 3])).toBe('3 titles leave within 7 days');
	});
});
