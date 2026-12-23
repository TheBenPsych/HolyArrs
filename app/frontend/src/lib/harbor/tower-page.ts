// Harbor's Tower page (redesign 3, part 5; Ben approved the Settings and
// Tower pictures on 30 Nov 2026): problems first, six tiles with their last
// day as a little line, drives, apps with Restart, Tower's jobs, the black
// box, game servers and the nightly internet check. Plain logic only.

export interface DriveView {
	name: string;
	label: string;
	kind: 'parity' | 'data' | 'cache';
	size: number;
	used_pct: number;
	free: number;
	temp: number | null;
	asleep: boolean;
	errors: number;
	tone: 'ok' | 'amber' | 'red';
	words: string;
	note?: string;
}

export interface AppView {
	name: string;
	nice: string;
	running: boolean;
	tone: 'ok' | 'grey' | 'red' | 'amber';
	words: string;
	game: boolean;
	self: boolean;
	asked?: string;
}

export interface JobView {
	key: string;
	name: string;
	line: string;
	next: string;
	tone: string;
}

export interface BoxLine {
	tone: 'ok' | 'amber' | 'red';
	title: string;
	text: string;
}

export interface Point {
	t: number;
	v: number | null;
}

export interface SpeedCheck {
	t: number;
	down_mbps: number;
	up_mbps: number;
	ping_ms: number;
	failed?: string;
}

export interface SpeedView {
	last: SpeedCheck | null;
	usual_down_mbps: number;
	usual_up_mbps: number;
	slow: boolean;
	words: string;
	recent: SpeedCheck[];
	next: string;
}

export interface TowerPage {
	linked: boolean;
	tower_file: boolean;
	unraid: string;
	up_since: string | null;
	stale?: boolean;
	drives: DriveView[];
	apps: AppView[];
	jobs: JobView[];
	box: BoxLine[];
	spark: Record<string, Point[]>;
	speed?: SpeedView;
	asks_done?: { t: number; name: string; action: string; ok: boolean }[];
}

export interface GameView {
	id: string;
	name: string;
	game: string;
	running: boolean;
	tone: 'ok' | 'grey' | 'red' | 'amber';
	words: string;
	players: number | null;
	max: number | null;
	can_stop: boolean;
}

export interface GamesAnswer {
	set_up: boolean;
	games: GameView[];
	problem?: string;
	link?: string;
}

export interface DayAnswer {
	what: string;
	span: 'day' | 'week' | 'month';
	title: string;
	unit: string;
	from: string;
	to: string;
	points: Point[];
	notes: { tone: 'ok' | 'amber' | 'red'; text: string }[];
	limit?: { v: number; words: string };
	now?: string;
	peak?: string;
	peak_at?: string;
}

/** The tile keys the Tower page knows a past for (Home's six). */
export const DAY_TILES = ['cpu', 'arc', 'memory', 'watching', 'space', 'power'] as const;
export type DayTile = (typeof DAY_TILES)[number];

export function dayTile(v: string | null | undefined): DayTile | null {
	return (DAY_TILES as readonly string[]).includes(v ?? '') ? (v as DayTile) : null;
}

/**
 * sparkPath draws points as an SVG line (and the area under it) in a w by h
 * box. Missing points are skipped; with fewer than two there is no line.
 * min and max pin the scale (else it fits the points, with a little room).
 */
