import { describe, expect, it } from 'vitest';
import type { TitleView } from '#lib/core/types.ts';
import { chipCounts, lastLookWords, readMissingTab, whenWords, countLine, coverLine, coverTag, hereWords, letterOf, letterStarts, loadView, nextWords, passesChip, readChip, saveView, sortLibrary, spaceByKind, underLine } from './library.ts';

const base = (o: Partial<TitleView>): TitleView => ({ id: 1, kind: 'movie', name: 'X', ids: null, keep_up_to_date: true, why_added: '', release_gate: '', gate_delay_days: 0, stage: 'released', gate_open: true, gate_reason: '', artwork: [], versions: [], slots: [], ...o }) as TitleView;
const show = (o: Record<string, unknown>, t: Partial<TitleView> = {}) => base({ kind: 'show', show: { episodes: 10, not_out_yet: 0, missing: 0, in_library: 10, downloading: 0, status: 'continuing', seasons: [], season_count: 2, ...o } as unknown as TitleView['show'], ...t });
const here = { id: 1, version: '', version_id: 1, state: 'in_library', state_label: '' };

const NOW = Date.parse('2026-12-01T15:00:00');

describe('cover line and label', () => {
	it('is green when everything is here', () => {
		expect(coverLine(show({}))).toEqual({ tone: 'green', pct: 100 });
		expect(coverTag(show({}), NOW)).toBeNull();
	});
	it('is blue while episodes come in', () => {
		const t = show({ in_library: 9, missing: 1, downloading: 1 });
		expect(coverLine(t).tone).toBe('blue');
		expect(coverTag(t, NOW)).toEqual({ text: '1 coming', tone: 'blue' });
	});
	it('is amber when some are missing', () => {
		const t = show({ in_library: 8, missing: 2 });
		expect(coverLine(t)).toEqual({ tone: 'amber', pct: 80 });
		expect(coverTag(t, NOW)).toEqual({ text: '2 missing', tone: 'amber' });
	});
	it('says when the next episode comes out this week', () => {
		const t = show({ next_air_date: '2026-12-03T02:00:00' });
		expect(coverTag(t, NOW)?.text).toMatch(/^New (Wed|Thu)$/);
	});
	it('labels a missing movie and a downloading one', () => {
		expect(coverTag(base({ slots: [{ ...here, state: 'wanted' }] }), NOW)).toEqual({ text: 'Missing', tone: 'amber' });
		expect(coverTag(base({ slots: [{ ...here, state: 'downloading' }] }), NOW)?.text).toBe('Downloading');
		expect(coverTag(base({ slots: [here] }), NOW)).toBeNull();
	});
	it('does not nag about titles nobody follows', () => {
		const t = show({ in_library: 3, missing: 7 }, { keep_up_to_date: false });
		expect(coverLine(t).tone).toBe('grey');
		expect(coverTag(t, NOW)).toBeNull();
		expect(nextWords(t, NOW).text).toBe('Not followed');
	});
});

describe('words', () => {
	it('fills the list columns', () => {
		expect(hereWords(show({ in_library: 23, episodes: 24 }))).toBe('23 of 24');
		expect(underLine(show({}))).toBe('2 seasons');
		expect(underLine(base({ year: 2025 }))).toBe('2025');
		expect(nextWords(show({ downloading: 1, in_library: 9 }), NOW)).toEqual({ text: '1 downloading', tone: 'blue' });
		expect(nextWords(show({ status: 'ended' }), NOW)).toEqual({ text: 'Ended', tone: 'grey' });
		expect(nextWords(show({}), NOW)).toEqual({ text: 'All here', tone: 'green' });
		expect(countLine('show', 412, 18.4e12)).toBe('412 shows · 18.4 TB');
		expect(countLine('movie', 1, 0)).toBe('1 movie');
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
	it('says when Harbor last looked and why it found nothing', () => {
		expect(lastLookWords({ tab: 'missing', last_look: '2026-12-01T13:00:00' }, NOW)).toBe('Looked 2 hours ago, none found yet');
		expect(lastLookWords({ tab: 'missing', last_look: '2026-11-30T13:00:00', reason: 'Only fakes found.' }, NOW)).toBe('Looked yesterday: only fakes found');
		expect(lastLookWords({ tab: 'better', last_look: '2026-12-01T08:00:00' }, NOW)).toBe('Looked this morning, nothing better yet');
		expect(lastLookWords({ tab: 'missing', next_look: '2026-12-01T21:00:00' }, NOW)).toBe('Next look at 9 PM');
		expect(lastLookWords({ tab: 'waiting' }, NOW)).toBe('Harbor grabs it once it is out');
	});
});

describe('readMissingTab', () => {
	it('knows the Specials tab (Ben 2026-12-15) and falls back to Missing', () => {
		expect(readMissingTab('specials')).toBe('specials');
		expect(readMissingTab('nope')).toBe('missing');
	});
});
