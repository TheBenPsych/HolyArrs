import { describe, expect, it } from 'vitest';
import type { Ask, DownloadRow } from '#lib/core/types.ts';
import type { TitleLive } from '#lib/requests/index.ts';
import { askLane, boardCards, etaWords } from './board.ts';
import { tonight } from './tonight.ts';

const now = new Date('2026-11-20T16:10:00');
const ask = (o: Partial<Ask>): Ask =>
	({ id: 1, kind: 'movie', tmdb_id: '1', name: 'Dune: Part Three', state: 'asked', state_label: '', asked_by: { id: 2, name: 'Mom' }, asked_at: '2026-11-20T15:58:00', people: [], auto_approved: false, mine: false, ...o }) as Ask;
const dl = (o: Partial<DownloadRow>): DownloadRow =>
	({ id: 9, state: '', label: '', text: '', progress: 0.5, speed: 0, active: true, phase: 'downloading', name: 'x', title: 'The Last of Us', version: '', downloader: 'qb', size: 1, updated_at: '', can_act: true, kind: 'show', ...o }) as DownloadRow;

describe('askLane', () => {
	it('follows a request from asked to landed', () => {
		expect(askLane(ask({}), undefined)?.lane).toBe('asked');
		expect(askLane(ask({ state: 'approved', title_id: 5 }), undefined)?.lane).toBe('looking');
		const down: TitleLive = { download: { phase: 'downloading', progress: 0.63 } };
		expect(askLane(ask({ state: 'approved', title_id: 5 }), down)).toMatchObject({ lane: 'coming', line: '63%', progress: 0.63 });
		expect(askLane(ask({ state: 'approved', title_id: 5 }), { download: { phase: 'importing', progress: 1 } })?.lane).toBe('inspection');
		expect(askLane(ask({ state: 'available', title_id: 5 }), undefined)?.lane).toBe('landed');
		expect(askLane(ask({ state: 'turned_down' }), undefined)).toBeNull();
	});
	it('marks trouble with a reason', () => {
		const failed = askLane(ask({ state: 'approved', title_id: 5 }), { download: { phase: 'failed', progress: 0, reason: 'no progress for 6 hours.' } });
		expect(failed).toMatchObject({ lane: 'looking', trouble: 'no progress for 6 hours.' });
		expect(askLane(ask({ state: 'approved' }), undefined)?.trouble).toBeTruthy();
	});
});

describe('boardCards', () => {
	it('adds downloads nobody asked for as "By itself" and skips ones that belong to a request', () => {
		const cards = boardCards({
			asks: [ask({ id: 1, state: 'approved', title_id: 5 })],
			live: new Map([[5, { download: { phase: 'downloading', progress: 0.2 } }]]),
			downloads: [dl({ id: 1, title_id: 5 }), dl({ id: 2, title_id: 7, eta: 240, progress: 0.63 })],
			now
		});
		expect(cards.map((c) => [c.key, c.lane, c.byItself])).toEqual([
			['dl-2', 'coming', true],
			['ask-1', 'coming', false]
		]);
		expect(cards[0].eta).toBe(240);
	});
	it('tells torrents apart that only the download app knows (Home went blank on two of them)', () => {
		const own = { id: 0, client_item: true, outside: true, linked: true, downloader_id: 1, phase: 'done', progress: 1, finished_at: '2026-11-20T15:00:00' };
		const cards = boardCards({ asks: [], live: new Map(), downloads: [dl({ ...own, title_id: 5, hash: 'aa' }), dl({ ...own, title_id: 6, hash: 'bb' })], now });
		expect(cards.map((c) => c.key)).toEqual(['dl-1-aa', 'dl-1-bb']);
		expect(new Set(tonight(cards, now).landed.map((s) => s.key)).size).toBe(2);
	});
	it('keeps landed cards for three days only', () => {
		const cards = boardCards({
			asks: [ask({ id: 1, state: 'available', available_at: '2026-11-20T15:00:00' }), ask({ id: 2, state: 'available', available_at: '2026-11-10T15:00:00' })],
			live: new Map(),
			downloads: [],
			now
		});
		expect(cards.map((c) => c.key)).toEqual(['ask-1']);
	});
	it('shows a new episode of a show whose request already landed, and its landing once', () => {
		const asks = [ask({ id: 1, kind: 'show', state: 'available', title_id: 5, available_at: '2026-11-20T15:00:00' })];
		const lanes = (d: DownloadRow) => boardCards({ asks, live: new Map(), downloads: [d], now }).map((c) => c.key);
		expect(lanes(dl({ id: 2, title_id: 5 }))).toEqual(['dl-2', 'ask-1']);
		expect(lanes(dl({ id: 2, title_id: 5, phase: 'done', finished_at: '2026-11-20T15:00:00' }))).toEqual(['ask-1']);
	});
	it('puts trouble first in its lane', () => {
		const cards = boardCards({
			asks: [ask({ id: 1, state: 'approved', title_id: 5 }), ask({ id: 2, state: 'approved', title_id: 6, problem: 'Only fakes so far' })],
			live: new Map(),
			downloads: [],
			now
		});
		expect(cards[0].key).toBe('ask-2');
	});
});

describe('filters and lanes', () => {
	it('says time left plainly', () => {
		expect(etaWords(30)).toBe('under a minute');
		expect(etaWords(240)).toBe('4 min');
		expect(etaWords(7200)).toBe('2 hr');
		expect(etaWords(86400)).toBe('1 day');
	});
});

describe('Do this first', () => {
	it('gives a request card its download speed and place in line', () => {
		const cards = boardCards({
			asks: [ask({ id: 1, state: 'approved', title_id: 5 })],
			live: new Map([[5, { download: { phase: 'downloading', progress: 0.2, id: 3 } }]]),
			downloads: [],
			rows: [dl({ id: 3, title_id: 5, speed: 2048, size: 4096, eta: 90, queue_pos: 1 })],
			now
		});
		expect(cards[0]).toMatchObject({ lane: 'coming', downloadId: 3, speed: 2048, size: 4096, eta: 90, first: true, canAct: true });
	});
});
