import { describe, expect, it } from 'vitest';
import { askBody, badgeOf, becauseSeeds, collectionLine, foundCounts, hideHave, limitWords, permsFor, rowPlan, ruleOf, seasonsKept, showAddBody, sortFound, tabOf, whereWord, type Found } from './discover.ts';

describe('Discover', () => {
	it('badges say Here or Asked', () => {
		expect(badgeOf({ in_library: true, ask: null })).toBe('here');
		expect(badgeOf({ in_library: false, ask: { state: 'asked' } })).toBe('asked');
		expect(badgeOf({ in_library: false, ask: { state: 'turned_down' } })).toBeNull();
		expect(hideHave([{ in_library: true, ask: null }, { in_library: false, ask: null }], true)).toHaveLength(1);
	});
	it('rows: popular, coming soon, anime, because, new on', () => {
		const r = rowPlan('all', [{ id: 4, name: 'Severance', kind: 'show' }]);
		expect(r.map((x) => x.key).slice(0, 4)).toEqual(['popular', 'soon', 'anime', 'because-4']);
		expect(r.find((x) => x.key === 'new-8')?.query).toBe('row=harbor_new_on&services=8&region=US');
		expect(rowPlan('movie', [{ id: 4, name: 'Severance', kind: 'show' }]).some((x) => x.key === 'because-4')).toBe(false);
		expect(rowPlan('music', [])).toEqual([]);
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
	it('search results: asked, here, then new; counts per kind', () => {
		const f = (key: string, kind: Found['kind'], state: Found['state']): Found => ({ key, kind, state, name: key, sub: '' });
		const list = [f('a', 'movie', 'new'), f('b', 'movie', 'here'), f('c', 'show', 'asked'), f('d', 'manga', 'new')];
		expect(sortFound(list).map((x) => x.key)).toEqual(['c', 'b', 'a', 'd']);
		expect(foundCounts(list)).toMatchObject({ all: 4, movie: 2, show: 1, manga: 1, anime: 0 });
	});
});

describe('Add box', () => {
	it('shows: what to get becomes the right add', () => {
		expect(showAddBody({ id: 'tmdb:1', what: 'all', folderId: 2, rulesId: 3, start: true })).toMatchObject({ seasons: 'all', new_seasons: 'all', search_on_add: true, library_folder_id: 2, pick_rules_id: 3 });
		expect(showAddBody({ id: 'tmdb:1', what: 'future', folderId: 2, rulesId: 3, start: true })).toMatchObject({ seasons: 'future', new_seasons: 'all' });
		expect(showAddBody({ id: 'tmdb:1', what: 'first', folderId: 2, rulesId: 3, start: true })).toMatchObject({ seasons: 'none', new_seasons: 'none', search_on_add: false });
		expect(seasonsKept('pick', [3, 1, 3, 0])).toEqual([1, 3]);
		expect(seasonsKept('first', [])).toEqual([1]);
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
	it('tabs and where words', () => {
		expect(tabOf({ state: 'asked' })).toBe('needs');
		expect(tabOf({ state: 'approved' })).toBe('way');
		expect(tabOf({ state: 'available' })).toBe('arrived');
		expect(tabOf({ state: 'turned_down' })).toBe('down');
		expect(whereWord('coming', false).word).toBe('Coming in');
		expect(whereWord('coming', true).word).toBe('Problem');
		expect(whereWord('asked', false).word).toBe('Waiting');
	});
	it('who can ask', () => {
		expect(ruleOf({ role: 'owner', perms: [] })).toBe('owner');
		expect(ruleOf({ role: 'member', perms: ['ask'] })).toBe('approve');
		expect(ruleOf({ role: 'member', perms: ['ask', 'auto_approve'] })).toBe('auto');
		expect(ruleOf({ role: 'member', perms: [] })).toBe('cant');
		expect(permsFor('auto', ['save_files', 'ask'])).toEqual(['save_files', 'ask', 'auto_approve']);
		expect(permsFor('cant', ['ask', 'auto_approve', 'save_files'])).toEqual(['save_files']);
		expect(limitWords(null, 5, false)).toBe('5 a week');
		expect(limitWords(0, 5, false)).toBe('No limit');
		expect(limitWords(3, 5, true)).toBe('No limit');
	});
});
