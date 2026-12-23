import { describe, expect, it } from 'vitest';
import { mostWatched, watchLine, watchTitle, appsInOrder, tankNote, towerSay, towerSubtitle, type AppView, type DriveView } from './tower-page.ts';

describe('the Tower page', () => {
	it('names itself after how Tower is, the worst first', () => {
		expect(towerSay([], true)).toBe('Tower is fine');
		expect(towerSay([], false)).toBe('Tower');
		expect(towerSay([{ level: 'amber' }], true)).toBe('One thing on Tower needs you');
		expect(towerSay([{ level: 'amber' }, { level: 'red' }], true)).toBe('Something on Tower is wrong');
	});
	it('says under a tank only what its water level does not', () => {
		const d = (x: Partial<DriveView>) => ({ kind: 'data', tone: 'ok', used_pct: 50, words: '50% full', ...x }) as DriveView;
		expect(tankNote(d({}))).toBe('');
		expect(tankNote(d({ kind: 'parity' }))).toBe('Guards the others');
		expect(tankNote(d({ tone: 'amber', used_pct: 93, words: '93% full' }))).toBe('Almost full');
		expect(tankNote(d({ tone: 'red', words: '12 read errors' }))).toBe('12 read errors');
	});
	it('puts apps in trouble first and leaves the list it was given alone', () => {
		const a = (name: string, tone: string, running: boolean) => ({ name, tone, running }) as AppView;
		const apps = [a('off', 'idle', false), a('on', 'ok', true), a('broken', 'red', false)];
		expect(appsInOrder(apps).map((x) => x.name)).toEqual(['broken', 'on', 'off']);
		expect(apps[0].name).toBe('off');
	});
	it('writes the line under the name', () => {
		const now = Date.parse('2026-12-21T12:00:00Z');
		expect(towerSubtitle('7.2', '2026-12-12T11:00:00Z', 'tower.local', now)).toBe('Unraid 7.2, on for 9 days');
	});
});

describe('who is watching', () => {
	it('says how many, and what each one plays', () => {
		expect([0, 1, 2].map(watchTitle)).toEqual(['Nobody is watching right now', 'One person is watching', '2 people are watching']);
		expect(watchLine({ who: 'Sam', device: 'Living room TV', name: 'Arcane', episode: 'S1 E7 · The Boy Savior', kind: 'show', percent: 40, paused: true })).toBe('S1 E7, The Boy Savior, Living room TV, paused');
	});
	it('puts the one who watched the most first, and leaves out who watched nothing', () => {
		const p = (key: string, plays: number) => ({ key, name: key, linked: false, movies: 1, episodes: plays, plays });
		expect(mostWatched([p('a', 2), p('b', 9), p('c', 0)]).map((x) => [x.name, x.line])).toEqual([['b', '1 movie, 9 episodes'], ['a', '1 movie, 2 episodes']]);
	});
});
