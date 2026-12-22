import { describe, expect, it } from 'vitest';
import type { TitleView } from '#lib/core/types.ts';
import { filterCounts, isNewThisWeek, matchesWords, readShelf, shelfListView, shelvesFor } from './shelves.ts';

const t = (o: Partial<TitleView>): TitleView => ({ id: 1, kind: 'movie', name: 'X', ids: null, keep_up_to_date: true, why_added: '', release_gate: '', gate_delay_days: 0, stage: 'released', gate_open: true, gate_reason: '', artwork: [], versions: [], slots: [], ...o }) as TitleView;
const file = (resolution: number, state = 'in_library') => [{ id: 1, version: '', version_id: 1, state, state_label: '', file: { RelativePath: 'a', Size: 1, AddedAt: '', Quality: { resolution } } }] as unknown as TitleView['slots'];
const anime = { original_language: 'ja', genres: ['Animation'] };

describe('shelves', () => {
	it('gives Anime and Manga shelves of their own, and no Manga or Music for Kids', () => {
		expect(shelvesFor({ kid: false, manage: true })).toEqual(['movie', 'show', 'anime', 'artist', 'manga']);
		expect(shelvesFor({ kid: false, manage: false })).toEqual(['movie', 'show', 'anime', 'artist']);
		expect(shelvesFor({ kid: true, manage: true })).toEqual(['movie', 'show', 'anime']);
	});
	it('reads the shelf from the link, falling back when not allowed', () => {
		expect(readShelf('anime', ['movie', 'anime'])).toBe('anime');
		expect(readShelf('manga', ['movie', 'show'])).toBe('movie');
		expect(readShelf('nonsense', ['show'])).toBe('show');
	});
	it('shows the HolyArrs list only when asked, and never for Anime or Manga', () => {
		expect(shelfListView(new URLSearchParams('kind=movie&list=1'))).toBe(true);
		expect(shelfListView(new URLSearchParams('kind=movie'))).toBe(false);
		expect(shelfListView(new URLSearchParams('kind=anime&list=1'))).toBe(false);
	});
});

describe('filters and search', () => {
	const now = Date.parse('2026-11-22T12:00:00Z');
	it('counts new, missing and better copies', () => {
		const ts = [t({ added_at: '2026-11-20T00:00:00Z', slots: file(1080) }), t({ slots: file(720, 'better_wanted') }), t({ slots: [] })];
		expect(filterCounts(ts, now)).toEqual({ gaps: 0, better: 1, missing: 1, new: 1 });
		expect(isNewThisWeek({ added_at: '2026-11-01T00:00:00Z' }, now)).toBe(false);
	});
	it('matches every word, ignoring accents', () => {
		expect(matchesWords('Pokémon: The First Movie', 'pokemon first')).toBe(true);
		expect(matchesWords('Heat', 'heat 2')).toBe(false);
	});
});
