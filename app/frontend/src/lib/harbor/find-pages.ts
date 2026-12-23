// The pages of Find: which rows each one reads, which kinds it can show, and
// how "Out soon" is cut into weeks and months. Pure, so testable without
// a browser. What a cover says is in finding.ts.
import { DKINDS, NEW_ON, type DKind } from './discover.ts';
import type { Cover } from './finding.ts';

export type FindShow = 'search' | 'popular' | 'soon' | 'services' | 'like' | 'collections' | 'people' | 'ideas';

interface FindPage {
	title: string;
	sub?: string;
	kinds: DKind[];
}

const VIDEO: DKind[] = ['all', 'movie', 'show'];

export const FIND_PAGES: Record<FindShow, FindPage> = {
	search: { title: 'Find something new', kinds: DKINDS.map((k) => k.id) },
	popular: { title: 'Popular this week', kinds: ['all', 'movie', 'show', 'anime', 'music'] },
	soon: { title: 'Out soon', sub: 'Get one now and it comes in by itself once there is a copy to watch at home.', kinds: VIDEO },
	services: { title: 'New on each service', kinds: VIDEO },
	like: { title: 'More like yours', sub: 'Picked from the newest titles you have.', kinds: VIDEO },
	collections: { title: 'Whole collections', sub: 'Movie series you have a part of. One press gets the rest.', kinds: [] },
	people: { title: 'Actors and directors', sub: 'Open a name to see everything they made, and what you miss.', kinds: [] },
	ideas: { title: 'Ask for ideas', sub: 'Say it in your own words. Mix a mood, a time, a length or a name.', kinds: [] }
};

export const parseShow = (v: string | null): FindShow => (v && Object.hasOwn(FIND_PAGES, v) ? (v as FindShow) : 'search');

/** The kind in the address, when this page can show it. */
export const kindFor = (show: FindShow, k: DKind): DKind => (FIND_PAGES[show].kinds.includes(k) ? k : 'all');

export interface Section {
	id: string;
	title?: string;
	/** The lists it is made of. They take turns, so none crowds the others out. */
	paths: string[];
	/** Says the day over each cover, in groups. */
	dated?: boolean;
	/** One line that scrolls sideways instead of a wall. */
	line?: boolean;
}

type Seed = { id: number; name: string; kind: string };
const forKind = (kind: DKind, sep = '&') => (kind === 'movie' || kind === 'show' ? `${sep}kind=${kind}` : '');

/** sectionsOf: what a page of Find reads. because: titles you have that "like" rows start from. */
export function sectionsOf(show: FindShow, kind: DKind, service: number, because: Seed[]): Section[] {
	if (kind === 'music') return [{ id: 'music', paths: ['/music-trending?kind=artist&region=global'] }];
	if (kind === 'manga' || kind === 'book') return [];
	const anime = '/discover?row=harbor_anime_season&kind=show';
	if (kind === 'anime') return [{ id: 'anime', paths: [anime] }];
	const row = (name: string) => `/discover?row=${name}${forKind(kind)}`;
	const like = because.filter((t) => kind === 'all' || t.kind === kind);
	const similar = (t: Seed) => `/discover?row=similar&id=${t.id}`;
	switch (show) {
		case 'search':
			return [{ id: 'search', paths: [row('trending'), `${row('harbor_new_on')}&services=${NEW_ON[0].id}&region=US`, ...(kind === 'movie' ? [] : [anime]), ...like.slice(0, 2).map(similar)] }];
		case 'popular':
			return [{ id: 'popular', paths: [row('trending'), row('popular')] }];
		case 'soon':
			return [{ id: 'soon', paths: [`/harbor/soon${forKind(kind, '?')}`], dated: true }];
		case 'services':
			return [{ id: 'services', paths: [`${row('harbor_new_on')}&services=${service}&region=US`] }];
		case 'like':
			return like.map((t) => ({ id: `like-${t.id}`, title: `Because you have ${t.name}`, paths: [similar(t)], line: true }));
		default:
			return [];
	}
}

/** takeTurns: one from each list in turn, each title once. */
export function takeTurns(lists: Cover[][]): Cover[] {
	const seen = new Set<string>();
	const out: Cover[] = [];
	for (let i = 0; lists.some((l) => i < l.length); i++)
		for (const l of lists) {
			const c = l[i];
			if (c && !seen.has(c.key)) {
				seen.add(c.key);
				out.push(c);
			}
		}
	return out;
}

/** soonGroups: the next seven days, the week after, then by month. */
export function soonGroups(covers: Cover[], now: Date): { name: string; covers: Cover[] }[] {
	const today = new Date(now.getFullYear(), now.getMonth(), now.getDate(), 12).getTime();
	const groups = new Map<string, Cover[]>();
	for (const c of [...covers].sort((a, b) => (a.out ?? '9').localeCompare(b.out ?? '9'))) {
		const d = c.out ? new Date(`${c.out}T12:00:00`) : null;
		const days = d ? Math.round((d.getTime() - today) / 86_400_000) : null;
		const name = !d || days === null ? 'Later' : days < 7 ? 'In the next 7 days' : days < 14 ? 'The week after' : d.toLocaleDateString('en-US', { month: 'long', ...(d.getFullYear() !== now.getFullYear() ? { year: 'numeric' } : {}) });
		const g = groups.get(name);
		if (g) g.push(c);
		else groups.set(name, [c]);
	}
	return [...groups].map(([name, list]) => ({ name, covers: list }));
}

/** Sentences to start from on "Ask for ideas"; each mixes what the search in plain words reads. */
export const IDEAS: { name: string; tries: string[] }[] = [
	{ name: 'By mood', tries: ['funny movies from the 90s', 'scary movies rated 7 or more', 'family movies under 2 hours', 'mystery shows'] },
	{ name: 'By time', tries: ['movies from the 80s', 'space movies from 2015 on', 'shows from 2024', 'action movies under 2 hours'] },
	{ name: 'By name', tries: ['movies with Tom Hanks', 'shows with Pedro Pascal', 'funny movies with Bill Murray', 'movies with Zendaya'] },
	{ name: 'Leave something out', tries: ['shows no anime', 'space movies no kids', 'scary movies no kids'] }
];
