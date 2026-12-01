import { describe, expect, it } from 'vitest';
import type { TowerAnswer } from './tower-now.svelte.ts';
import { alertsShown, readTiles, TILE_DEFAULT, tileOf, towerWords, weekRows, doneBy } from './home.ts';

const alerts = [
	{ key: 'power', level: 'red' as const, kind: 'power', title: 'Power cut.', text: '' },
	{ key: 'heat:cpu:amber', level: 'amber' as const, kind: 'heat', title: 'Processor at 81°C.', text: '' }
];

describe('the Tower line', () => {
	it('hides amber alerts for a day, never red ones', () => {
		const now = Date.now();
		const hidden = { power: now + 1000, 'heat:cpu:amber': now + 1000 };
		expect(alertsShown(alerts, hidden, now).map((a) => a.key)).toEqual(['power']);
		expect(alertsShown(alerts, hidden, now + 2000)).toHaveLength(2);
	});
	it('says all fine with how long Tower has been on', () => {
		const now = new Date('2026-11-30T20:00:00Z');
		expect(towerWords([], '2026-11-24T10:00:00Z', now)).toEqual({ tone: 'ok', text: 'All fine · on for 6 days' });
		expect(towerWords(alerts.slice(0, 1), null, now).text).toBe('1 problem');
		expect(towerWords(alerts, null, now).text).toBe('2 things need a look');
	});
});

describe('the tiles', () => {
	const tower: TowerAnswer = { linked: true, up_since: null, alerts: [], quiet: { from: 22, to: 9 }, tiles: { cpu_temp: 91, cpu_busy: 40, arc_temp: 61, arc_jobs: 1, mem_used_gb: 41, mem_all_gb: 64, power: 'battery' } };
	const f = { tower, watching: 3, freeBytes: 8.2e12, speedBps: null, coming: 4, waiting: 0 };
	it('turn amber or red by themselves', () => {
		expect(tileOf('cpu', f)).toMatchObject({ value: '91°C', tone: 'red' });
		expect(tileOf('arc', f)).toMatchObject({ value: '61°C · 1 job', tone: 'ok' });
		expect(tileOf('memory', f).value).toBe('41 of 64 GB');
		expect(tileOf('watching', f).value).toBe('3 people');
		expect(tileOf('space', f).value).toBe('8.2 TB free');
		expect(tileOf('power', f)).toMatchObject({ value: 'On battery', tone: 'red' });
	});
	it('show a dash when Tower has not shared its readings', () => {
		expect(tileOf('cpu', { ...f, tower: null }).value).toBe('–');
	});
	it('keep a saved choice only when it is six known tiles', () => {
		expect(readTiles(['cpu', 'arc', 'memory', 'watching', 'space', 'speed'])).toContain('speed');
		expect(readTiles(['cpu', 'nope'])).toEqual(TILE_DEFAULT);
		expect(readTiles(null)).toEqual(TILE_DEFAULT);
	});
});

describe('This week', () => {
	it('lists the next 7 days, one row per title per day', () => {
		const now = new Date(2026, 10, 30, 20, 0);
		const rows = weekRows([
			{ title_id: 1, name: 'Severance', kind: 'episode', date: new Date(2026, 11, 1, 21).toISOString(), season: 3, episode: 1 },
			{ title_id: 1, name: 'Severance', kind: 'episode', date: new Date(2026, 11, 1, 22).toISOString(), season: 3, episode: 2 },
			{ title_id: 2, name: 'Old', kind: 'episode', date: new Date(2026, 10, 20).toISOString() },
			{ title_id: 3, name: 'Far', kind: 'digital', date: new Date(2026, 11, 20).toISOString() }
		], now);
		expect(rows.map((r) => [r.day, r.name, r.what])).toEqual([['Tue', 'Severance', 'S3 E1']]);
	});
});

describe('Coming in', () => {
	it('says when everything is done', () => {
		const now = new Date(2026, 10, 30, 18, 0);
		expect(doneBy([240, 900], now)).toBe('all done by about 6:15 PM');
		expect(doneBy([], now)).toBe('');
	});
});
