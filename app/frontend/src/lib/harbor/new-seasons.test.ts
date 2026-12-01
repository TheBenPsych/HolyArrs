import { describe, expect, it } from 'vitest';
import { newSeasonWords } from './new-seasons.ts';

describe('newSeasonWords', () => {
	const now = new Date('2026-12-01T12:00:00Z');
	it('says the season and when', () => {
		expect(newSeasonWords({ season: 3, label: 'Season 3', added_at: '2026-11-29T08:00:00Z' }, now)).toBe('Season 3 · added 2 days ago');
		expect(newSeasonWords({ season: 2, label: 'The Return', added_at: '2026-12-01T08:00:00Z' }, now)).toBe('Season 2: The Return · added today');
	});
});
