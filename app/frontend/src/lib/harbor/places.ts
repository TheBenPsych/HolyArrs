// Angler's two menus (picked by Ben): a slim bar of 7 places, and beside it a
// second menu that names every page of the place you are in. The same list
// draws the All pages map and answers the Find box, so a page cannot be in one
// and missing from another.
//
// It is built from HolyArrs's own side menu (routes/(frame)/nav.ts), so no
// permission rule changes: a page shows only when HolyArrs's menu lets this
// person open the page it belongs to. A HolyArrs page this list does not name
// (a pinned plugin page, or a new one) goes under "More" in Tower, so nothing
// is lost. Pure, so it is testable without a browser.
import type { settingsGroups } from './tower-bold.ts';

/** The parts of a sidebar row Harbor reads. Matches NavItem in routes/(frame)/nav.ts. */
export interface HarborItem {
	href: string;
	label: string;
	icon: string;
	need: string | null;
	badge?: number;
	badgeLabel?: string;
	dot?: boolean | 'bad';
}

/** The parts of a sidebar section Harbor reads. Matches NavSection in routes/(frame)/nav.ts. */
export interface HarborSection<I extends HarborItem = HarborItem> {
	id: string;
	label: string | null;
	items: I[];
}

export type PlaceId = 'home' | 'find' | 'requests' | 'downloads' | 'library' | 'tower' | 'settings';

export interface PlacePage {
	/** Never shown: "library/movies". */
	id: string;
	name: string;
	href: string;
	/** What is on the page, for All pages and the Find box. */
	what: string;
	/** What the old apps called it. */
	was?: string;
	count?: number;
	/** Something here needs a look. */
	bad?: boolean;
	/** The count is people waiting for an answer. */
	asks?: boolean;
}

export interface PlaceGroup {
	name: string;
	pages: PlacePage[];
}

export interface Place {
	id: PlaceId;
	name: string;
	icon: string;
	line: string;
	groups: PlaceGroup[];
	/** People waiting for an answer. */
	asks?: number;
	bad?: boolean;
}

export interface PlacesInput {
	/** May look after the Library. */
	manager: boolean;
	/** May answer requests. */
	approver?: boolean;
	/** Tower's light. */
	towerDot?: 'red' | 'amber' | 'green';
	/** Things that keep going wrong (Tower, Issues). */
	issues?: number;
	/** Downloads moving now. */
	moving?: number;
	/** Downloads that wait for a decision. */
	stuck?: number;
	/** Reported problems nobody has fixed yet. */
	reports?: number;
	/** The Settings pages this person may open, in their groups. */
	settings?: ReturnType<typeof settingsGroups<{ href: string; label: string; about: string }>>;
	/** A Settings page with something to put right. */
	flagged?: (href: string) => boolean;
	/** The old apps' name for a Settings page. */
	was?: (href: string) => string;
}

type Need = (c: Ctx) => boolean;
interface Ctx {
	manager: boolean;
	approver: boolean;
	has: (href: string) => boolean;
	hasBase: (path: string) => boolean;
}
type Def = [id: string, name: string, href: string, what: string, need: Need, was?: string];

const manager: Need = (c) => c.manager;
const video: Need = (c) => c.has('/library?kind=movie') || c.has('/library?kind=show');
const both =
	(...n: Need[]): Need =>
	(c) =>
		n.every((f) => f(c));
const on =
	(href: string): Need =>
	(c) =>
		c.has(href);
const downloads: Need = (c) => c.hasBase('/downloads');
const system: Need = (c) => c.has('/health') || c.has('/settings');

