// Harbor Issues (Ben said yes 2026-12-17, piece I4): each Harbor page in a
// browser tells Tower, at most once a minute, how fast it showed, how often
// it asked Tower for things, and at once when it froze for more than 2
// seconds or asked for the same thing 30 times in a minute. On 2026-12-17
// Explore froze Firefox and only a Firefox recording could show why.
//
// The report goes with a plain fetch (not the API client), so it never
// clears the client's kept answers and never counts as an ask itself.
import { api, askWatch } from '#lib/core/api.ts';
import { to } from '#lib/core/paths.ts';
import { everyWhileVisible } from './while-visible.ts';

/** How late the clock may be before the page counts as frozen. */
export const FREEZE_MS = 2000;
/** The same ask this many times in one minute is a loop (matches Tower's LoopAt). */
export const LOOP_AT = 30;
const TICK = 500;
const SETTLE = 600;

export interface Tally {
	page: string;
	name: string;
	opens: number;
	load_ms: number;
	asks: number;
	freezes: number;
	freeze_ms: number;
	loop_route: string;
	loop_count: number;
	browser: string;
}

const PLAIN: Record<string, string> = {
	'/': 'Home', '/discover': 'Discover', '/explore': 'Explore', '/popular': 'Popular', '/search': 'Search', '/requests': 'Requests',
	'/board': 'Board', '/calendar': 'Calendar', '/books': 'Books', '/subtitles': 'Subtitles', '/downloads': 'Downloads',
	'/downloads/history': 'History', '/tower': 'Tower', '/music': 'Music', '/following': 'Following', '/people': 'People', '/health': 'Status'
};
const KINDS: Record<string, string> = { movie: 'Movies', show: 'Shows', anime: 'Anime', artist: 'Music', manga: 'Manga' };

/** The page's key (path plus the one query word that picks a tab) and its plain name. */
export function pageOf(path: string, search: Pick<URLSearchParams, 'get'>): { page: string; name: string } {
	const p = (path.replace(/\/+$/, '') || '/').replace(/\/\d+(?=\/|$)/g, '/id');
	const pick = (['tab', 'show', 'kind'] as const).find((k) => search.get(k));
	const page = pick ? `${p}?${pick}=${encodeURIComponent(search.get(pick) ?? '')}` : p;
	let name = PLAIN[p];
	if (p === '/library') name = search.get('show') === 'missing' ? 'Missing' : (KINDS[search.get('kind') ?? 'movie'] ?? 'Library');
	else if (p.startsWith('/library/') || p.startsWith('/title')) name = 'Title page';
	else if (p.startsWith('/settings')) name = 'Settings';
	else if (!name) name = (p.split('/')[1] ?? 'Page').replace(/^./, (c) => c.toUpperCase());
	const tab = search.get('tab');
	if (p === '/tower' && tab) name = `Tower › ${tab.charAt(0).toUpperCase()}${tab.slice(1)}`;
	return { page, name };
}

/** A short browser name, like "Firefox 134" or "Chrome 131 on a phone". */
export function browserOf(ua: string): string {
	const m = /(Firefox|Edg|OPR|Chrome|Version)\/(\d+)/.exec(ua);
	let b = m ? ({ Edg: 'Edge', OPR: 'Opera', Version: 'Safari' } as Record<string, string>)[m[1]] ?? m[1] : 'Browser';
	if (m) b += ` ${m[2]}`;
	if (/Mobi|Android|iPhone|iPad/.test(ua)) b += ' on a phone';
	return b;
}

/** The ask that came most often in one minute, or null when none reached LOOP_AT. */
export function loopOf(counts: Map<string, number>): { route: string; count: number } | null {
	let best: { route: string; count: number } | null = null;
	for (const [route, count] of counts) if (count >= LOOP_AT && (!best || count > best.count)) best = { route, count };
	return best;
}

let started = false;
let here = { page: '/', name: 'Home' };
let tallies = new Map<string, Tally>();
let minute = new Map<string, number>();
let minuteAt = 0;
let loopToldAt = 0;
let visitAt = 0;
let lastAsk = 0;
let visitAsks = 0;
let browser = '';

function tally(): Tally {
	let t = tallies.get(here.page);
	if (!t) {
		t = { ...here, opens: 0, load_ms: 0, asks: 0, freezes: 0, freeze_ms: 0, loop_route: '', loop_count: 0, browser };
		tallies.set(here.page, t);
	}
	return t;
}

function send(soon = false) {
	const csrf = api.csrf();
	if (!csrf || !tallies.size) return;
	const all = [...tallies.values()];
	tallies = new Map();
	for (const t of all) {
		if (!t.opens && !t.asks && !t.freezes && !t.loop_count) continue;
		void fetch(to('/api/v1/harbor/issues/page'), {
			method: 'POST', credentials: 'same-origin', keepalive: !soon,
			headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrf },
			body: JSON.stringify(t)
		}).catch(() => {});
	}
}

function seen(path: string) {
	const now = Date.now();
	if (now - minuteAt >= 60_000) {
		minute = new Map();
		minuteAt = now;
	}
	const route = path.replace(/([?&])fresh=\d+/, '$1').replace(/[?&]$/, '');
	minute.set(route, (minute.get(route) ?? 0) + 1);
	tally().asks++;
	visitAsks++;
	lastAsk = now;
	const loop = loopOf(minute);
	if (loop && now - loopToldAt > 60_000) {
		loopToldAt = now;
		const t = tally();
		t.loop_route = loop.route;
		t.loop_count = loop.count;
		// Later in the same minute the count is sent again with the rest.
		setTimeout(() => {
			const t2 = tally();
			t2.loop_count = Math.max(t2.loop_count, minute.get(loop.route) ?? 0);
			t2.loop_route = loop.route;
			send(true);
		}, 5000);
	}
}

/** A new page (or tab) is showing. */
export function watchVisit(path: string, search: Pick<URLSearchParams, 'get'>) {
	here = pageOf(path, search);
	visitAt = Date.now();
	visitAsks = 0;
	lastAsk = visitAt;
}

/** Starts the watch once, for the life of the tab. */
export function startWatchdog() {
	if (started || typeof window === 'undefined') return;
	started = true;
	browser = browserOf(navigator.userAgent);
	askWatch.seen = seen;
	let last = performance.now();
	let shown = document.visibilityState === 'visible';
	document.addEventListener('visibilitychange', () => {
		shown = document.visibilityState === 'visible';
		last = performance.now();
		if (!shown) send();
	});
	setInterval(() => {
		const now = performance.now();
		const late = now - last - TICK;
		last = now;
		// A hidden tab's clock is slowed by the browser, and a sleeping computer stops it: neither is a freeze.
		if (shown && late > FREEZE_MS && late < 60_000) {
			const t = tally();
			t.freezes++;
			t.freeze_ms = Math.max(t.freeze_ms, Math.round(late));
			send(true);
		}
		// The visit has shown once nothing new was asked for a moment.
		if (visitAt && Date.now() - lastAsk > SETTLE) {
			const t = tally();
			t.opens++;
			t.load_ms += Math.min(20_000, Math.max(0, lastAsk - visitAt));
			visitAt = 0;
			void visitAsks;
		}
	}, TICK);
	// A hidden tab keeps its counts and sends them when it is hidden and when it is back.
	everyWhileVisible(60_000, () => send());
	addEventListener('pagehide', () => send());
}
