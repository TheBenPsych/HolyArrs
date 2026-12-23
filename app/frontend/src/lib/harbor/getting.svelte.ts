// "Get it" on Discover (redesign 4, batch 2, Ben 2026-12-21). One press gets a
// title with the usual choices; an open title lets you change them first. The
// cover changes at once and six seconds of Undo run before anything is sent
// (say.svelte.ts), so an Undo costs nothing. People who look after the Library
// add straight away; everyone else asks. Movies, shows, anime, music, books
// and manga all go through here.
import { SvelteMap } from 'svelte/reactivity';
import { api, message, ApiError } from '#lib/core/api.ts';
import { session } from '#lib/core/session.svelte.ts';
import { toasts } from '#lib/core/toasts.svelte.ts';
import { refreshInbox } from '#lib/core/inbox.svelte.ts';
import type { LibraryFolder, PickRulesView, TitleView } from '#lib/core/types.ts';
import { savedDefaults, startChoices } from '#lib/mediafiles/index.ts';
import { askBody, showAddBody, type What } from './discover.ts';
import type { Cover, Sizes } from './finding.ts';
import { gotLine, type MangaGot } from './manga.ts';
import { say } from './say.svelte.ts';

export interface Choice {
	folderId: number;
	rulesId: number;
	/** Shows: every season, only new episodes, or the picked ones. Artists: every album or only new ones. */
	what: What;
	picked: number[];
	/** Other movies of the same series to get too (TMDB ids). */
	also: string[];
	/** Books: to read, to listen to, or both. */
	format: 'both' | 'ebook' | 'audiobook';
}

/** Books and manga have no folder or quality rule to choose. */
const plain = (c: Pick<Cover, 'kind'>) => c.kind === 'manga' || c.kind === 'book';

const folderKind = (c: Pick<Cover, 'kind'>) => (c.kind === 'artist' ? 'artist' : c.kind === 'show' ? 'show' : 'movie');