const PLACES: { id: Exclude<PlaceId, 'settings'>; name: string; icon: string; line: string; groups: [string, Def[]][] }[] = [
	{
		id: 'home', name: 'Home', icon: 'home', line: 'What needs you and what lands tonight',
		groups: [['', [['home/today', 'Today', '/', 'Requests to answer, problems, what lands next and what landed today', () => true]]]]
	},
	{
		id: 'find', name: 'Find', icon: 'search', line: 'Something new to watch, hear or read',
		groups: [
			['Look around', [
				['find/search', 'Search', '/discover', 'A title or a mood, like funny or under 2 hours. Movies, shows, anime, music, books and manga', on('/explore')],
				['find/popular', 'Popular now', '/discover?show=popular', 'What people are watching this week, by kind', on('/explore')],
				['find/soon', 'Out soon', '/discover?show=soon', 'Day by day. Get one now and it comes in when it is out', on('/explore')],
				['find/services', 'New on each service', '/discover?show=services', 'Netflix, Disney+, Max, Prime Video and Apple TV+', on('/explore')],
				['find/like', 'More like yours', '/discover?show=like', 'Picked from what you already have', on('/explore')]
			]],
			['Go deeper', [
				['find/collections', 'Whole collections', '/discover?show=collections', 'Get the rest of a movie series in one press', on('/explore')],
				['find/people', 'Actors and directors', '/discover?show=people', 'Everything someone made, and what you miss', on('/explore')],
				['find/ideas', 'Ask for ideas', '/discover?show=ideas', 'Say it in your own words, like a funny movie from the 90s', on('/explore')]
			]]
		]
	},
	{
		id: 'requests', name: 'Requests', icon: 'requests', line: 'What people asked for',
		groups: [
			['Requests', [
				['requests/now', 'Needs your yes', '/requests', 'Who asked for what. Say yes or no, change the quality, or say why not', on('/requests')],
				['requests/way', 'On its way', '/requests?tab=way', 'Where each request is now: finding a copy, downloading or on Glowfin', on('/requests')],
				['requests/arrived', 'Arrived', '/requests?tab=arrived', 'What landed and who it was for', on('/requests')],
				['requests/down', 'Turned down', '/requests?tab=down', 'With the reason. Say yes after all', on('/requests')]
			]],
			['People', [
				['requests/people', 'Who can ask', '/requests?tab=people', 'Always yes, you decide or cannot ask, and how many a week', both(on('/requests'), (c) => c.approver)],
				['requests/reports', 'Reported problems', '/requests/reports', 'Bad picture, wrong sound, missing subtitles', on('/requests')]
			]]
		]
	},
	{
		id: 'downloads', name: 'Downloads', icon: 'download', line: 'What is coming in, and what came in',
		groups: [
			['Downloads', [
				['downloads/now', 'Right now', '/downloads', 'Speed, VPN and space, pause all, and what comes next', downloads, 'Activity, Queue'],
				['downloads/stuck', 'Stuck', '/downloads?show=problems', 'What went wrong. Keep looking, choose a copy or stop looking', downloads],
				['downloads/looking', 'Still looking', '/downloads?show=looking', 'What has no good copy yet. Look now or choose a copy', downloads],
				['downloads/finished', 'Finished', '/downloads?show=finished', 'What came in and where it went', downloads],
				['downloads/skipped', 'Copies turned down', '/downloads?show=skipped', 'Each copy it said no to, and why. Allow a copy again, and the release groups you follow', both(downloads, manager), 'Blocklist']
			]],
			['By date', [
				['downloads/calendar', 'Calendar', '/calendar', 'By day or month: what comes out, and what is out but still missing', on('/calendar')],
				['downloads/history', 'History', '/downloads/history', 'Arrived, better copies, turned away, requests, subtitles and removed', on('/downloads/history')],
				['downloads/bin', 'Recycle bin', '/downloads/history?only=bin', 'Put a deleted file back within 7 days', on('/downloads/history'), 'Recently deleted']
			]]
		]
	},
	{
		id: 'library', name: 'Library', icon: 'library', line: 'Everything you have',
		groups: [
			['Your library', [
				['library/movies', 'Movies', '/library?kind=movie', 'Sort, filter, search, pictures or list. Tick several and change them together', on('/library?kind=movie'), 'Radarr'],
				['library/shows', 'Shows', '/library?kind=show', 'The same tools, plus seasons and episodes', on('/library?kind=show'), 'Sonarr'],
				['library/anime', 'Anime', '/library?kind=anime', 'The same tools, for anime shows and movies', video, 'Sonarr'],
				['library/music', 'Music', '/library?kind=artist', 'Artists, albums and songs. Get just one song or a playlist', on('/library?kind=artist'), 'Lidarr'],
				['library/books', 'Books', '/books', 'Ebooks and audiobooks', video, 'Readarr'],
				['library/manga', 'Manga', '/library?kind=manga', 'Volumes and chapters', manager, 'Mylar']
			]],
			['Fix and tidy', [
				['library/missing', 'Missing', '/library?show=missing', 'Missing, specials and waiting to come out. Look now or choose a copy', manager, 'the wanted list'],
				['library/better', 'Could be better', '/library?show=missing&tab=better', 'A better copy may exist', manager, 'the cutoff unmet list'],
				['library/subtitles', 'Subtitles', '/subtitles', 'Needs subtitles, just added, timing fixed and turned down', both(manager, video), 'Bazarr'],
				['library/tidy', 'Tidy up', '/library/tidy', 'Doubles, low quality copies, missing posters and the biggest files', manager],
				['library/leaving', 'Leaving soon', '/library/leaving-soon', 'What the clean-up would remove. Keep any of it', video, 'Maintainerr']
			]],
			['Manage', [
				['library/follow', 'Who you follow', '/following', 'Artists, authors and manga, and what to get when something new is out', manager, 'monitored artists'],
				['library/bring', 'Bring in files', '/tower?tab=drops', 'Drop folders on Tower, a whole library that is already on the drives, or files you pick by hand', manager, 'Library import and Manual import'],
				['library/rename', 'Rename files', '/library/rename', 'See each new name before anything changes', manager, 'Organize'],
				['library/manga-sites', 'Manga sites and files', '/library/manga', 'Which site each chapter comes from', manager],
				['library/numbers', 'Library numbers', '/library/stats', 'Space by kind, picture types and titles by year', on('/library/stats')]
			]]
		]
	},
	{
		id: 'tower', name: 'Tower', icon: 'drive', line: 'The computer it all runs on',
		groups: [
			['Right now', [
				['tower/now', 'Overview', '/tower', 'What needs you, readings, drives, apps, game servers and the black box', system],
				['tower/watching', 'Who is watching', '/tower?tab=watching', 'Who, what and on which TV, and who watched the most', both(system, manager), 'Tautulli'],
				['tower/issues', 'Issues', '/tower?tab=issues', 'What keeps going wrong, with a fix list to copy', both(system, manager)],
				['tower/stats', 'Numbers', '/tower?tab=stats', 'Sites, downloads, pages and jobs by day, week or month', both(system, manager)],
				['tower/health', 'Health checks', '/health', 'Every app and site it is linked to, green or not', on('/health'), 'System, Status']
			]],
			['Runs by itself', [
				['tower/jobs', 'Jobs', '/tower?tab=jobs', 'Each job, when it last ran, Run now', both(system, manager), 'System, Tasks'],
				['tower/shrinker', 'Shrinker', '/tower?tab=shrinker', 'Makes files smaller at night, with Put back', both(system, manager), 'Tdarr'],
				['tower/rules', 'Everyday rules', '/tower?tab=rules', 'What it does by itself, as plain sentences', both(system, manager)],
				['tower/addons', 'Add-ons', '/add-ons', 'Small extras, on or off', on('/add-ons'), 'Plugins']
			]],
			['Old apps', [['tower/switchover', 'Switch-over', '/tower?tab=switchover', 'Move one old app at a time, and put it back', both(system, manager)]]]
		]
	}
];

