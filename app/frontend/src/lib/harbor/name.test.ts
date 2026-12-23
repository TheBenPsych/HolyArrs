import { describe, expect, it } from 'vitest';
import { harborTitle } from './name.ts';

describe('harborTitle', () => {
	it('names Angler in page titles', () => {
		expect(harborTitle('Library · HolyArrs')).toBe('Library · Angler');
		expect(harborTitle('HolyArrs')).toBe('Angler');
	});
	it('leaves other titles alone', () => {
		expect(harborTitle('Dune · Angler')).toBe('Dune · Angler');
		expect(harborTitle('HolyArrsX')).toBe('HolyArrsX');
	});
});