export function createGetting(onsent: () => void) {
	const mine = new SvelteMap<string, 'got' | 'asked'>();
	const ids = new SvelteMap<string, number>();
	let folders = $state.raw<LibraryFolder[]>([]);
	let rules = $state.raw<PickRulesView[]>([]);
	let sizes = $state.raw<Sizes | null>(null);
	let trouble = $state('');
	const manager = $derived(session.can('manage_library'));
	const mayGet = $derived(session.can('ask') || manager || session.can('approve'));

	let reading: Promise<void> | undefined;
	let usual: Awaited<ReturnType<typeof savedDefaults.load>> | null = null;
	/** Folders, quality rules and usual sizes, read once per visit. */
	function ready(): Promise<void> {
		reading ??= (async () => {
			void api.get<Sizes>('/harbor/sizes').then((s) => (sizes = s), () => {});
			if (!manager) return;
			try {
				const [f, r, d] = await Promise.all([
					api.get<{ library_folders: LibraryFolder[] }>('/library-folders'),
					api.get<{ pick_rules: PickRulesView[] }>('/pick-rules'),
					savedDefaults.load()
				]);
				folders = f.library_folders ?? [];
				rules = r.pick_rules ?? [];
				usual = d;
				trouble = '';
			} catch (e) {
				reading = undefined;
				trouble = `Angler could not read your folders: ${message(e)}`;
			}
		})();
		return reading;
	}

	const foldersOf = (c: Pick<Cover, 'kind'>) => folders.filter((f) => f.kind === folderKind(c));
	const rulesOf = (c: Pick<Cover, 'kind'>) => rules.filter((r) => !r.kinds.length || r.kinds.includes(folderKind(c)));

	/** The usual folder and quality rule for a title. */
	function usualOf(c: Pick<Cover, 'kind'>): { folderId: number; rulesId: number } {
		if (plain(c)) return { folderId: 0, rulesId: 0 };
		if (c.kind !== 'artist') return startChoices(usual, folders, rules, c.kind as 'movie' | 'show');
		const fs = foldersOf(c);
		const f = fs.find((x) => x.health === 'ok') ?? fs[0];
		const rs = rulesOf(c);
		return { folderId: f?.id ?? 0, rulesId: rs.find((x) => x.id === f?.default_pick_rules_id)?.id ?? rs[0]?.id ?? 0 };
	}

	const post = <T>(path: string, body: unknown) => api.request<T>(path, { method: 'POST', body, keepalive: true });
	const addMovie = async (tmdb: string, o: Choice) =>
		(await post<{ title: TitleView }>('/titles', { id: `tmdb:${tmdb}`, follow: true, library_folder_id: Math.max(0, o.folderId), pick_rules_id: o.rulesId, search_on_add: true })).title;

	async function send(c: Cover, o: Choice): Promise<'got' | 'asked'> {
		if (c.kind === 'manga') {
			const r = await post<MangaGot>('/harbor/manga/get', { title: c.name, on: c.on ?? [] });
			if (r.error && !r.total) throw new Error(r.error);
			if (!r.total) toasts.push(gotLine(r), 'info');
			return 'got';
		}
		if (c.kind === 'book') {
			await post('/harbor/media/book/get', { key: c.bookKey, name: c.name, author: c.author, year: c.year, cover: c.art, format: o.format });
			return 'got';
		}
		if (!manager) {
			const body = c.kind === 'artist' ? { kind: 'artist', id: `mbid:${c.mbid}`, albums: [], follow: true } : askBody({ kind: c.kind, tmdb: c.tmdb ?? '', what: o.what, picked: o.picked });
			const rest = o.also.map((id) => post('/asks', askBody({ kind: 'movie', tmdb: id, what: 'all', picked: [] })).catch(() => {}));
			const r = await post<{ ask: { id: number; state: string } }>('/asks', body);
			await Promise.all(rest);
			return r.ask.state === 'asked' ? 'asked' : 'got';
		}
		if (c.kind === 'movie') {
			// All sent at once, so closing the page loses none. One that cannot be added does not stop the rest.
			const rest = o.also.map((id) => addMovie(id, o).catch(() => {}));
			ids.set(c.key, (await addMovie(c.tmdb ?? '', o)).id);
			await Promise.all(rest);
			return 'got';
		}
		if (c.kind === 'show') {
			const t = (await post<{ title: TitleView }>('/shows', showAddBody({ id: `tmdb:${c.tmdb}`, what: o.what, picked: o.picked, folderId: Math.max(0, o.folderId), rulesId: o.rulesId, start: true }))).title;
			ids.set(c.key, t.id);
			return 'got';
		}
		await post('/artists', { id: `mbid:${c.mbid}`, follow: true, library_folder_id: Math.max(0, o.folderId), pick_rules_id: o.rulesId, keep_up_to_date: true, albums: o.what === 'future' ? 'future' : 'all', new_albums: 'all' });
		return 'got';
	}

	/** Shows it as on its way (or asked for) at once, and sends it when the Undo runs out. */
	async function get(c: Cover, choice?: Partial<Choice>) {
		if (mine.has(c.key)) return;
		mine.set(c.key, manager || plain(c) ? 'got' : 'asked');
		await ready();
		if (manager && !plain(c) && trouble) {
			mine.delete(c.key);
			toasts.push(`Could not get ${c.name}`, 'fail', { body: trouble });
			return;
		}
		const o: Choice = { ...usualOf(c), what: 'all', picked: [], also: [], format: 'both', ...choice };
		const n = o.also.length;
		say({
			text: `${manager || plain(c) ? 'Getting' : 'Asking for'} ${c.name}${n ? ` and ${n} more` : ''}`,
			undo: () => void mine.delete(c.key),
			commit: async () => {
				try {
					mine.set(c.key, await send(c, o));
				} catch (e) {
					if (e instanceof ApiError && e.status === 409) {
						const id = e.body.title_id;
						if (typeof id === 'number') ids.set(c.key, id);
						toasts.push(`${c.name} is already in your Library`, 'info');
					} else {
						mine.delete(c.key);
						toasts.push(`Could not get ${c.name}`, 'fail', { body: message(e) });
					}
				}
				void refreshInbox();
				onsent();
			}
		});
	}

	return {
		ready,
		get,
		usualOf,
		foldersOf,
		rulesOf,
		get mine() { return mine; },
		get ids() { return ids; },
		get folders() { return folders; },
		get sizes() { return sizes; },
		get trouble() { return trouble; },
		get manager() { return manager; },
		get mayGet() { return mayGet; }
	};
}
export type Getting = ReturnType<typeof createGetting>;
