import { everyWhileVisible } from './while-visible.ts';
// Loads what Home, the Board and Requests show: requests, downloads, running
// searches and what waits for a decision, read from HolyArrs's own lists, and
// keeps them fresh on the same live events the sidebar uses. News that a
// download is a bit further along only moves its numbers (moving.ts); the rest
// is read again. One copy per page.
import { onDestroy } from 'svelte';
import { api } from '#lib/core/api.ts';
import { live } from '#lib/core/live.svelte.ts';
import { session } from '#lib/core/session.svelte.ts';
import { toasts } from '#lib/core/toasts.svelte.ts';
import { refreshInbox } from '#lib/core/inbox.svelte.ts';
import { liveByTitle } from '#lib/requests/index.ts';
import type { Ask, Decision, DownloadRow, SearchView } from '#lib/core/types.ts';
import { boardCards, type BoardCard } from './board.ts';
import { glide } from './glide.svelte.ts';
import { moveRow } from './moving.ts';
import { say } from './say.svelte.ts';

/** Everything the Downloads page lists, so new episodes and better copies show as "By itself". */
const ALL_DOWNLOADS = '/downloads/view?limit=100&outside_limit=2000';
/** Only downloads for requests (what a member may see). */
const ASKED_DOWNLOADS = '/downloads/view?asked=1';

/** What an approver changed before saying yes. */
export interface ApproveHow {
	library_folder_id: number;
	pick_rules_id: number;
	seasons: number[];
}

