import { describe, expect, it } from 'vitest';
import { barTabs, buildPlaces, findPages, isSolo, pagesOf, placeHere, type HarborSection, type Place } from './places.ts';
import { settingsGroups, wasName } from './tower-bold.ts';

// What buildNav gives an owner (routes/(frame)/nav.ts), trimmed to the parts Harbor reads.
const it_ = (href: string, label: string, more: object = {}) => ({ href, label, icon: 'home', need: null, ...more });
const owner: HarborSection[] = [
	{ id: 'top', label: null, items: [it_('/', 'Home'), it_('/explore', 'Explore'), it_('/popular', 'New & popular')] },
	{ id: 'library', label: 'Library', items: [it_('/library?kind=movie', 'Movies'), it_('/library?kind=show', 'Shows'), it_('/library?kind=artist', 'Music'), it_('/library/stats', 'Stats')] },
	{ id: 'yours', label: 'Yours', items: [it_('/calendar', 'Calendar'), it_('/requests', 'Requests', { badge: 3 })] },
	{ id: 'activity', label: 'Activity', items: [it_('/downloads', 'Downloads', { badge: 2 }), it_('/downloads/history', 'History')] },
	{ id: 'system', label: 'System', items: [it_('/health', 'Status'), it_('/add-ons', 'Plugins'), it_('/settings', 'Settings'), it_('/add-ons/weather/today', 'Weather')] }
];
const member: HarborSection[] = [
	{ id: 'top', label: null, items: [it_('/', 'Home'), it_('/explore', 'Explore')] },
	{ id: 'library', label: 'Library', items: [it_('/library?kind=movie', 'Movies')] },
	{ id: 'yours', label: 'Yours', items: [it_('/downloads', 'Downloads'), it_('/calendar', 'Calendar'), it_('/requests', 'Requests')] }
];
const settings = settingsGroups([
	{ href: '/settings/library-folders', label: 'Folders', about: 'Where files live.' },
	{ href: '/settings/sources', label: 'Search sites', about: 'Every site.' },
	{ href: '/settings/appearance', label: 'Look and language', about: 'Night and day.' }
]);
const mine = () => buildPlaces(owner, { manager: true, approver: true, towerDot: 'red', issues: 2, moving: 4, stuck: 1, settings, was: wasName, flagged: (h) => h === '/settings/sources' });
const names = (ps: Place[], id: string) => ps.find((p) => p.id === id)?.groups.map((g) => [g.name, g.pages.map((p) => p.name)]);

describe('buildPlaces', () => {
	it('gives the owner 7 places in order', () => {
		expect(mine().map((p) => p.name)).toEqual(['Home', 'Find', 'Requests', 'Downloads', 'Library', 'Tower', 'Settings']);
	});

	it('names every page of a place in its groups', () => {
		expect(names(mine(), 'library')).toEqual([
			['Your library', ['Movies', 'Shows', 'Anime', 'Music', 'Books', 'Manga']],
			['Fix and tidy', ['Missing', 'Could be better', 'Subtitles', 'Tidy up', 'Leaving soon']],
			['Manage', ['Who you follow', 'Bring in files', 'Rename files', 'Manga sites and files', 'Library numbers']]
		]);
		expect(names(mine(), 'settings')).toEqual([
			['', ['All settings']],
			['Library', ['Folders']],
			['Finding and downloading', ['Search sites']],
			['Just you', ['Look and language', 'Your account']]
		]);
	});

	it('keeps every page of the HolyArrs menu, also one it does not know', () => {
		const all = new Set(pagesOf(mine()).map((p) => p.href));
		for (const s of owner) for (const i of s.items) if (!['/explore', '/popular'].includes(i.href)) expect(all.has(i.href), i.href).toBe(true);
		expect(names(mine(), 'tower')?.at(-1)).toEqual(['More', ['Weather']]);
	});

	it('never lists a page twice, and gives every page its own id', () => {
		const pages = pagesOf(mine());
		expect(new Set(pages.map((p) => p.href)).size).toBe(pages.length);
		expect(new Set(pages.map((p) => p.id)).size).toBe(pages.length);
	});

	it('shows family members only what HolyArrs lets them open', () => {
		const ps = buildPlaces(member, { manager: false });
		expect(ps.map((p) => p.name)).toEqual(['Home', 'Find', 'Requests', 'Downloads', 'Library']);
		expect(names(ps, 'requests')).toEqual([['Requests', ['Waiting for a yes', 'On its way', 'Arrived', 'Turned down']], ['People', ['Reported problems']]]);
		expect(names(ps, 'downloads')).toEqual([['Downloads', ['Right now', 'Stuck', 'Still looking', 'Finished']], ['By date', ['Calendar']]]);
		expect(names(ps, 'library')).toEqual([['Your library', ['Movies', 'Anime', 'Books']], ['Fix and tidy', ['Leaving soon']]]);
	});

	it('carries the counts and what needs a look', () => {
		const ps = mine();
		const page = (id: string) => pagesOf(ps).find((p) => p.id === id);
		expect(ps.find((p) => p.id === 'requests')?.asks).toBe(3);
		expect(ps.find((p) => p.id === 'tower')?.bad).toBe(true);
		expect(ps.find((p) => p.id === 'settings')?.bad).toBe(true);
		expect(page('requests/now')).toMatchObject({ count: 3, asks: true });
		expect(page('downloads/now')).toMatchObject({ count: 4 });
		expect(page('downloads/stuck')).toMatchObject({ count: 1, bad: true });
		expect(page('tower/issues')).toMatchObject({ count: 2, bad: true });
		expect(page('settings/sources')).toMatchObject({ bad: true, was: 'Prowlarr indexers' });
		expect(buildPlaces(owner, { manager: true, towerDot: 'green' }).find((p) => p.id === 'tower')?.bad).toBeUndefined();
	});
});