/** Pages one Find page replaced: their links lead there, so the menu leaves them out. */
const RETIRED = new Set(['/explore', '/popular', '/search', '/board']);

/** buildPlaces: the places and pages this person may open, with what needs a look. */
export function buildPlaces(sections: HarborSection[], opts: PlacesInput): Place[] {
	const items = sections.flatMap((s) => s.items);
	const base = (href: string) => href.split('?')[0];
	const ctx: Ctx = {
		manager: opts.manager,
		approver: !!opts.approver,
		has: (href) => items.some((i) => i.href === href),
		hasBase: (path) => items.some((i) => base(i.href) === path)
	};
	const waiting = items.find((i) => i.href === '/requests')?.badge ?? 0;
	const places: Place[] = PLACES.map((p) => ({
		id: p.id, name: p.name, icon: p.icon, line: p.line,
		groups: p.groups
			.map(([name, defs]) => ({ name, pages: defs.filter((d) => d[4](ctx)).map(([id, n, href, what, , was]): PlacePage => ({ id, name: n, href, what, ...(was ? { was } : {}) })) }))
			.filter((g) => g.pages.length)
	}));
	const page = (id: string) => places.flatMap((p) => p.groups.flatMap((g) => g.pages)).find((x) => x.id === id);
	const mark = (id: string, more: Partial<PlacePage>) => Object.assign(page(id) ?? {}, more);
	// For people who only ask, the count is news about their own requests.
	if (!ctx.approver) mark('requests/now', { name: 'Waiting for a yes', what: 'What you asked for that nobody has answered yet' });
	if (waiting) mark(ctx.approver ? 'requests/now' : 'requests/arrived', { count: waiting, asks: true });
	if (opts.reports) mark('requests/reports', { count: opts.reports });
	if (opts.moving) mark('downloads/now', { count: opts.moving });
	if (opts.stuck) mark('downloads/stuck', { count: opts.stuck, bad: true });
	if (opts.issues) mark('tower/issues', { count: opts.issues, bad: true });

	const byId = (id: PlaceId) => places.find((p) => p.id === id)!;
	if (waiting) byId('requests').asks = waiting;
	if (opts.towerDot && opts.towerDot !== 'green') byId('tower').bad = true;

	// HolyArrs pages nothing above names: a pinned plugin page, or a new one.
	const named = new Set(places.flatMap((p) => p.groups.flatMap((g) => g.pages.map((x) => x.href))));
	const lost = items.filter((i) => !named.has(i.href) && !RETIRED.has(base(i.href)) && i.href !== '/settings');
	if (lost.length) byId('tower').groups.push({ name: 'More', pages: lost.map((i) => ({ id: `more${i.href}`, name: i.label, href: i.href, what: '' })) });

	if (ctx.has('/settings')) {
		const flagged = opts.flagged ?? (() => false);
		const groups = (opts.settings ?? []).map(({ group, items: list }) => ({
			name: group.label,
			pages: list.map((s): PlacePage => {
				const was = opts.was?.(s.href);
				return { id: s.href.slice(1), name: s.label, href: s.href, what: s.about.replace(/\.$/, ''), ...(was ? { was } : {}), ...(flagged(s.href) ? { bad: true } : {}) };
			})
		}));
		// Your own account sits with the settings that are only yours.
		const mine: PlacePage = { id: 'settings/account', name: 'Your account', href: '/settings/account', what: 'Picture, name, password and linked accounts' };
		const you = groups.find((g) => g.pages.some((x) => x.href === '/settings/appearance'));
		if (you?.pages.some((x) => x.href === mine.href)) you.pages = [...you.pages];
		else if (you) you.pages.push(mine);
		else groups.push({ name: 'Just you', pages: [mine] });
		places.push({
			id: 'settings', name: 'Settings', icon: 'settings', line: 'Every choice, in groups',
			groups: [{ name: '', pages: [{ id: 'settings/home', name: 'All settings', href: '/settings', what: 'Search by any name, what needs a look and what changed lately' }] }, ...groups],
			...(groups.some((g) => g.pages.some((x) => x.bad)) || items.find((i) => i.href === '/settings')?.dot ? { bad: true } : {})
		});
	}
	return places.filter((p) => p.groups.length);
}

