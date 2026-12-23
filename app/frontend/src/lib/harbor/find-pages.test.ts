import { describe, expect, it } from 'vitest';
import { FIND_PAGES, kindFor, parseShow, sectionsOf, soonGroups, takeTurns, type FindShow } from './find-pages.ts';
import type { Cover } from './finding.ts';

const now = new Date('2026-12-23T18:00:00'); // a Wednesday
const c = (key: string, out?: string): Cover => ({ key, kind: 'movie', name: key, was: 'new', out });
const have = [{ id: 7, name: 'Severance', kind: 'show' }, { id: 8, name: 'Heat', kind: 'movie' }];

describe('the pages of Find', () => {
	it('an address nobody knows opens Search', () => {
		expect(parseShow(null)).toBe('search');
		expect(parseShow('toString')).toBe('search');
		expect(parseShow('soon')).toBe('soon');
	});
	it('a kind a page does not have falls back to everything', () => {
		expect(kindFor('soon', 'manga')).toBe('all');
		expect(kindFor('popular', 'anime')).toBe('anime');
	});
	it('every wall reads something for each of its kinds, except the ones you search in', () => {
		for (const show of ['search', 'popular', 'soon', 'services', 'like'] as FindShow[])
			for (const kind of FIND_PAGES[show].kinds) {
				const n = sectionsOf(show, kind, 8, have).length;
				if (kind === 'manga' || kind === 'book') expect(n).toBe(0);
				else expect(n, `${show} ${kind}`).toBeGreaterThan(0);
			}
	});
	it('keeps to the kind and the service', () => {
		expect(sectionsOf('services', 'show', 337, have)[0].paths).toEqual(['/discover?row=harbor_new_on&kind=show&services=337&region=US']);
		expect(sectionsOf('soon', 'movie', 8, have)[0]).toMatchObject({ paths: ['/harbor/soon?kind=movie'], dated: true });
		expect(sectionsOf('like', 'movie', 8, have).map((s) => s.title)).toEqual(['Because you have Heat']);
	});
	it('lists take turns and a title shows once', () => {
		expect(takeTurns([[c('a'), c('b'), c('c')], [c('x'), c('a')]]).map((x) => x.key)).toEqual(['a', 'x', 'b', 'c']);
	});
	it('cuts what is out soon into weeks and months', () => {
		const g = soonGroups([c('feb', '2027-02-02'), c('eve', '2026-12-24'), c('today', '2026-12-23'), c('sat', '2026-12-26'), c('jan', '2027-01-15'), c('ny', '2026-12-31'), c('sat2', '2026-12-26')], now);
		expect(g[0].covers.map((x) => x.key)).toEqual(['today', 'eve', 'sat', 'sat2']);
		expect(g.map((x) => [x.name, x.covers.length])).toEqual([['In the next 7 days', 4], ['The week after', 1], ['January 2027', 1], ['February 2027', 1]]);
	});
});
