import { describe, expect, it } from 'vitest';
import { browserOf, loopOf, pageOf } from './watchdog.ts';

describe('watchdog', () => {
	it('names pages and folds ids', () => {
		expect(pageOf('/explore', new URLSearchParams())).toEqual({ page: '/explore', name: 'Explore' });
		expect(pageOf('/library', new URLSearchParams('kind=show&x=1'))).toEqual({ page: '/library?kind=show', name: 'Shows' });
		expect(pageOf('/library/123', new URLSearchParams()).page).toBe('/library/id');
		expect(pageOf('/tower', new URLSearchParams('tab=issues')).name).toBe('Tower › Issues');
	});
	it('reads the browser', () => {
		expect(browserOf('Mozilla/5.0 (Windows NT 10.0; rv:134.0) Gecko/20100101 Firefox/134.0')).toBe('Firefox 134');
		expect(browserOf('Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 Chrome/131.0 Mobile Safari/537.36')).toBe('Chrome 131 on a phone');
	});
	it('finds a loop only past 30 in a minute', () => {
		expect(loopOf(new Map([['/a', 29]]))).toBeNull();
		expect(loopOf(new Map([['/a', 31], ['/b', 40]]))).toEqual({ route: '/b', count: 40 });
	});
});
