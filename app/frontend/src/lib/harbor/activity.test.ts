import { describe, expect, it } from 'vitest';
import type { Decision, DownloadRow, EventRecord, TitleView } from '#lib/core/types.ts';
import { clockWords, epShort, episodeWords, flowItems, heldForEvent, historyLine, leftWords, problemItems, problemKeys, rate, startedBy, storyOf, turnedDown, whyWords } from './activity.ts';

const row = (over: Partial<DownloadRow>): DownloadRow =>
	({ id: 1, state: 'downloading', label: '', text: '', progress: 0.5, speed: 1_000_000, active: true, phase: 'downloading', name: 'rel', title: 'Arcane', version: '1080p web', downloader: 'qBit', size: 2e9, updated_at: new Date().toISOString(), can_act: true, ...over }) as DownloadRow;

describe('harbor activity', () => {
	it('words', () => {
		expect(leftWords(240)).toBe('4 min left');
		expect(leftWords(4200)).toBe('1 h 10 min left');
		expect(clockWords(new Date(2026, 0, 1, 21, 0))).toBe('9 PM');
		expect(clockWords(new Date(2026, 0, 1, 9, 30))).toBe('9:30 AM');
		expect(epShort('S04E02')).toBe('S4 E2');
		expect(episodeWords({ episodes: [{ slot_id: 1, season: 2, episode: 7, label: 'S02E07', state: '' }] })).toBe('S2 E7');
		expect(whyWords({ requested_by: 'Sam', kind: 'show' })).toBe('Sam asked');
		expect(whyWords({ kind: 'show', episodes: [{ slot_id: 1, season: 1, episode: 1, label: '', state: '' }] })).toBe('New episode');
	});

	it('puts decisions and stuck downloads in Problems, not healthy ones', () => {
		const d = { slot_id: 9, title_id: 3, title: 'One Piece', version: '', versions: 1, why: 'ran_out', reason: '', has_copy: false, since: '' } as Decision;
		const stuck = row({ id: 2, phase: 'stalled', progress: 0.99, availability: 0.9, protocol: 'torrent' });
		const fine = row({ id: 3 });
		const p = problemItems([stuck, fine], [d], new Map<number, TitleView>());
		expect(p.map((x) => x.key)).toEqual(['d9', 'r2']);
		expect(p[0].fix.label).toBe('Choose a copy');
		expect(p[1].fix.label).toBe('Get another copy');
		expect(p[1].reason).toMatch(/^Stuck at 99%/);
	});

	it('tells the story oldest first and ends with what comes next', () => {
		const ev = (id: number, kind: string, at: string, summary = ''): EventRecord => ({ ID: id, At: at, Kind: kind, Summary: summary, TitleID: 1 });
		const s = storyOf([ev(2, 'release_turned_down', '2026-11-30T18:04:00Z', 'Turned down Copy.1: password-locked file'), ev(1, 'search_done', '2026-11-30T17:58:00Z', 'Looked (4 found, 0 refused)')], { reason: '' }, new Date('2026-11-30T19:00:00Z'));
		expect(s[0].text).toBe('Found 4 copies');
		expect(s[1].text).toContain('Skipped Copy.1: password-locked file');
		expect(s.at(-1)!.tone).toBe('next');
		expect(turnedDown({ Summary: 'Turned down X: bad.', Data: {} })).toEqual({ release: 'X', why: 'bad' });
	});

	it('writes History as plain sentences with Put it back for the recycle bin', () => {
		const titles = new Map<number, TitleView>([[5, { id: 5, name: 'Sinners', kind: 'movie' } as TitleView]]);
		const now = new Date('2026-12-01T12:00:00Z');
		const arrived = historyLine({ ID: 1, At: '2026-12-01T10:00:00Z', Kind: 'import_done', Summary: '', TitleID: 5, title_name: 'Sinners', version: '1080p Blu-ray', asked_names: ['Sam'] }, titles, now);
		expect(arrived.head).toBe('Sinners arrived in Movies');
		expect(arrived.sub).toContain('Sam asked');
		const better = historyLine({ ID: 2, At: '2026-11-30T10:00:00Z', Kind: 'file_replaced', Summary: '', TitleID: 5, Data: { old_quality: '720p', new_quality: '1080p' } }, titles, now);
		expect(better.head).toBe('Sinners got a better copy');
		expect(better.undo).toBe(true);
		const old = historyLine({ ID: 3, At: '2026-11-01T10:00:00Z', Kind: 'file_replaced', Summary: '', TitleID: 5 }, titles, now);
		expect(old.undo).toBe(false);
		expect(heldForEvent([{ id: 1, title_id: 5, deleted_at: '2026-11-30T10:00:30Z' }, { id: 2, title_id: 5, deleted_at: '2026-11-29T10:00:00Z' }], { TitleID: 5, At: '2026-11-30T10:00:00Z' }).map((f) => f.id)).toEqual([1]);
	});

});

describe('downloads another app started', () => {
	const row = (o: Partial<DownloadRow>) => ({ id: -1, name: 'x', title: 'Arcane', phase: 'downloading', state: 'downloading', progress: 0.4, size: 100, speed: 5, version: '', can_act: true, updated_at: '', ...o }) as DownloadRow;
	it('says which app it was', () => {
		expect(startedBy(row({}))).toBe('Angler');
		expect(startedBy(row({ outside: true, category: 'tv-sonarr' }))).toBe('Sonarr');
		expect(startedBy(row({ outside: true, tags: ['radarr'] }))).toBe('Radarr');
		expect(startedBy(row({ outside: true }))).toBe('another app');
	});
	it('lists them while they come in, not once they are done', () => {
		const rows = [
			row({ outside: true, client_item: true, downloader_id: 3, hash: 'aa', category: 'tv-sonarr' }),
			row({ outside: true, client_item: true, downloader_id: 3, hash: 'bb', progress: 1, phase: 'downloading' }),
			row({ id: 5 })
		];
		const { coming } = flowItems(rows, new Set(), new Map());
		expect(coming.map((f) => [f.key, f.by])).toEqual([['c3-aa', 'Sonarr'], ['r5', 'Angler']]);
		expect(coming[0].outside).toEqual({ downloader: 3, hash: 'aa' });
	});
});

describe('issue check 2026-12-23', () => {
	it('shows a download that needs you under Problems only', () => {
		const r = row({ id: 7, phase: 'needs_a_decision', state: 'finished', title: 'Severance', title_id: 3 } as Partial<DownloadRow>);
		const waiting = row({ id: 8, phase: 'waiting', state: 'queued', progress: 0, speed: 0 } as Partial<DownloadRow>);
		const d = { slot_id: 90, title_id: 3, download_id: 7, kind: 'show', title: 'Severance', why: 'conflict', reason: '' } as unknown as Decision;
		const problems = problemItems([r, waiting], [d], new Map());
		expect(problems.map((p) => p.key)).toEqual(['d90']);
		const { coming, next } = flowItems([r, waiting], problemKeys(problems), new Map());
		expect([...coming, ...next].map((x) => x.id)).toEqual([8]);
	});

	it('counts a speed the way the limit does', () => {
		expect(rate(10_000_000)).toBe('10.0 MB/s');
		expect(rate(125_000_000)).toBe('125 MB/s');
		expect(rate(500_000)).toBe('500 KB/s');
	});
});