describe('placeHere', () => {
	const ps = mine();
	const at = (url: string, own: 'shows' | null = null) => {
		const u = new URL(url, 'http://x');
		return placeHere(ps, u.pathname, u.searchParams, own).page?.id ?? null;
	};
	it('finds the page for each address', () => {
		const want: Record<string, string> = {
			'/': 'home/today', '/discover': 'find/search', '/discover?kind=book&q=dune': 'find/search',
			'/requests': 'requests/now', '/requests?ask=4': 'requests/now', '/requests?tab=down': 'requests/down', '/requests/reports': 'requests/reports',
			'/downloads': 'downloads/now', '/downloads?show=skipped': 'downloads/skipped', '/downloads?show=skipped&tab=groups': 'downloads/skipped', '/downloads?show=looking': 'downloads/looking', '/downloads/history': 'downloads/history', '/downloads/history?only=bin&title=3': 'downloads/bin', '/calendar?view=month': 'downloads/calendar',
			'/library': 'library/movies', '/library?kind=show&only=missing': 'library/shows', '/library?kind=manga': 'library/manga', '/library?show=missing': 'library/missing', '/library?kind=show&show=missing': 'library/missing', '/library?show=missing&tab=specials': 'library/missing', '/library?show=missing&tab=better': 'library/better',
			'/library/stats': 'library/numbers', '/library/turned-down': 'downloads/skipped', '/library/12/albums/4': 'library/music', '/library/12': 'library/movies', '/library/manga/series': 'library/manga', '/books/3': 'library/books', '/following?show=manga': 'library/follow',
			'/tower': 'tower/now', '/tower?tile=heat': 'tower/now', '/tower?tab=jobs': 'tower/jobs', '/tower?tab=drops': 'library/bring', '/library/import': 'library/bring', '/library/import-files?path=x': 'library/bring', '/health?tab=logs': 'tower/health', '/add-ons/themes': 'tower/addons', '/add-ons/weather/today': 'more/add-ons/weather/today',
			'/settings': 'settings/home', '/settings/sources': 'settings/sources', '/settings/sources/4': 'settings/sources', '/account': 'settings/account', '/settings/account': 'settings/account', '/people/5': 'find/people', '/discover?show=soon': 'find/soon', '/requests?tab=way': 'requests/way', '/title/movie/12': 'find/search'
		};
		expect(Object.fromEntries(Object.keys(want).map((u) => [u, at(u)]))).toEqual(want);
	});
	it('lets a title say which page it belongs to', () => {
		expect(at('/library/12', 'shows')).toBe('library/shows');
	});
	it('has no place for All pages', () => {
		expect(at('/places')).toBe(null);
	});
});

describe('barTabs', () => {
	it('gives phones Home, Find, Downloads, Library and More', () => {
		const t = barTabs(mine(), 'tower');
		expect(t.map((x) => x.label)).toEqual(['Home', 'Find', 'Downloads', 'Library', 'More']);
		expect(t[4]).toMatchObject({ current: true, badge: 3 });
		expect(barTabs(mine(), 'library')[3].current).toBe(true);
	});
	it('puts a dot on More when nobody waits but Tower needs a look', () => {
		expect(barTabs(buildPlaces([...owner.slice(0, 2), ...owner.slice(4)], { manager: true, towerDot: 'red' }), 'home').at(-1)).toMatchObject({ dot: true });
	});
});

describe('isSolo', () => {
	it('is true for a place with one page', () => {
		const ps = mine();
		expect(isSolo(ps[0])).toBe(true);
		expect(isSolo(ps[4])).toBe(false);
		expect(isSolo(null)).toBe(true);
	});
});

describe('findPages', () => {
	const hit = (q: string) => findPages(mine(), q).map((f) => [f.page.name, f.by]);
	it('finds a page by its name first', () => {
		expect(hit('miss')[0]).toEqual(['Missing', 'name']);
	});
	it('finds a page by what the old apps called it', () => {
		expect(hit('prowlarr')[0]).toEqual(['Search sites', 'was']);
		expect(hit('root folders')[0]).toEqual(['Folders', 'was']);
		expect(hit('bazarr')[0]).toEqual(['Subtitles', 'was']);
	});
	it('finds a page by what is on it', () => {
		expect(hit('blurry')).toEqual([]);
		expect(hit('missing posters')).toContainEqual(['Tidy up', 'what']);
	});
	it('needs two letters', () => {
		expect(hit('m')).toEqual([]);
	});
});
