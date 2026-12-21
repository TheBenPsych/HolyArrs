// When everything on its way is here (redesign 4, E7). Home, Downloads and the
// Board each worked this out their own way and could show three different
// times; they all ask here now. Pure, so it is testable without a browser.
import { sameDay } from './board.ts';

export interface Moving {
	/** Bytes of the whole copy, 0 or missing when unknown. */
	size?: number;
	/** 0 to 1. */
	progress?: number;
	/** Bytes a second now. */
	speed?: number;
	/** Seconds left, by the download app. */
	eta?: number;
}

/**
 * finishSeconds is how long until the last one is in. Downloads share one
 * line, so the honest time is the bytes still to come over the speed of them
 * all together, and never less than the slowest one's own time left. 0 means
 * nobody can tell.
 */
export function finishSeconds(items: Moving[]): number {
	if (!items.length) return 0;
	const speed = items.reduce((n, c) => n + Math.max(0, c.speed ?? 0), 0);
	const sized = items.filter((c) => !!c.size && c.progress != null);
	const left = sized.reduce((n, c) => n + c.size! * (1 - Math.max(0, Math.min(1, c.progress!))), 0);
	let sec = 0;
	if (speed > 0 && sized.length === items.length) sec = left / speed;
	for (const c of items) if (c.eta && c.eta > 0 && Number.isFinite(c.eta)) sec = Math.max(sec, c.eta);
	return sec;
}

const FIVE_MIN = 300_000;

/** finishAt is that moment, rounded up to five minutes so it does not flicker; null when nobody can tell. */
export function finishAt(items: Moving[], now: Date): Date | null {
	const sec = finishSeconds(items);
	return sec > 0 ? new Date(Math.ceil((now.getTime() + sec * 1000) / FIVE_MIN) * FIVE_MIN) : null;
}

/** "9:35 PM", "tomorrow 7:15 AM", "Tuesday 3:00 PM", "Jan 4". */
export function whenHere(at: Date, now: Date): string {
	const time = at.toLocaleTimeString('en-US', { hour: 'numeric', minute: '2-digit' });
	if (sameDay(at, now)) return time;
	if (sameDay(at, new Date(now.getTime() + 86_400_000))) return `tomorrow ${time}`;
	if (at.getTime() - now.getTime() < 6 * 86_400_000) return `${at.toLocaleDateString('en-US', { weekday: 'long' })} ${time}`;
	return at.toLocaleDateString('en-US', { month: 'short', day: 'numeric' });
}
