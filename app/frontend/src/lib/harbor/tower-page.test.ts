import { describe, expect, it } from 'vitest';
import { appsInOrder, tankNote, towerSay, towerSubtitle, type AppView, type DriveView } from './tower-page.ts';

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
