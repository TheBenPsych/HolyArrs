// Harbor's side menu (redesign 4, R5, picked by Ben 2026-12-21): Home,
// Discover, Requests, Downloads and Calendar on top; a Library row that folds
// open and shut (Movies, Shows, Anime, Music, Books, Manga, Missing,
// Subtitles); History; Tower and Settings at the bottom. Plain names.
//
// It is built from HolyArrs's own side menu (routes/(frame)/nav.ts), so no
// permission rule changes: a row only shows when the page it opens is in
// HolyArrs's menu for this person. Every other HolyArrs page in that menu is
// kept as a small tab on the row it belongs to, so nothing is lost.
// Pure, so it is testable without a browser.


/** The parts of a sidebar row Harbor reads. Matches NavItem in routes/(frame)/nav.ts. */
export interface HarborItem {
	href: string;
	label: string;
	icon: string;
	need: string | null;
	also?: string[];
	badge?: number;
	badgeLabel?: string;
	ring?: number;
	dot?: boolean;
}

/** The parts of a sidebar section Harbor reads. Matches NavSection in routes/(frame)/nav.ts. */
export interface HarborSection<I extends HarborItem = HarborItem> {
	id: string;
	label: string | null;
	items: I[];
}

export type RowId =
	| 'home' | 'discover' | 'requests' | 'calendar'
	| 'movies' | 'shows' | 'anime' | 'music' | 'books' | 'manga' | 'missing' | 'subtitles'
	| 'downloads' | 'history'
	| 'tower' | 'settings';

export interface SideTab {
	href: string;
	label: string;
	badge?: number;
}

export interface SideRow {
	id: RowId;
	label: string;
	icon: string;
	href: string;
	badge?: number;
	badgeLabel?: string;
	/** Tower's dot: red when something is wrong, green when all is fine. */
	dot?: 'red' | 'amber' | 'green';
	/** The row's own page first, then the other pages that belong to it. */
	tabs: SideTab[];
}

export interface SideGroup {
	id: 'top' | 'library' | 'activity';
	label: string | null;
	rows: SideRow[];
}

export interface SideMenu {
	groups: SideGroup[];
	bottom: SideRow[];
}

const base = (href: string) => href.split('?')[0];

/** Pages Harbor adds itself, by the row they belong to (shown to managers). */
const HARBOR_PAGES: { row: RowId; href: string; label: string; manager: boolean }[] = [
	// Issues and Stats (Ben said yes 2026-12-17): what keeps going wrong, and the numbers behind it.
	{ row: 'tower', href: '/tower?tab=issues', label: 'Issues', manager: true },
	{ row: 'tower', href: '/tower?tab=stats', label: 'Stats', manager: true },
	{ row: 'tower', href: '/tower?tab=jobs', label: 'Jobs', manager: true },
	{ row: 'tower', href: '/tower?tab=shrinker', label: 'Shrinker', manager: true },
	{ row: 'tower', href: '/tower?tab=rules', label: 'Rules', manager: true },
	{ row: 'movies', href: '/library/tidy', label: 'Tidy', manager: true },
	{ row: 'manga', href: '/library/manga', label: 'Sites and files', manager: true },
	{ row: 'manga', href: '/following?show=manga', label: 'Who you follow', manager: true },
	{ row: 'music', href: '/following', label: 'Who you follow', manager: true }
];

/** Pages the one Discover page replaced (redesign 4, batch 2): their links lead there now, so the menu leaves them out. */
const RETIRED = new Set(['/explore', '/popular', '/search', '/board']);

