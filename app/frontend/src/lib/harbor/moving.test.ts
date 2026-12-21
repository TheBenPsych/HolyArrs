import { describe, expect, it } from 'vitest';
import type { DownloadRow } from '#lib/core/types.ts';
import { moveRow } from './moving.ts';

const rows = [{ id: 7, state: 'downloading', progress: 0.2, speed: 5, eta: 90 }, { id: 8, state: 'downloading', progress: 0.4 }] as unknown as DownloadRow[];

describe('moveRow', () => {
	it('only moves the numbers of the download the news is about', () => {
		const out = moveRow(rows, { ID: 7, State: 'downloading', Progress: 0.3, Speed: 9, ETA: 60 })!;
		expect(out[0]).toMatchObject({ progress: 0.3, speed: 9, eta: 60 });
		expect(out[1]).toBe(rows[1]);
		expect(rows[0].progress).toBe(0.2);
	});
	it('asks for a read when it is new, finished, in another state, or unreadable', () => {
		expect(moveRow(rows, { ID: 99, State: 'downloading', Progress: 0.3 })).toBeNull();
		expect(moveRow(rows, { ID: 7, State: 'downloading', Progress: 1 })).toBeNull();
		expect(moveRow(rows, { ID: 7, State: 'paused', Progress: 0.3 })).toBeNull();
		expect(moveRow(rows, null)).toBeNull();
	});
});