export function sparkPath(points: Point[], w: number, h: number, scale?: { min?: number; max?: number }): { line: string; area: string } {
	const vals = points.map((p) => p.v).filter((v): v is number => v != null);
	if (vals.length < 2) return { line: '', area: '' };
	let lo = scale?.min ?? Math.min(...vals);
	let hi = scale?.max ?? Math.max(...vals);
	if (scale?.max != null) hi = Math.max(hi, ...vals);
	if (hi - lo < 1e-9) {
		hi = lo + 1;
		lo = lo - 1;
	}
	const pad = scale?.min != null ? 0 : (hi - lo) * 0.12;
	lo -= pad;
	hi += pad;
	const n = points.length;
	const pts: [number, number][] = [];
	points.forEach((p, i) => {
		if (p.v == null) return;
		const x = n === 1 ? 0 : (i / (n - 1)) * w;
		const y = h - ((p.v - lo) / (hi - lo)) * h;
		pts.push([Math.round(x * 10) / 10, Math.round(y * 10) / 10]);
	});
	if (pts.length < 2) return { line: '', area: '' };
	const line = pts.map(([x, y], i) => `${i ? 'L' : 'M'}${x} ${y}`).join(' ');
	const area = `${line} L${pts[pts.length - 1][0]} ${h} L${pts[0][0]} ${h} Z`;
	return { line, area };
}

/** limitY is where a limit line sits on the same scale as sparkPath (null when off the chart). */
export function limitY(points: Point[], h: number, limit: number, scale?: { min?: number; max?: number }): number | null {
	const vals = points.map((p) => p.v).filter((v): v is number => v != null);
	if (vals.length < 2) return null;
	let lo = scale?.min ?? Math.min(...vals);
	const hi = Math.max(scale?.max ?? Math.max(...vals), ...vals);
	if (scale?.min == null) lo -= (hi - lo) * 0.12;
	const top = hi + (scale?.min != null ? 0 : (hi - lo) * 0.12);
	if (limit > top || limit < lo) return null;
	return Math.round((h - ((limit - lo) / (top - lo)) * h) * 10) / 10;
}

/** The fixed scale each tile's chart uses, so a calm day looks calm. */
export function tileScale(key: string): { min?: number; max?: number } {
	switch (key) {
		case 'cpu':
			return { min: 20, max: 100 };
		case 'arc':
			return { min: 20, max: 95 };
		case 'memory':
		case 'power':
			return { min: 0, max: 100 };
		case 'watching':
			return { min: 0, max: 3 };
		default:
			return {};
	}
}

/** Labels under a chart: five evenly spaced times, the last one "Now". */
export function axisLabels(from: string, to: string, span: DayAnswer['span']): string[] {
	const a = Date.parse(from);
	const b = Date.parse(to);
	if (Number.isNaN(a) || Number.isNaN(b)) return [];
	const out: string[] = [];
	for (let i = 0; i < 5; i++) {
		const t = new Date(a + ((b - a) * i) / 4);
		if (i === 4) out.push('Now');
		else if (span === 'day') out.push(t.toLocaleTimeString('en-US', { hour: 'numeric' }));
		else if (span === 'week') out.push(t.toLocaleDateString('en-US', { weekday: 'short' }));
		else out.push(t.toLocaleDateString('en-US', { month: 'short', day: 'numeric' }));
	}
	return out;
}

/** "18 TB", "2 TB" for drive sizes (drives are sold in 1000s). */
export function driveSize(bytes: number): string {
	if (!bytes) return '';
	const tb = bytes / 1e12;
	if (tb >= 1) return `${tb >= 10 ? Math.round(tb) : Math.round(tb * 10) / 10} TB`;
	return `${Math.round(bytes / 1e9)} GB`;
}

/** The drives card's header: "8.2 TB free of 96 TB" (data drives only). */
export function drivesLine(ds: DriveView[]): string {
	const data = ds.filter((d) => d.kind === 'data');
	if (!data.length) return '';
	const size = data.reduce((s, d) => s + d.size, 0);
	const free = data.reduce((s, d) => s + d.free, 0);
	return `${driveSize(free)} free of ${driveSize(size)}`;
}

/** One app's line, with what Tower is about to do to it. */
export function appLine(a: AppView, watching: number | null): string {
	if (a.asked) return { restart: 'Restarting within a minute', start: 'Starting within a minute', stop: 'Stopping within a minute' }[a.asked] ?? a.words;
	if (a.running && a.name.toLowerCase() === 'jellyfin' && watching) return `${a.words}, ${watching} watching`;
	return a.words;
}

