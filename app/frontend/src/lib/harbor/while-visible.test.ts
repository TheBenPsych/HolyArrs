import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { everyWhileVisible, untilVisible } from './while-visible.ts';

// A pretend tab that can be hidden and shown.
const tab = Object.assign(new EventTarget(), { visibilityState: 'visible' });
const show = (state: 'visible' | 'hidden') => {
	tab.visibilityState = state;
	tab.dispatchEvent(new Event('visibilitychange'));
};

beforeEach(() => {
	vi.useFakeTimers();
	vi.stubGlobal('document', tab);
	tab.visibilityState = 'visible';
});
afterEach(() => {
	vi.useRealTimers();
	vi.unstubAllGlobals();
});

describe('everyWhileVisible', () => {
	it('asks for nothing in a hidden tab and catches up once when it is back', () => {
		const run = vi.fn();
		const stop = everyWhileVisible(60_000, run);
		vi.advanceTimersByTime(120_000);
		expect(run).toHaveBeenCalledTimes(2);
		show('hidden');
		vi.advanceTimersByTime(600_000);
		expect(run).toHaveBeenCalledTimes(2);
		show('visible');
		expect(run).toHaveBeenCalledTimes(3);
		stop();
		vi.advanceTimersByTime(600_000);
		expect(run).toHaveBeenCalledTimes(3);
	});
});

describe('untilVisible', () => {
	it('goes on at once when shown, and waits while hidden', async () => {
		await untilVisible();
		show('hidden');
		const went = vi.fn();
		const waiting = untilVisible().then(went);
		await Promise.resolve();
		expect(went).not.toHaveBeenCalled();
		show('visible');
		await waiting;
		expect(went).toHaveBeenCalledOnce();
	});
});
