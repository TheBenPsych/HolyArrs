import { describe, expect, it } from 'vitest';
import { askBody, badgeOf, becauseSeeds, collectionLine, permsFor, ruleOf, seasonsKept, showAddBody } from './discover.ts';

describe('Discover', () => {
	it('badges say Here or Asked', () => {
		expect(badgeOf({ in_library: true, ask: null })).toBe('here');
		expect(badgeOf({ in_library: false, ask: { state: 'asked' } })).toBe('asked');
		expect(badgeOf({ in_library: false, ask: { state: 'turned_down' } })).toBeNull();
	});
	it('because seeds mix shows and movies, newest first', () => {
		const s = becauseSeeds([
			{ id: 1, name: 'Old', kind: 'movie', added_at: '2026-01-01' },
			{ id: 2, name: 'New', kind: 'movie', added_at: '2026-11-01' },
			{ id: 3, name: 'Show', kind: 'show', added_at: '2026-10-01' },
			{ id: 4, name: 'Band', kind: 'artist', added_at: '2026-11-02' }
		]);
		expect(s.map((x) => x.name)).toEqual(['Show', 'New', 'Old']);
	});
});

describe('Adding', () => {
	it('shows: what to get becomes the right add', () => {
		expect(showAddBody({ id: 'tmdb:1', what: 'all', folderId: 2, rulesId: 3, start: true })).toMatchObject({ seasons: 'all', new_seasons: 'all', search_on_add: true, library_folder_id: 2, pick_rules_id: 3 });
		expect(showAddBody({ id: 'tmdb:1', what: 'future', folderId: 2, rulesId: 3, start: true })).toMatchObject({ seasons: 'future', new_seasons: 'all' });
		expect(seasonsKept('pick', [3, 1, 3, 0])).toEqual([1, 3]);
		expect(showAddBody({ id: 'tmdb:1', what: 'pick', picked: [3, 1, 3, 0], folderId: 2, rulesId: 3, start: true })).toMatchObject({ seasons: 'none', new_seasons: 'none', season_numbers: [1, 3], search_on_add: true });
		expect(showAddBody({ id: 'tmdb:1', what: 'all', picked: [2], folderId: 2, rulesId: 3, start: true })).not.toHaveProperty('season_numbers');
		expect(seasonsKept('all', [1])).toEqual([]);
	});
	it('asks', () => {
		expect(askBody({ kind: 'movie', tmdb: '5', what: 'all', picked: [] })).toEqual({ id: 'tmdb:5', follow: true });
		expect(askBody({ kind: 'show', tmdb: '5', what: 'future', picked: [] })).toMatchObject({ future_only: true });
		expect(askBody({ kind: 'show', tmdb: '5', what: 'pick', picked: [2] })).toMatchObject({ seasons: [2] });
	});
	it('whole collection lists only the missing others', () => {
		const c = { name: 'Dune', parts: [{ tmdb_id: '1', in_library: true }, { tmdb_id: '2' }, { tmdb_id: '3', ask: { state: 'asked' } }, { tmdb_id: '4' }] };
		expect(collectionLine(c, '4')).toEqual({ name: 'Dune', missing: ['2'] });
		expect(collectionLine({ name: 'X', parts: [{ tmdb_id: '1' }] }, '1')).toBeNull();
	});
});

describe('Requests', () => {
	it('who can ask', () => {
		expect(ruleOf({ role: 'owner', perms: [] })).toBe('owner');
		expect(ruleOf({ role: 'member', perms: ['ask'] })).toBe('approve');
		expect(ruleOf({ role: 'member', perms: ['ask', 'auto_approve'] })).toBe('auto');
		expect(ruleOf({ role: 'member', perms: [] })).toBe('cant');
		expect(permsFor('auto', ['save_files', 'ask'])).toEqual(['save_files', 'ask', 'auto_approve']);
		expect(permsFor('cant', ['ask', 'auto_approve', 'save_files'])).toEqual(['save_files']);
	});
});