/** The button an app gets: Restart while it runs, Start when it does not. */
export function appButton(a: AppView): 'restart' | 'start' {
	return a.running ? 'restart' : 'start';
}

/** "Unraid 7.1, on for 6 days, 192.168.1.105" */
export function towerSubtitle(unraid: string, upSince: string | null, host: string, now: number): string {
	const parts: string[] = [];
	if (unraid) parts.push(`Unraid ${unraid}`);
	const up = Date.parse(upSince ?? '');
	if (!Number.isNaN(up)) {
		const days = Math.floor((now - up) / 86_400_000);
		parts.push(days < 1 ? 'on for less than a day' : `on for ${days} ${days === 1 ? 'day' : 'days'}`);
	}
	if (host && /^\d+\.\d+\.\d+\.\d+$/.test(host)) parts.push(host);
	return parts.join(', ');
}

/** The players line of a game server: "2 playing", "2 of 20 playing". */
export function playersLine(g: GameView): string {
	if (!g.running || g.players == null) return g.words;
	const n = g.max ? `${g.players} of ${g.max}` : String(g.players);
	return `${g.words}, ${n} playing`;
}

/** The Tower page's name: how Tower is, in one sentence. */
export function towerSay(alerts: { level: 'red' | 'amber' }[], linked: boolean): string {
	const red = alerts.filter((a) => a.level === 'red').length;
	if (red) return red === 1 ? 'Something on Tower is wrong' : `${red} things on Tower are wrong`;
	if (alerts.length) return alerts.length === 1 ? 'One thing on Tower needs you' : `${alerts.length} things on Tower need you`;
	return linked ? 'Tower is fine' : 'Tower';
}

/** What needs saying under a drive's tank; "" when its water level says it all. */
export function tankNote(d: DriveView): string {
	if (d.tone === 'red') return d.words;
	if (d.kind === 'parity') return 'Guards the others';
	if (d.tone === 'amber' || d.used_pct >= 90) return /% full$/.test(d.words) ? 'Almost full' : d.words;
	return '';
}

/** Apps in trouble first, then the ones that run, then the ones that are off. */
export function appsInOrder(apps: AppView[]): AppView[] {
	const rank = (a: AppView) => (a.tone === 'red' ? 0 : a.tone === 'amber' ? 1 : a.running ? 2 : 3);
	return [...apps].sort((a, b) => rank(a) - rank(b));
}

/** One person playing something this minute (GET /media-servers/watching). */
export type NowPlaying = { who: string; device: string; name: string; episode?: string; kind: string; percent: number; paused: boolean; title_id?: number; poster?: string };

export function watchTitle(n: number): string {
	return n ? `${n === 1 ? 'One person is' : `${n} people are`} watching` : 'Nobody is watching right now';
}

/** "S1 E7, Living room TV" and "paused". */
export function watchLine(w: NowPlaying): string {
	return [(w.episode ?? '').replace(' · ', ', '), w.device, w.paused ? 'paused' : ''].filter(Boolean).join(', ');
}

type Person = { key: string; name: string; user_name?: string; linked: boolean; movies: number; episodes: number; plays: number; last_watched_at?: string };

/** Everyone who watched something, the most first. */
export function mostWatched(people: Person[]): { key: string; name: string; line: string; plays: number; last?: string }[] {
	const n = (x: number, one: string) => (x ? `${x.toLocaleString('en-US')} ${one}${x === 1 ? '' : 's'}` : '');
	return people
		.filter((p) => p.plays > 0)
		.sort((a, b) => b.plays - a.plays)
		.map((p) => ({ key: p.key, name: (p.linked && p.user_name) || p.name, line: [n(p.movies, 'movie'), n(p.episodes, 'episode')].filter(Boolean).join(', '), plays: p.plays, last: p.last_watched_at }));
}