export function createBoardData() {
	let asks = $state.raw<Ask[]>([]);
	let downloads = $state.raw<DownloadRow[]>([]);
	let running = $state.raw<SearchView[]>([]);
	let decisions = $state.raw<Decision[]>([]);
	let loaded = $state(false);
	let failed = $state('');
	let now = $state(new Date());
	/** Requests answered here: true for yes, false for no. They show their new place at once, before the answer is sent. */
	let answered = $state.raw(new Map<number, boolean>());
	/** Answers that reached Harbor; the next read shows them for real. */
	const sent = new Set<number>();
	const mark = (ids: number[], yes: boolean | null) => {
		const next = new Map(answered);
		for (const id of ids) {
			if (yes === null) next.delete(id);
			else next.set(id, yes);
		}
		answered = next;
	};

	const approver = $derived(session.can('approve'));
	const manager = $derived(session.can('manage_library'));
	const canAsk = $derived(session.can('ask') || approver);

	let busy = false;
	let again = false;
	async function load() {
		if (busy) return void (again = true);
		busy = true;
		try {
			const done = [...sent];
			const [a, d, s, n] = await Promise.all([
				canAsk ? api.get<{ asks: Ask[] }>('/asks') : Promise.resolve({ asks: [] as Ask[] }),
				api.get<{ downloads: DownloadRow[] }>(manager ? ALL_DOWNLOADS : ASKED_DOWNLOADS).catch(() => ({ downloads: [] as DownloadRow[] })),
				manager ? api.get<{ running: SearchView[] }>('/searches').catch(() => ({ running: [] as SearchView[] })) : Promise.resolve({ running: [] as SearchView[] }),
				manager ? api.get<{ items: Decision[] | null }>('/needs-decision').catch(() => null) : Promise.resolve({ items: [] as Decision[] })
			]);
			asks = a.asks ?? [];
			downloads = d.downloads ?? [];
			running = s.running ?? [];
			if (n) decisions = n.items ?? [];
			// Answers sent before this read are in it now; one still waiting for its Undo stays as it is.
			if (done.length) mark(done, null);
			for (const id of done) sent.delete(id);
			failed = '';
		} catch (e) {
			failed = e instanceof Error ? e.message : String(e);
		} finally {
			now = new Date();
			loaded = true;
			busy = false;
			if (again) {
				again = false;
				void load();
			}
		}
	}

	// Live news moves cards; a quiet read every 30 seconds keeps the times right.
	let soon: ReturnType<typeof setTimeout> | undefined;
	const later = () => {
		if (soon) return;
		soon = setTimeout(() => {
			soon = undefined;
			void load();
		}, 1200);
	};
	const offs = ['ask', 'ask_removed', 'import', 'title', 'search', 'slot', 'resync'].map((topic) => live.on(topic, later));
	offs.push(
		live.on('download', (data) => {
			const moved = moveRow(downloads, data);
			if (moved) downloads = moved;
			else later();
		})
	);
	const tick = everyWhileVisible(30_000, () => void load());
	onDestroy(() => {
		offs.forEach((off) => off());
		tick();
		clearTimeout(soon);
	});

	const titleLive = $derived(liveByTitle(downloads, running));
	// A request answered a moment ago: a yes is already being looked for, a no is gone.
	const shownAsks = $derived(
		asks.flatMap((a) => {
			const yes = answered.get(a.id);
			if (yes === undefined) return [a];
			return yes ? [{ ...a, state: 'approved', adding: true, problem: undefined } as Ask] : [];
		})
	);
	const cards = $derived<BoardCard[]>(boardCards({ asks: shownAsks, live: titleLive, downloads: manager ? downloads : [], rows: downloads, now }));

	/** Sends one answer. keepalive: it still goes out while the tab closes. how: another folder, rule or fewer seasons ("Change it"). */
	const send = (id: number, yes: boolean, note: string, how: Partial<ApproveHow> = {}) =>
		api.request(`/asks/${id}/${yes ? 'approve' : 'turn-down'}`, { method: 'POST', body: yes ? { note, library_folder_id: 0, pick_rules_id: 0, ...how } : { note }, keepalive: true });
	const nameOf = (id: number) => asks.find((x) => x.id === id)?.name ?? 'the request';
	const refused = (id: number, name: string, e: unknown) => {
		mark([id], null);
		toasts.push(`Could not answer ${name}`, 'fail', { body: e instanceof Error ? e.message : String(e) });
	};

	/** Says yes or no to a waiting request at once. A no carries the reason the person will see. */
	async function answer(id: number, yes: boolean, note = '') {
		const name = nameOf(id);
		mark([id], yes);
		try {
			await send(id, yes, note);
			sent.add(id);
			toasts.push(yes ? `Approved ${name}` : `Said no to ${name}`, 'ok');
			void refreshInbox();
		} catch (e) {
			refused(id, name, e);
		}
		void load();
	}

	/**
	 * answerSoon shows the answer at once and offers Undo (and "Say why" for a
	 * no, unless the reason came with it). It is only sent when the Undo runs
	 * out, so an Undo costs nothing.
	 */
	function answerSoon(ids: number | number[], yes: boolean, how?: Partial<ApproveHow>, note = '') {
		const list = Array.isArray(ids) ? ids : [ids];
		if (!list.length) return;
		const names = list.map(nameOf);
		void glide(() => mark(list, yes), list.map((id) => `ask-${id}`));
		say({
			text: list.length > 1 ? `${yes ? 'Approved' : 'Turned down'} ${list.length} requests` : `${yes ? 'Approved' : 'Turned down'} ${names[0]}`,
			why: !yes && !note,
			undo: () => void glide(() => mark(list, null), list.map((id) => `ask-${id}`)),
			commit: async (reason) => {
				await Promise.all(
					list.map((id, i) =>
						send(id, yes, reason || note, how).then(
							() => void sent.add(id),
							(e) => refused(id, names[i], e)
						)
					)
				);
				void refreshInbox();
				void load();
			}
		});
	}

	/** Do this first: puts a download at the front of its Downloader's line. */
	let firsts = $state(new Set<string>());
	async function first(c: BoardCard) {
		if (c.downloadId == null) return;
		firsts = new Set([...firsts, c.key]);
		try {
			await api.post(`/downloads/${c.downloadId}/top`, {});
			toasts.push(`${c.name} is first in line now`, 'ok');
		} catch (e) {
			firsts = new Set([...firsts].filter((k) => k !== c.key));
			toasts.push(`Could not move ${c.name} to the front`, 'fail', { body: e instanceof Error ? e.message : String(e) });
		}
	}

	return {
		load,
		answer,
		answerSoon,
		first,
		get firsts() { return firsts; },
		get cards() { return cards; },
		get asks() { return asks; },
		get downloads() { return downloads; },
		get decisions() { return decisions; },
		get loaded() { return loaded; },
		get failed() { return failed; },
		get now() { return now; },
		get approver() { return approver; },
		get manager() { return manager; }
	};
}
