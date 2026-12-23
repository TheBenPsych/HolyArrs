import { describe, expect, it } from 'vitest';
import type { CalendarEntry, TitleView } from '#lib/core/types.ts';
import { calDays, calItems, calTitle, calUnder, calWeeks, monthGrid, stillMissing, type Coming, type Usual } from './when.ts';

const now = new Date(2026, 11, 21, 18, 0); // a Monday
const at = (d: number, h = 20) => new Date(2026, 11, d, h).toISOString();
const ep = (title_id: number, d: number, o: Partial<CalendarEntry> = {}): CalendarEntry => ({ title_id, name: `Show ${title_id}`, kind: 'episode', date: at(d), timed: true, season: 2, episode: 4, item_id: title_id * 100 + d, state: 'not_out_yet', ...o });
const with_ = (usual: Usual[] = [], coming: [number, Coming][] = []) => ({ titles: new Map<number, TitleView>(), usual: new Map(usual.map((u) => [u.title_id, u])), coming: new Map(coming), now });

describe('Calendar', () => {
	it('says when an episode is usually here', () => {
		const u = [{ title_id: 1, delay_min: 62, samples: 4 }, { title_id: 2, delay_min: 600, samples: 4 }, { title_id: 3, delay_min: 5000, samples: 4 }];
		const [a, b, c, d] = calItems([ep(1, 21), ep(2, 22), ep(3, 22), ep(4, 22)], with_(u));
		expect([a.when, b.when, c.when, d.when]).toEqual(['Here around 9 PM', 'Here by 6 AM the next day', 'Usually here 4 days later', 'Out at 8 PM']);
	});
	it('puts the episodes of one show on one day together', () => {
		const run = calItems([1, 2, 3].map((n) => ep(1, 22, { episode: n, item_id: n })), with_());
		expect(run).toHaveLength(1);
		expect(run[0].what).toBe('S2 E1 to E3');
		expect(calItems([ep(1, 22, { episode: 1, item_id: 1 }), ep(1, 22, { episode: 5, item_id: 5 })], with_())[0].what).toBe('2 episodes');
		const some = calItems([ep(1, 14, { episode: 1, item_id: 1, state: 'in_library' }), ep(1, 14, { episode: 2, item_id: 2, state: 'wanted' })], with_())[0];
		expect(some).toMatchObject({ when: '1 of 2 here', tone: 'late' });
		expect(some.missing).toHaveLength(1);
	});
	it('fills the cover while it downloads', () => {
		const [i] = calItems([ep(1, 21, { state: 'downloading' })], with_([], [[1, { progress: 0.4, eta: 240, paused: false }]]));
		expect(i).toMatchObject({ tone: 'coming', progress: 0.4, when: '4 min left' });
	});
	it('is only late once its usual time has passed', () => {
		const list = calItems([ep(1, 21, { date: at(21, 9), state: 'wanted' }), ep(2, 18, { state: 'wanted' }), ep(3, 18, { state: 'in_library' }), { title_id: 9, name: 'Film', kind: 'cinema', date: '2026-12-18', state: 'wanted', home_date: '2027-01-16' } as CalendarEntry], with_());
		expect(list.map((i) => i.tone)).toEqual(['soon', 'late', 'here', 'info']);
		expect(list[3].when).toBe('At home Jan 16');
		expect(stillMissing(list, now).map((i) => i.name)).toEqual(['Show 2']);
	});
	it('names the day in a sentence', () => {
		const one = (es: CalendarEntry[]) => calTitle(calItems(es, with_()), now);
		expect(one([ep(1, 21), ep(2, 21)])).toBe('Today: Show 1 and Show 2');
		expect(one([1, 2, 3, 4].map((n) => ep(n, 21)))).toBe('4 things come out today');
		expect(one([ep(1, 25), ep(2, 22)])).toBe('Nothing today, Show 2 tomorrow');
		expect(one([ep(1, 25)])).toBe('Nothing today, Show 1 on Friday');
		expect(one([])).toBe('Nothing new is coming up');
		expect(calUnder(calItems([ep(1, 21), ep(2, 23), ep(3, 29)], with_()), now)).toBe('1 more in the next seven days');
	});
	it('lists today even when it is empty, and skips other empty days', () => {
		const d = calDays(calItems([ep(1, 24), ep(2, 22)], with_()), '2026-12-21', '2027-01-04', now);
		expect(d.map((x) => [x.name, x.date, x.items.length])).toEqual([['Today', 'Monday, Dec 21', 0], ['Tomorrow', 'Tuesday, Dec 22', 1], ['Thursday', 'December 24', 1]]);
	});
	it('counts weeks from today, with every day in them', () => {
		const w = calWeeks(calItems([ep(1, 21), ep(2, 22), ep(3, 29)], with_()), 1, 3, now);
		expect(w.map((x) => [x.name, x.count])).toEqual([['The last 7 days', 0], ['In the next 7 days', 2], ['The week after', 1], ['January 4 to 10', 0]]);
		expect(w[1].days.map((d) => `${d.short}:${d.items.length}`)).toEqual(['Today:1', 'Tue 22:1', 'Wed 23:0', 'Thu 24:0', 'Fri 25:0', 'Sat 26:0', 'Sun 27:0']);
	});
	it('shows whole weeks of a month', () => {
		expect(monthGrid(new Date(2026, 11, 1))).toHaveLength(35);
		expect(monthGrid(new Date(2027, 1, 1))).toHaveLength(28);
	});
});
