import { describe, expect, it } from 'vitest';
import { discoverFor } from './old-pages.ts';

const at = (p: string) => discoverFor(new URL(p, 'http://tower:6262'))?.query ?? null;

describe('links to the pages Discover replaced', () => {
	it('lead to Discover with the same words and kind', () => {
		expect(at('/explore')).toBe('');
		expect(at('/popular?type=movies')).toBe('?kind=movie');
		expect(at('/search?q=dune%20part%20three')).toBe('?q=dune+part+three');
		expect(at('/search?q=dune&kind=show')).toBe('?kind=show&q=dune');
		expect(at('/explore?type=music')).toBe('?kind=music');
	});
	it('stay where they were when Discover has nothing like it', () => {
		expect(at('/search?q=nolan&kind=people')).toBeNull();
		expect(at('/search?kind=music')).toBeNull();
		expect(at('/explore?genre=27')).toBeNull();
		expect(at('/explore?old=1')).toBeNull();
	});
});
