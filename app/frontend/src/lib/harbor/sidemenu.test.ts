import { describe, expect, it } from 'vitest';
import type { HarborSection } from './sidemenu.ts';
import { harborSideMenu, moreGroups, rowOf, sideHere, sideTabs } from './sidemenu.ts';

// What buildNav gives an owner (routes/(frame)/nav.ts), trimmed to the parts Harbor reads.
const owner: HarborSection[] = [
	{ id: 'top', label: null, items: [
		{ href: '/', label: 'Home', icon: 'home', need: null },
		{ href: '/explore', label: 'Explore', icon: 'compass', need: null },
		{ href: '/popular', label: 'New & popular', icon: 'sparkle', need: null }
	] },
	{ id: 'library', label: 'Library', items: [
		{ href: '/library?kind=movie', label: 'Movies', icon: 'film', need: null },
		{ href: '/library?kind=show', label: 'Shows', icon: 'tv', need: null },
		{ href: '/library?kind=artist', label: 'Music', icon: 'music', need: null },
		{ href: '/library/stats', label: 'Stats', icon: 'gauge', need: 'manage_library' }
	] },
	{ id: 'yours', label: 'Yours', items: [
		{ href: '/calendar', label: 'Calendar', icon: 'calendar', need: null },
		{ href: '/requests', label: 'Requests', icon: 'requests', need: 'wishlist', badge: 3 }
	] },
	{ id: 'activity', label: 'Activity', items: [
		{ href: '/downloads', label: 'Downloads', icon: 'download', need: 'manage_library', badge: 2 },
		{ href: '/downloads/history', label: 'History', icon: 'clock', need: 'manage_library' }
	] },
	{ id: 'system', label: 'System', items: [
		{ href: '/health', label: 'Status', icon: 'shield', need: 'manage_library' },
		{ href: '/plugins', label: 'Plugins', icon: 'grid', need: 'owner' },
		{ href: '/settings', label: 'Settings', icon: 'settings', need: 'staff', dot: true }
	] }
];

const member: HarborSection[] = [
	{ id: 'top', label: null, items: [{ href: '/', label: 'Home', icon: 'home', need: null }, { href: '/explore', label: 'Explore', icon: 'compass', need: null }] },
	{ id: 'library', label: 'Library', items: [{ href: '/library?kind=movie', label: 'Movies', icon: 'film', need: null }] },
	{ id: 'yours', label: 'Yours', items: [{ href: '/downloads', label: 'Downloads', icon: 'download', need: null }, { href: '/requests', label: 'Requests', icon: 'requests', need: 'wishlist' }] }
];

describe('harborSideMenu', () => {
	it('groups the owner menu the way Ben picked, with Books between Music and Manga', () => {
		const m = harborSideMenu(owner, { manager: true, towerDot: 'red' });
		expect(m.groups.map((g) => [g.label, g.rows.map((r) => r.label)])).toEqual([
			[null, ['Home', 'Discover', 'Requests', 'Downloads', 'Calendar']],
			['Library', ['Movies', 'Shows', 'Anime', 'Music', 'Books', 'Manga', 'Missing', 'Subtitles']],
			[null, ['History']]
		]);
		expect(m.bottom.map((r) => r.label)).toEqual(['Tower', 'Settings']);
		expect(m.bottom[0].dot).toBe('red');
		expect(m.groups[0].rows[2].badge).toBe(3);
	});

	it('keeps every other page as a tab of its row', () => {
		const m = harborSideMenu(owner, { manager: true });
		const rows = [...m.groups.flatMap((g) => g.rows), ...m.bottom];
		const tabs = (id: string) => rows.find((r) => r.id === id)!.tabs.map((t) => t.href);
		// Explore, New & Popular, Search and the Board became part of Discover and Requests.
		expect(tabs('discover')).toEqual(['/discover']);
		expect(tabs('requests')).toEqual(['/requests']);
		expect(tabs('movies')).toEqual(expect.arrayContaining(['/library/stats', '/library/tidy']));
		expect(tabs('tower')).toEqual(expect.arrayContaining(['/tower', '/health', '/plugins', '/tower?tab=jobs']));
		// Harbor's own Tower pages come first, the detail pages last.
		const own = tabs('tower').map((h) => h.startsWith('/tower'));
		expect(own.indexOf(false)).toBe(own.lastIndexOf(true) + 1);
		const gone = new Set(['/explore', '/popular']);
		for (const s of owner) for (const i of s.items) if (!gone.has(i.href)) expect(rows.some((r) => r.tabs.some((t) => t.href === i.href))).toBe(true);
	});

	it('shows family members only what HolyArrs lets them open', () => {
		const m = harborSideMenu(member, { manager: false });
		const all = [...m.groups.flatMap((g) => g.rows), ...m.bottom].map((r) => r.label);
		expect(all).toEqual(['Home', 'Discover', 'Requests', 'Downloads', 'Movies', 'Anime', 'Books']);
	});
});

describe('sideHere', () => {
	const m = harborSideMenu(owner, { manager: true });
	const at = (url: string) => {
		const u = new URL(url, 'http://x');
		return sideHere(m, u.pathname, u.searchParams);
	};
	it('finds the row for each page', () => {
		expect(at('/').row?.id).toBe('home');
		expect(at('/library?kind=show').row?.id).toBe('shows');
		expect(at('/library?kind=anime').row?.id).toBe('anime');
		expect(at('/library?show=missing').row?.id).toBe('missing');
		expect(at('/library/stats').row?.id).toBe('movies');
		expect(at('/library/stats').tab).toBe('/library/stats');
		expect(at('/downloads/history').row?.id).toBe('history');
		expect(at('/tower?tab=jobs').tab).toBe('/tower?tab=jobs');
		expect(at('/settings/alerts').row?.id).toBe('settings');
		expect(at('/books').row?.id).toBe('books');
		expect(at('/subtitles').row?.id).toBe('subtitles');
	});
	it('knows rows for pages that are not in the menu', () => {
		expect(rowOf('/title/movie/123')).toBe('movies');
		expect(rowOf('/people/5')).toBe('discover');
	});
});

describe('sideTabs', () => {
	it('gives phones Home, Discover, Requests, Downloads and More', () => {
		const m = harborSideMenu(owner, { manager: true, towerDot: 'red' });
		const t = sideTabs(m, 'tower');
		expect(t.map((x) => x.label)).toEqual(['Home', 'Discover', 'Requests', 'Downloads', 'More']);
		expect(t[4].current).toBe(true);
		expect(t[4].dot).toBe(true);
		expect(sideTabs(m, 'downloads')[3].current).toBe(true);
		// The Library lives under More now.
		expect(sideTabs(m, 'music')[4].current).toBe(true);
	});
});

describe('moreGroups', () => {
	it('lists what the tab bar does not: Library, then Calendar and History, then Tower and Settings', () => {
		const g = moreGroups(harborSideMenu(owner, { manager: true, towerDot: 'red' }));
		expect(g.map((x) => [x.label, x.rows.map((r) => r.label)])).toEqual([
			['Library', ['Movies', 'Shows', 'Anime', 'Music', 'Books', 'Manga', 'Missing', 'Subtitles']],
			[null, ['Calendar', 'History']],
			[null, ['Tower', 'Settings']]
		]);
	});
});
