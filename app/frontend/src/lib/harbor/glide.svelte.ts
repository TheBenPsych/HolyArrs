// Covers slide to their new place when you make a choice (redesign 4, R2):
// approve something in Needs you and its cover moves into tonight's row.
// Covers only carry a moving name while that happens, so opening another page
// is not disturbed. Without the browser's help, or with less motion asked
// for, the change just happens.
import { tick } from 'svelte';
import { canViewTransition } from '#lib/core/motion.ts';

/** The rows on the move right now, by key. Only their covers slide; a cover scrolled out of its row must not show over the menu. */
export const gliding = $state<{ keys: string[] }>({ keys: [] });

export async function glide(change: () => void, keys: string[] = []): Promise<void> {
	const doc = document as Document & { startViewTransition?: (run: () => Promise<void>) => { finished: Promise<void> } };
	if (!canViewTransition() || !doc.startViewTransition || document.visibilityState !== 'visible') return change();
	gliding.keys = keys;
	await tick();
	try {
		await doc.startViewTransition(async () => {
			change();
			await tick();
		}).finished;
	} catch {
		// Another change came in between; the page already shows it.
	} finally {
		gliding.keys = [];
	}
}
