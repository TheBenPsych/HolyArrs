import { describe, expect, it } from 'vitest';
import { finishAt, finishSeconds, whenHere } from './finish.ts';

const MB = 1024 ** 2;
const now = new Date(2026, 11, 21, 20, 41);

describe('finish', () => {
	it('shares the line: all the bytes left over all the speed', () => {
		expect(finishSeconds([{ size: 1000 * MB, progress: 0.5, speed: 2 * MB }, { size: 1000 * MB, progress: 0.9, speed: 1 * MB }])).toBeCloseTo(200);
	});
	it('is never sooner than the slowest one says', () => {
		expect(finishSeconds([{ size: 10, progress: 0.5, speed: 1000, eta: 3600 }])).toBe(3600);
	});
	it('does not guess when nothing moves', () => {
		expect(finishAt([{ progress: 0.2 }], now)).toBeNull();
		expect(finishAt([], now)).toBeNull();
	});
	it('says the time like a person, rounded up to five minutes', () => {
		expect(whenHere(finishAt([{ eta: 600 }], now)!, now)).toBe('8:55 PM');
		expect(whenHere(finishAt([{ eta: 10 * 3600 }], now)!, now)).toBe('tomorrow 6:45 AM');
		expect(whenHere(finishAt([{ eta: 3 * 86_400 }], now)!, now)).toBe('Thursday 8:45 PM');
	});
});