/** Which row a page belongs to, for pages that are not a row themselves. */
export function rowOf(path: string, search: Pick<URLSearchParams, 'get'> = new URLSearchParams()): RowId | null {
	const under = (p: string) => path === p || path.startsWith(p + '/');
	if (path === '/') return 'home';
	if (under('/discover') || under('/explore') || under('/popular') || under('/search') || under('/ai') || under('/people')) return 'discover';
	if (under('/requests') || under('/board')) return 'requests';
	if (under('/calendar')) return 'calendar';
	if (under('/books')) return 'books';
	if (under('/subtitles') || under('/library/missing-subtitles')) return 'subtitles';
	if (path === '/library') {
		if (search.get('show') === 'missing') return 'missing';
		const k = search.get('kind');
		if (k === 'show') return 'shows';
		if (k === 'anime') return 'anime';
		if (k === 'artist') return 'music';
		if (k === 'manga') return 'manga';
		return 'movies';
	}
	if (under('/music') || /^\/library\/\d+\/albums\//.test(path)) return 'music';
	if (under('/library/manga')) return 'manga';
	if (under('/library') || under('/title')) return 'movies';
	if (path === '/downloads/history') return 'history';
	if (under('/downloads')) return 'downloads';
	if (under('/tower') || under('/health') || under('/plugins')) return 'tower';
	if (under('/settings')) return 'settings';
	return null;
}

/**
 * harborSideMenu builds the grouped menu from HolyArrs's sections (the
 * output of buildNav). manager: may manage the Library.
 */
export function harborSideMenu(sections: HarborSection[], opts: { manager: boolean; towerDot?: 'red' | 'amber' | 'green'; issues?: number }): SideMenu {
	const items = sections.flatMap((s) => s.items);
	const has = (href: string) => items.find((i) => i.href === href);
	const hasBase = (p: string) => items.find((i) => base(i.href) === p);
	const row = (id: RowId, label: string, icon: string, href: string, from?: HarborItem): SideRow => ({
		id, label, icon, href, tabs: [{ href, label }],
		...(from?.badge ? { badge: from.badge, badgeLabel: from.badgeLabel } : {})
	});

	const top: SideRow[] = [row('home', 'Home', 'home', '/')];
	// One page for finding anything; it replaced Explore, New & Popular and Search.
	if (has('/explore')) top.push(row('discover', 'Discover', 'compass', '/discover'));
	const req = has('/requests');
	if (req) top.push(row('requests', 'Requests', 'requests', '/requests', req));
	// Requests and Downloads are what gets opened most, so they sit together near the top.
	const dl = hasBase('/downloads');
	if (dl) top.push(row('downloads', 'Downloads', 'download', '/downloads', dl));
	if (has('/calendar')) top.push(row('calendar', 'Calendar', 'calendar', '/calendar'));

	const lib: SideRow[] = [];
	const movie = has('/library?kind=movie');
	const show = has('/library?kind=show');
	if (movie) lib.push(row('movies', 'Movies', 'film', '/library?kind=movie'));
	if (show) lib.push(row('shows', 'Shows', 'tv', '/library?kind=show'));
	if (movie || show) lib.push(row('anime', 'Anime', 'sparkle', '/library?kind=anime'));
	if (has('/library?kind=artist')) lib.push(row('music', 'Music', 'music', '/library?kind=artist'));
	// Books sits between Music and Manga (Ben 2026-11-30): ebooks and audiobooks on one page.
	if (movie || show) lib.push(row('books', 'Books', 'library', '/books'));
	if (opts.manager) {
		lib.push(row('manga', 'Manga', 'image', '/library?kind=manga'));
		lib.push(row('missing', 'Missing', 'partOwned', '/library?show=missing'));
		// The subtitle manager (Ben 2026-11-30): replaces Bazarr.
		if (movie || show) lib.push(row('subtitles', 'Subtitles', 'subtitle', '/subtitles'));
	}

	const act: SideRow[] = [];
	if (has('/downloads/history')) act.push(row('history', 'History', 'clock', '/downloads/history'));

	const bottom: SideRow[] = [];
	const settings = has('/settings');
	if (has('/health') || settings) bottom.push({ ...row('tower', 'Tower', 'tools', '/tower'), ...(opts.towerDot ? { dot: opts.towerDot } : {}) });
	if (settings) bottom.push({ ...row('settings', 'Settings', 'settings', '/settings'), ...(settings.dot ? { dot: 'amber' as const } : {}) });

	const all = [...top, ...lib, ...act, ...bottom];
	const byId = (id: RowId | null) => all.find((r) => r.id === id);
	const taken = new Set(all.map((r) => r.href));
	// Every other HolyArrs page in the menu becomes a tab of its row.
	for (const i of items) {
		if (taken.has(i.href) || RETIRED.has(i.href)) continue;
		const q = new URLSearchParams(i.href.split('?')[1] ?? '');
		const r = byId(rowOf(base(i.href), q)) ?? byId('tower') ?? byId('home');
		if (r && !r.tabs.some((t) => t.href === i.href)) r.tabs.push({ href: i.href, label: i.label, badge: i.badge || undefined });
	}
	for (const p of HARBOR_PAGES) {
		if (p.manager && !opts.manager) continue;
		const r = byId(p.row);
		if (!r || r.tabs.some((t) => t.href === p.href)) continue;
		// Harbor's own Tower pages follow Tower itself, HolyArrs's come last; Issues carries how many are open.
		if (p.row === 'tower') {
			const mine = r.tabs.filter((t) => t.href.startsWith('/tower')).length;
			r.tabs.splice(mine, 0, { href: p.href, label: p.label, ...(p.href.endsWith('issues') && opts.issues ? { badge: opts.issues } : {}) });
		} else r.tabs.push({ href: p.href, label: p.label });
	}

	const groups: SideGroup[] = [{ id: 'top', label: null, rows: top }];
	if (lib.length) groups.push({ id: 'library', label: 'Library', rows: lib });
	if (act.length) groups.push({ id: 'activity', label: null, rows: act });
	return { groups, bottom };
}

function matches(href: string, path: string, search: Pick<URLSearchParams, 'get'>): boolean {
	const [p, query] = href.split('?');
	if (query) {
		if (path !== p) return false;
		for (const [k, v] of new URLSearchParams(query).entries()) if (search.get(k) !== v) return false;
		return true;
	}
	return p === '/' ? path === '/' : path === p || path.startsWith(p + '/');
}

/** The row and tab for this page: an exact tab match first, else the row the page belongs to. */
export function sideHere(menu: SideMenu, path: string, search: Pick<URLSearchParams, 'get'>, own: RowId | null = null): { row: SideRow | null; tab: string | null } {
	const rows = [...menu.groups.flatMap((g) => g.rows), ...menu.bottom];
	// A title's own page knows its kind; its address does not.
	const mine = own && rows.find((r) => r.id === own);
	if (mine) return { row: mine, tab: null };
	let best: { row: SideRow; href: string } | null = null;
	for (const r of rows)
		for (const t of r.tabs) {
			if (!matches(t.href, path, search)) continue;
			const better = !best || Number(t.href.includes('?')) > Number(best.href.includes('?')) || (t.href.includes('?') === best.href.includes('?') && t.href.length > best.href.length);
			if (better) best = { row: r, href: t.href };
		}
	if (best) {
		// The Library's own kind rows win over a tab that only matched by path.
		const own = rowOf(path, search);
		if (best.row.id !== own && path === '/library') {
			const r = rows.find((x) => x.id === own);
			if (r) return { row: r, tab: r.href };
		}
		return { row: best.row, tab: best.href };
	}
	const id = rowOf(path, search);
	return { row: rows.find((r) => r.id === id) ?? null, tab: null };
}

/** The Library's own rows, which fold under one Library row. */
export const LIBRARY_ROWS: readonly RowId[] = ['movies', 'shows', 'anime', 'music', 'books', 'manga', 'missing', 'subtitles'];

/** The phone tab bar: Home, Discover, Requests, Downloads, and More (everything else). */
export interface SideTabItem { id: string; label: string; icon: string; href?: string; current: boolean; badge?: number; dot?: boolean }

const TABBED: readonly RowId[] = ['home', 'discover', 'requests', 'downloads'];

export function sideTabs(menu: SideMenu, here: RowId | null): SideTabItem[] {
	const rows = [...menu.groups.flatMap((g) => g.rows), ...menu.bottom];
	const pick = (id: RowId) => rows.find((r) => r.id === id);
	const out: SideTabItem[] = TABBED.map(pick)
		.filter((r): r is SideRow => !!r)
		.map((r) => ({ id: r.id, label: r.label, icon: r.icon, href: r.href, current: r.id === here, badge: r.badge }));
	const elsewhere = !!here && !out.some((t) => t.id === here);
	out.push({ id: 'more', label: 'More', icon: 'menu', href: undefined, current: elsewhere, badge: undefined, ...(pick('tower')?.dot === 'red' ? { dot: true } : {}) });
	return out;
}

/** The phone's More menu: what the tab bar does not hold. The Library first, then Calendar and History, then Tower and Settings. */
export function moreGroups(menu: SideMenu): SideGroup[] {
	const top = menu.groups.find((g) => g.id === 'top')?.rows.filter((r) => !TABBED.includes(r.id)) ?? [];
	const lib = menu.groups.find((g) => g.id === 'library')?.rows ?? [];
	const act = [...top, ...(menu.groups.find((g) => g.id === 'activity')?.rows ?? [])];
	const out: SideGroup[] = [];
	if (lib.length) out.push({ id: 'library', label: 'Library', rows: lib });
	if (act.length) out.push({ id: 'activity', label: null, rows: act });
	if (menu.bottom.length) out.push({ id: 'top', label: null, rows: menu.bottom });
	return out;
}
