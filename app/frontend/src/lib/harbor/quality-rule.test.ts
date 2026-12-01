import { describe, expect, it } from 'vitest';
import { allowedBest, fourKOn, setUpgrades, setWant, shownTraits, upgradesOn, wantOf } from './quality-rule.ts';

const body = () => ({
	traits: [
		{ trait: 'hdr', points: 1500 },
		{ trait: 'hardsubs', points: -50 }
	],
	never: ['fake'],
	steps: [
		{ quality: '720p_web', allowed: true },
		{ quality: '1080p_web', allowed: true },
		{ quality: '1080p_bluray', allowed: true },
		{ quality: '2160p_web', allowed: false }
	],
	good_enough_at: '1080p_bluray'
});

describe('Prefer, Fine, Avoid, Never', () => {
	it('reads the points as plain words', () => {
		const b = body();
		expect(wantOf(b, 'hdr')).toBe('prefer');
		expect(wantOf(b, 'hardsubs')).toBe('avoid');
		expect(wantOf(b, 'fake')).toBe('never');
		expect(wantOf(b, 'dv')).toBe('fine');
	});
	it('keeps a TRaSH score that already points the same way', () => {
		const b = body();
		setWant(b, 'hdr', 'prefer');
		expect(b.traits[0].points).toBe(1500);
		setWant(b, 'hardsubs', 'prefer');
		expect(b.traits.find((t) => t.trait === 'hardsubs')?.points).toBe(100);
	});
	it('moves a trait to Never and back', () => {
		const b = body();
		setWant(b, 'hdr', 'never');
		expect(b.never).toContain('hdr');
		expect(b.traits.some((t) => t.trait === 'hdr')).toBe(false);
		setWant(b, 'hdr', 'avoid');
		expect(b.never).not.toContain('hdr');
		expect(wantOf(b, 'hdr')).toBe('avoid');
	});
	it('lists preferred first and never last', () => {
		expect(shownTraits(body())).toEqual(['hdr', 'hardsubs', 'fake']);
	});
});

describe('upgrades', () => {
	it('are on while the stop step is above the lowest one', () => {
		const b = body();
		expect(allowedBest(b)).toEqual(['1080p_bluray', '1080p_web', '720p_web']);
		expect(upgradesOn(b)).toBe(true);
		setUpgrades(b, false);
		expect(b.good_enough_at).toBe('720p_web');
		expect(upgradesOn(b)).toBe(false);
		setUpgrades(b, true);
		expect(b.good_enough_at).toBe('1080p_bluray');
	});
	it('knows 4K is off', () => {
		expect(fourKOn(body())).toBe(false);
	});
});
