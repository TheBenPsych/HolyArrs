// The one place that puts a stuck download right (redesign 4, R4 + R6). Home's
// Needs you list, the Downloads page and the problem drawer all use it, so
// the same button does the same thing everywhere, and every choice can be
// undone for a few seconds before it is sent.
import { api, message } from '#lib/core/api.ts';
import { to } from '#lib/core/paths.ts';
import { plainReason } from '#lib/core/plain.ts';
import { toasts } from '#lib/core/toasts.svelte.ts';
import type { ReleaseView } from '#lib/core/types.ts';
import { whyNot, type ProblemItem } from './activity.ts';
import { glide } from './glide.svelte.ts';
import { say } from './say.svelte.ts';

/** Problems you told Harbor to keep trying: key -> hidden until (ms). Kept on this device. */
const WAIT_KEY = 'harbor.downloads.waiting';
function readWaiting(): Record<string, number> {
	try {
		const v = JSON.parse(localStorage.getItem(WAIT_KEY) ?? '{}') as Record<string, number>;
		const now = Date.now();
		return Object.fromEntries(Object.entries(v).filter(([, until]) => until > now));
	} catch {
		return {};
	}
}

/** waitUntil: Harbor's next try and ten minutes, or twelve hours when it does not say when it tries again. */
export function waitUntil(retryAt: string | undefined, now: number): number {
	const at = Date.parse(retryAt ?? '');
	return at > now ? at + 10 * 60_000 : now + 12 * 3_600_000;
}

export function createFixes(reload: () => Promise<void>) {
	let waiting = $state.raw<Record<string, number>>(readWaiting());
	/** Choices made a moment ago: the row goes at once. */
	let gone = $state.raw(new Set<string>());
	const drop = (key: string) => (gone = new Set([...gone, key]));
	const back = (key: string) => (gone = new Set([...gone].filter((k) => k !== key)));

	function keep(next: Record<string, number>) {
		waiting = next;
		try {
			localStorage.setItem(WAIT_KEY, JSON.stringify(next));
		} catch {
			// Private windows: it lasts this visit.
		}
	}

	/** Hides the row, offers Undo, then sends. */
	function choose(p: ProblemItem, text: string, run: () => Promise<unknown>) {
		void glide(() => drop(p.key));
		say({
			text,
			undo: () => void glide(() => back(p.key)),
			commit: async () => {
				try {
					await run();
				} catch (e) {
					toasts.push(`That did not work for ${p.name}`, 'fail', { body: plainReason(message(e)).text });
				}
				await reload();
				back(p.key);
			}
		});
	}
	const post = (path: string, body?: unknown) => api.request(path, { method: 'POST', ...(body ? { body } : {}), keepalive: true });

	return {
		/** The problems still to be answered. */
		left: (all: ProblemItem[]) => all.filter((p) => !gone.has(p.key) && !(waiting[p.key] > Date.now())),
		/** The ones you told Harbor to keep trying. */
		kept: (all: ProblemItem[]) => all.filter((p) => !gone.has(p.key) && waiting[p.key] > Date.now()),

		/** Keep looking: hidden until Harbor's next try. */
		wait(p: ProblemItem) {
			void glide(() => keep({ ...waiting, [p.key]: waitUntil(p.retryAt, Date.now()) }));
			say({ text: `Still looking for ${p.name}`, undo: () => void glide(() => keep(Object.fromEntries(Object.entries(waiting).filter(([k]) => k !== p.key)))) });
		},

		/** The problem's own button, when it is not a page to open. */
		fix(p: ProblemItem) {
			switch (p.fix.action) {
				case 'another':
					return choose(p, `Getting another copy of ${p.name}`, () => post(`/downloads/${p.downloadId}/mark-failed`));
				case 'look':
					return choose(p, `Looking for ${p.name} again`, () => post(`/needs-decision/${p.slotId}/decide`, { action: 'search' }));
				case 'import':
					return choose(p, `Trying ${p.name} again`, () => post(`/downloads/${p.downloadId}/import`));
				case 'resume':
					return choose(p, `Starting ${p.name} again`, () => post(`/downloads/${p.downloadId}/resume`));
			}
		},

		/** A copy picked by hand in the drawer. */
		pick(p: ProblemItem, r: ReleaseView) {
			choose(p, `Getting ${p.name}`, () => post(`/releases/${r.id}/choose`, { force: !!whyNot(r), ...(p.slotId ? { slot_id: p.slotId } : {}) }));
		},

		/** Stop looking: removes the download and blocks its copy, or closes the decision. */
		stop(p: ProblemItem) {
			choose(p, `Stopped looking for ${p.name}`, async () => {
				if (p.decision) return post(`/needs-decision/${p.slotId}/decide`, { action: 'stop' });
				if (!p.downloadId) return;
				await post(`/downloads/${p.downloadId}/remove`, { delete_files: true, turn_down: true, search_again: false });
				if (p.kind === 'movie' && p.titleId) await api.request(`/titles/${p.titleId}`, { method: 'PUT', body: { keep_up_to_date: false }, keepalive: true });
			});
		}
	};
}

/** Where a problem's button goes when it opens a page (Tower), or null. */
export const fixPage = (p: ProblemItem): string | null => (p.fix.action === 'tower' ? to('/tower') : null);
