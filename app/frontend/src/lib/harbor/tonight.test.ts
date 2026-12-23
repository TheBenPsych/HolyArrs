import { describe, expect, it } from 'vitest';
import type { CalendarEntry } from '#lib/core/types.ts';
import type { BoardCard } from './board.ts';
import { homeTitle, tonight, weekStrip } from './tonight.ts';

const now = new Date(2026, 11, 21, 20, 40);
const at = (h: number, m: number, day = 21) => new Date(2026, 11, day, h, m).toISOString();
const card = (over: Partial<BoardCard>): BoardCard => ({ key: `k${over.titleId ?? 0}-${over.what ?? ''}`, lane: 'coming', name: 'Dune', kind: 'movie', href: '/requests?ask=1', ...over }) as BoardCard;

describe('the row of covers', () => {
	it('puts today first in the order it landed, one cover per title', () => {
		const r = tonight(
			[
				card({ lane: 'landed', titleId: 2, name: 'Frieren', kind: 'show', what: 'S2 E5', at: at(19, 30) }),
				card({ lane: 'landed', titleId: 2, name: 'Frieren', kind: 'show', what: 'S2 E4', at: at(18, 0) }),
				card({ lane: 'landed', titleId: 1, at: at(9, 5), who: 'Sam' }),
				card({ lane: 'landed', titleId: 3, name: 'Yesterday', at: at(22, 0, 20) })
			],
			now
		);
		expect(r.landed.map((s) => [s.name, s.what, s.when, s.note])).toEqual([
			['Dune', '', '9:05 AM', 'Sam asked'],
			['Frieren', '2 episodes', '7:30 PM', 'You follow it']
		]);
		expect(r.landed[1].href).toBe('/library/2');
	});

	it('sorts what is coming by when it is here, then the ones nobody can tell', () => {
		const r = tonight(
			[
				card({ titleId: 1, name: 'No time', progress: 0.1 }),
				card({ titleId: 2, name: 'Late', eta: 7200, progress: 0.2 }),
				card({ titleId: 3, name: 'Soon', eta: 240, progress: 0.9 }),
				card({ titleId: 4, name: 'Filing', lane: 'inspection' }),
				card({ titleId: 5, name: 'Held', eta: 60, paused: true }),
				card({ titleId: 6, name: 'Stuck', trouble: 'Nobody shares it' })
			],
			now
		);
		expect(r.coming.map((s) => [s.name, s.when])).toEqual([
			['Filing', 'Any moment'],
			['Soon', '8:44 PM'],
			['Late', '10:40 PM'],
			['No time', 'On its way'],
			['Held', 'Paused']
		]);
		expect(r.coming[1].note).toBe('4 min left');
		expect([r.onWay, r.moving]).toEqual([5, 4]);
	});

	it('weighs the episodes of one show by their size, and waits for the slowest', () => {
		const [s] = tonight([card({ titleId: 1, kind: 'show', what: 'S1 E1', eta: 60, progress: 1, size: 300 }), card({ titleId: 1, kind: 'show', what: 'S1 E2', eta: 600, progress: 0, size: 100 })], now).coming;
		expect(s.progress).toBe(0.75);
		expect(s.when).toBe('8:50 PM');
	});

	it('leaves out titles that are not out yet, and says when it looks again', () => {
		const r = tonight([card({ lane: 'looking', titleId: 1, notOut: true }), card({ lane: 'looking', titleId: 2, nextLook: at(22, 0) })], now);
		expect(r.looking.map((s) => s.note)).toEqual(['Tries again at 10:00 PM']);
	});

	it('says Paused on every cover while downloads are held', () => {
		expect(tonight([card({ titleId: 1, eta: 60 })], now, true).coming[0].when).toBe('Paused');
	});
});

describe('the sentence on top', () => {
	const base = { needs: 0, tower: false, cards: [] as BoardCard[], onWay: 0, held: false, now };
	it('puts what needs you first, then when the rest lands', () => {
		const cards = [card({ titleId: 1, eta: 3000 }), card({ titleId: 2, eta: 60 })];
		expect(homeTitle({ ...base, needs: 8, cards, onWay: 2 })).toBe('8 things need you, 2 landing by 9:30 PM');
		expect(homeTitle({ ...base, needs: 3, asks: 3, cards, onWay: 2 })).toBe('3 need your yes, 2 landing by 9:30 PM');
		expect(homeTitle({ ...base, needs: 4, asks: 3 })).toBe('4 things need you, nothing is on its way');
		expect(homeTitle({ ...base, needs: 1 })).toBe('1 thing needs you, nothing is on its way');
		expect(homeTitle({ ...base, tower: true, cards, onWay: 2, held: true })).toBe('Tower needs a look, downloads are paused');
	});
	it('is quiet when all is well, and never says "needs you" to people who cannot act', () => {
		expect(homeTitle(base)).toBe('All quiet. Nothing needs you.');
		expect(homeTitle({ ...base, needs: null, cards: [card({})], onWay: 1 })).toBe('1 on the way');
		expect(homeTitle({ ...base, needs: null })).toBe('Nothing is on its way right now');
	});
});

describe('This week', () => {
	const entry = (over: Partial<CalendarEntry>): CalendarEntry => ({ title_id: 1, name: 'One Piece', kind: 'episode', date: at(20, 0), state: 'waiting', season: 22, episode: 5, timed: true, ...over }) as CalendarEntry;
	it('starts today, joins two episodes of a day, and drops what is further away', () => {
		const days = weekStrip([entry({}), entry({ episode: 6 }), entry({ title_id: 2, name: 'Far', date: at(20, 0, 30) })], now);
		expect(days).toHaveLength(7);
		expect(days[0]).toMatchObject({ key: '2026-12-21', label: 'Mon', date: 21 });
		expect(days[0].items).toHaveLength(1);
		expect(days[0].items[0].what).toBe('More than one episode, 8:00 PM');
		expect(days.slice(1).every((d) => !d.items.length)).toBe(true);
	});
});
