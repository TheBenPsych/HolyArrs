// Harbor's "you can still undo this" bar (redesign 4, R4, picked by Ben
// 2026-12-21). A choice shows at once, but it is only sent when the bar runs
// out, so Undo costs nothing. One bar at a time: a new choice sends the one
// before it. Leaving the page, hiding the tab or closing it sends it too, so
// a choice is never lost.

export interface Said {
	id: number;
	text: string;
	/** Puts everything back as it was. Nothing was sent yet. */
	undo?: () => void;
	/** Sends the choice. reason: what was typed under "Say why". */
	commit?: (reason: string) => void;
	/** Offers "Say why" (turning a request down). */
	why?: boolean;
}

export const SAY_MS = 6000;

export const saying = $state<{ now: Said | null; held: boolean }>({ now: null, held: false });

let next = 1;
let left = 0;
let from = 0;
let timer: ReturnType<typeof setTimeout> | undefined;

function run() {
	clearTimeout(timer);
	from = Date.now();
	timer = setTimeout(() => finishSaying(), left);
}

/** Shows a choice with Undo. It is sent when the time runs out. */
export function say(s: Omit<Said, 'id'>): void {
	finishSaying();
	saying.now = { ...s, id: next++ };
	saying.held = false;
	left = SAY_MS;
	run();
}

/** Sends the choice now (time ran out, another choice came, or the page is going away). */
export function finishSaying(reason = ''): void {
	const s = saying.now;
	clearTimeout(timer);
	saying.now = null;
	s?.commit?.(reason);
}

export function undoSaying(): void {
	const s = saying.now;
	clearTimeout(timer);
	saying.now = null;
	s?.undo?.();
}

/** The pointer or the keyboard is on the bar, or a reason is being typed: the time stands still. */
export function holdSaying(on: boolean): void {
	if (!saying.now || saying.held === on) return;
	saying.held = on;
	if (on) {
		clearTimeout(timer);
		left = Math.max(1500, left - (Date.now() - from));
	} else run();
}