export const pagesOf = (places: Place[]): PlacePage[] => places.flatMap((p) => p.groups.flatMap((g) => g.pages));

/** One page only: the second menu has nothing to choose from, so it stays shut. */
export const isSolo = (p: Place | null | undefined): boolean => !p || pagesOf([p]).length < 2;

/** The rows a title's own page can belong to: its address does not say its kind. */
export type RowId = 'discover' | 'movies' | 'shows' | 'anime' | 'music' | 'books' | 'manga';
const ownPage = (r: RowId) => (r === 'discover' ? 'find/search' : `library/${r}`);

/** The page a deeper address belongs to, for addresses no menu page starts with. */
function parentOf(path: string, search: Pick<URLSearchParams, 'get'>): string | null {
	const under = (p: string) => path === p || path.startsWith(p + '/');
	if (under('/people')) return 'find/people';
	if (['/explore', '/popular', '/search', '/ai', '/title'].some(under)) return 'find/search';
	if (under('/board')) return 'requests/now';
	if (under('/music') || /^\/library\/\d+\/albums\//.test(path)) return 'library/music';
	if (path === '/library') return ({ show: 'library/shows', anime: 'library/anime', artist: 'library/music', manga: 'library/manga' } as Record<string, string>)[search.get('kind') ?? ''] ?? 'library/movies';
	if (under('/library/manga')) return 'library/manga';
	if (under('/library/missing-subtitles')) return 'library/subtitles';
	if (under('/library/copies') || under('/library/held')) return 'library/tidy';
	if (under('/library/turned-down')) return 'downloads/skipped';
	if (under('/library/deleted')) return 'downloads/bin';
	if (under('/library/import') || under('/library/import-files')) return 'library/bring';
	if (under('/library')) return 'library/movies';
	if (under('/plugins')) return 'tower/addons';
	if (under('/activity/playback')) return 'tower/watching';
	if (under('/account')) return 'settings/account';
	return null;
}

/** How well a menu address fits this one: -1 for not at all, more for a closer fit. */
function fit(href: string, path: string, search: Pick<URLSearchParams, 'get'>): number {
	const [p, query] = href.split('?');
	if (!query) return p === '/' ? (path === '/' ? 1 : -1) : path === p ? p.length : path.startsWith(p + '/') ? p.length - 0.5 : -1;
	if (path !== p) return -1;
	const want = [...new URLSearchParams(query)];
	// The Library keeps the kind in the address while it shows what is missing.
	if (path === '/library' && search.get('show') === 'missing' && !query.includes('show=')) return -1;
	return want.every(([k, v]) => search.get(k) === v) ? p.length + want.length * 100 : -1;
}

/** placeHere: the place and page for this address. own: a title's page says which row it belongs to. */
export function placeHere(places: Place[], path: string, search: Pick<URLSearchParams, 'get'>, own: RowId | null = null): { place: Place | null; page: PlacePage | null } {
	const at = (id: string | null) => {
		for (const place of places) for (const g of place.groups) for (const page of g.pages) if (page.id === id) return { place, page };
		return null;
	};
	if (own) {
		const mine = at(ownPage(own));
		if (mine) return mine;
	}
	let best: { place: Place; page: PlacePage; n: number } | null = null;
	for (const place of places)
		for (const g of place.groups)
			for (const page of g.pages) {
				const n = fit(page.href, path, search);
				if (n >= 0 && (!best || n > best.n)) best = { place, page, n };
			}
	// "/library/12" and "/library/turned-down" start like a menu page but belong to another one.
	if (best && best.page.href.split('?')[0] === path) return { place: best.place, page: best.page };
	const up = at(parentOf(path, search));
	if (up) return up;
	if (best) return { place: best.place, page: best.page };
	return { place: null, page: null };
}

/** The phone bar: Home, Find, Downloads, Library and More, which holds the rest. */
const ON_BAR: readonly PlaceId[] = ['home', 'find', 'downloads', 'library'];
export const onBar = (id: PlaceId): boolean => ON_BAR.includes(id);

export interface BarTab {
	id: string;
	label: string;
	icon: string;
	place?: Place;
	current: boolean;
	badge?: number;
	dot?: boolean;
}

export function barTabs(places: Place[], here: PlaceId | null, everything = false): BarTab[] {
	const out: BarTab[] = places.filter((p) => onBar(p.id)).map((p) => ({ id: p.id, label: p.name, icon: p.icon, place: p, current: !everything && p.id === here }));
	const rest = places.filter((p) => !onBar(p.id));
	const asks = rest.reduce((n, p) => n + (p.asks ?? 0), 0);
	out.push({ id: 'more', label: 'More', icon: 'grid', current: everything || (!!here && !onBar(here)), ...(asks ? { badge: asks } : {}), ...(!asks && rest.some((p) => p.bad) ? { dot: true } : {}) });
	return out;
}

const words = (s: string) => s.toLowerCase().split(/[^\p{L}\p{N}]+/u).filter(Boolean);

/**
 * findPages: pages by their name, by what the old apps called them, or by what
 * is on them, best first. Every typed word must be found.
 */
export function findPages(places: Place[], typed: string, max = 6): { place: Place; group: string; page: PlacePage; by: 'name' | 'was' | 'what' }[] {
	const q = words(typed);
	if (!q.length || q.join('').length < 2) return [];
	const all = (text: string) => {
		const w = words(text);
		return q.every((t) => w.some((x) => x.startsWith(t)));
	};
	const out: { place: Place; group: string; page: PlacePage; by: 'name' | 'was' | 'what'; n: number }[] = [];
	for (const place of places)
		for (const g of place.groups)
			for (const page of g.pages) {
				const name = page.name.toLowerCase();
				const by = all(page.name) ? 'name' : all(page.was ?? '') ? 'was' : all(`${page.name} ${page.what} ${g.name}`) ? 'what' : null;
				if (!by) continue;
				const n = by === 'name' ? (name === q.join(' ') ? 0 : name.startsWith(q.join(' ')) ? 1 : 2) : by === 'was' ? 3 : 4;
				out.push({ place, group: g.name, page, by, n });
			}
	return out.sort((a, b) => a.n - b.n).slice(0, max).map(({ n: _n, ...x }) => x);
}
