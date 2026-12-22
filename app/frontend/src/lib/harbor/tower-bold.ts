// More of Tower's words (redesign part 7): the week of health dots, today's
// jobs as a timeline, the plain Settings groups and "What changed lately". Plain logic only, so it is
// testable without a page. Design: harbor-10 screen 7 and harbor-11 ideas
// speedgraph, jobline, uptime and changes.
import type { EventRecord } from '#lib/core/types.ts';
import type { IconName } from '#lib/ui/Icon.svelte';
import type { ScheduleRow } from '#lib/health/index.ts';
import type { Tone } from './tower.ts';

// ---------- A week of health dots ----------

export interface Week {
	/** The last 7 days, oldest first ("2026-11-22"). */
	days: string[];
	/** Each status row's worst tone per day; "" when nothing was noted that day. */
	keys: Record<string, string[]>;
}

export type Dot = Tone | 'none';

const RANK: Record<string, number> = { idle: 1, ok: 2, wait: 3, fail: 4 };

/** weekDots is one dot per day for a tile: the worst of its rows that day. Today uses the live tone. */
export function weekDots(keys: string[], week: Week | null, today: Tone): Dot[] {
	const n = week?.days.length || 7;
	const out: Dot[] = [];
	for (let i = 0; i < n; i++) {
		let worst = '';
		for (const k of keys) {
			const t = week?.keys[k]?.[i] ?? '';
			if ((RANK[t] ?? 0) > (RANK[worst] ?? 0)) worst = t;
		}
		out.push((worst || 'none') as Dot);
	}
	out[n - 1] = today;
	return out;
}

/** "Mon", "Tue" for a day's dot. */
export function dayName(day: string): string {
	const d = new Date(`${day}T12:00:00`);
	return Number.isNaN(d.getTime()) ? '' : d.toLocaleDateString('en-US', { weekday: 'short' });
}

/** The line under a tile's dots: "Fine all week", "Trouble on 2 days". */
export function weekWords(dots: Dot[]): string {
	const seen = dots.filter((d) => d !== 'none');
	if (seen.length <= 1) return 'Started keeping track today';
	const bad = dots.filter((d) => d === 'fail' || d === 'wait').length;
	if (!bad) return seen.length === dots.length ? 'Fine all week' : `Fine for ${seen.length} days`;
	return bad === 1 ? 'Trouble on 1 day' : `Trouble on ${bad} days`;
}

// ---------- Today's jobs as a timeline ----------

export interface DayPoint {
	kind: string;
	name: string;
	/** 0 at midnight, 1 at the next midnight. */
	x: number;
	at: number;
	/** done: already ran today; next: still to come; fail: ran today and failed; now: running. */
	state: 'done' | 'next' | 'fail' | 'now';
	time: string;
}

export interface DayLine {
	points: DayPoint[];
	/** Where "Now" sits, 0 to 1. */
	now: number;
	/** Jobs that run more often than every hour: shown as a list, not dots. */
	often: { kind: string; name: string; every: string; state: 'ok' | 'fail' | 'now' }[];
}

const real = (s?: string | null) => (s && !s.startsWith('0001-') ? Date.parse(s) : NaN);

/** "2 AM", "6:30 PM". */
export function clock(ms: number): string {
	const d = new Date(ms);
	const h = d.getHours();
	const m = d.getMinutes();
	return `${h % 12 || 12}${m ? `:${String(m).padStart(2, '0')}` : ''} ${h < 12 ? 'AM' : 'PM'}`;
}

/** "every 5 minutes", "every 2 hours", "every day". */
export function everyWords(sec: number): string {
	if (sec < 3600) {
		const m = Math.max(1, Math.round(sec / 60));
		return m === 1 ? 'every minute' : `every ${m} minutes`;
	}
	if (sec < 86400) {
		const h = Math.round(sec / 3600);
		return h === 1 ? 'every hour' : `every ${h} hours`;
	}
	const d = Math.round(sec / 86400);
	return d === 1 ? 'every day' : `every ${d} days`;
}

/** At most this many future runs of one job are drawn (a job every hour would cover the line). */
const MAX_AHEAD = 4;

/**
 * dayLine lays today's jobs along one line from midnight to midnight: what
 * already ran (its last run, if today), what is running, and what runs next
 * before midnight. Jobs that run more often than every hour would cover the
 * line, so they are listed under it instead.
 */
export function dayLine(schedules: ScheduleRow[], now: number): DayLine {
	const d = new Date(now);
	const start = new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
	const end = start + 86400e3;
	const x = (ms: number) => (ms - start) / (end - start);
	const points: DayPoint[] = [];
	const often: DayLine['often'] = [];
	for (const s of schedules) {
		const off = !s.enabled || s.state === 'off' || s.state === 'part_off' || s.state === 'safe_mode';
		if (off) continue;
		const running = s.state === 'running' || s.state === 'queued';
		const failed = s.last_job === 'failed';
		if (s.every_s > 0 && s.every_s < 3600) {
			often.push({ kind: s.kind, name: s.label, every: everyWords(s.every_s), state: running ? 'now' : failed ? 'fail' : 'ok' });
			continue;
		}
		const last = real(s.last_job_ended || s.last_run);
		if (running) points.push({ kind: s.kind, name: s.label, x: x(now), at: now, state: 'now', time: 'Now' });
		else if (!Number.isNaN(last) && last >= start && last <= now) points.push({ kind: s.kind, name: s.label, x: x(last), at: last, state: failed ? 'fail' : 'done', time: clock(last) });
		let next = real(s.next_run);
		for (let k = 0; k < MAX_AHEAD && !Number.isNaN(next) && next < end; k++) {
			if (next > now) points.push({ kind: s.kind, name: s.label, x: x(next), at: next, state: 'next', time: clock(next) });
			if (!(s.every_s > 0)) break;
			next += s.every_s * 1000;
		}
	}
	points.sort((a, b) => a.at - b.at || a.name.localeCompare(b.name));
	often.sort((a, b) => a.name.localeCompare(b.name));
	return { points, now: x(now), often };
}

/**
 * labelRows says where each dot's name goes on the timeline: above the line,
 * below it, or nowhere (too close to both neighbours; the dot keeps its
 * tooltip). gap is the room one label needs, as a share of the line.
 */
export function labelRows(xs: number[], gap = 0.11): ('up' | 'down' | 'none')[] {
	let up = -Infinity;
	let down = -Infinity;
	return xs.map((x) => {
		if (x - up >= gap) return (up = x), 'up';
		if (x - down >= gap) return (down = x), 'down';
		return 'none';
	});
}

/** The very next job to run, for the line above the timeline. */
export function nextUp(line: DayLine): DayPoint | null {
	return line.points.find((p) => p.state === 'next') ?? null;
}

// ---------- Settings: a search box and six plain groups ----------

export type GroupColour = 'pink' | 'violet' | 'sky' | 'aqua' | 'mint' | 'amber';

export interface SettingsGroup {
	id: string;
	label: string;
	line: string;
	colour: GroupColour;
	icon: IconName;
	/** Settings pages in this group, in this order. */
	pages: string[];
}

export const SETTINGS_GROUPS: SettingsGroup[] = [
	{ id: 'library', label: 'Library', line: 'Folders, file names and what Harbor handles', colour: 'pink', icon: 'folder', pages: ['/settings/library-folders', '/settings/naming', '/settings/title-defaults', '/settings/music', '/settings/parts', '/settings/move'] },
	{ id: 'quality', label: 'Quality', line: 'Which copies to get, and subtitles', colour: 'amber', icon: 'sliders', pages: ['/settings/pick-rules', '/settings/subtitles'] },
	{ id: 'finding', label: 'Finding', line: 'Search sites, lists and movie and show info', colour: 'violet', icon: 'search', pages: ['/settings/sources', '/settings/search', '/settings/outside-lists', '/settings/tmdb'] },
	{ id: 'downloading', label: 'Downloading', line: 'Download apps and when jobs run', colour: 'sky', icon: 'download', pages: ['/settings/downloaders', '/settings/schedules'] },
	{ id: 'people', label: 'People', line: 'Who comes in, what they can ask for, alerts', colour: 'aqua', icon: 'people', pages: ['/settings/users', '/settings/requests', '/settings/alerts', '/settings/sign-in'] },
	{ id: 'connections', label: 'Connections', line: 'Jellyfin, game servers and other apps', colour: 'mint', icon: 'plug', pages: ['/settings/connections', '/settings/media-servers', '/settings/remote-access', '/settings/api', '/settings/ai'] },
	{ id: 'harbor', label: 'Harbor itself', line: 'Backups, logs, look and what changed', colour: 'amber', icon: 'settings', pages: ['/settings/changes', '/settings/backups', '/settings/health', '/settings/logs', '/settings/appearance', '/settings/this-app', '/settings/danger'] }
];

/** What each page was called in Sonarr, Radarr, Lidarr, Prowlarr, Bazarr, Seerr and the rest, so old names are easy to find. */
export const WAS_NAMES: Record<string, string> = {
	'/settings/library-folders': 'Root folders',
	'/settings/naming': 'Media Management naming',
	'/settings/title-defaults': 'Monitoring and series types',
	'/settings/music': 'Lidarr metadata profiles',
	'/settings/parts': 'Movies, shows, anime, music, manga',
	'/settings/move': 'Import from the old apps',
	'/settings/pick-rules': 'Quality profiles and custom formats',
	'/settings/subtitles': 'Bazarr languages and providers',
	'/settings/sources': 'Prowlarr indexers',
	'/settings/search': 'Indexer and search options',
	'/settings/outside-lists': 'Import lists',
	'/settings/tmdb': 'TMDB and TheTVDB',
	'/settings/downloaders': 'Download clients',
	'/settings/schedules': 'System tasks',
	'/settings/users': 'Seerr users',
	'/settings/requests': 'Seerr request rules',
	'/settings/alerts': 'Connect and notifications',
	'/settings/sign-in': 'Security',
	'/settings/connections': 'Download clients, Media server, Connect',
	'/settings/media-servers': 'Media server',
	'/settings/remote-access': 'Network',
	'/settings/api': 'API keys and plugins',
	'/settings/backups': 'Backup',
	'/settings/health': 'System status',
	'/settings/logs': 'Log files',
	'/settings/appearance': 'UI',
	'/settings/this-app': 'About'
};

/** "was Prowlarr indexers", or "" for a page that is new in Harbor. */
export function wasName(href: string): string {
	const w = WAS_NAMES[href];
	return w ? `was ${w}` : '';
}

/**
 * settingsGroups puts the pages a person may open into the seven groups. A page
 * no group names lands in Harbor itself, so nothing is ever lost; My account stays
 * in the account menu. Empty groups are left out.
 */
export function settingsGroups<S extends { href: string }>(sections: S[], groups: SettingsGroup[] = SETTINGS_GROUPS): { group: SettingsGroup; items: S[] }[] {
	const placed = new Set(groups.flatMap((g) => g.pages));
	const out = groups.map((group) => ({
		group,
		items: group.pages.map((h) => sections.find((s) => s.href === h)).filter((s): s is S => !!s)
	}));
	const lost = sections.filter((s) => !placed.has(s.href) && s.href !== '/settings/account');
	if (lost.length) out[out.length - 1].items.push(...lost);
	return out.filter((g) => g.items.length);
}

// ---------- What changed lately ----------

export const CHANGE_KINDS = 'settings_changed,setting_changed,secrets_imported';

const AREAS: Record<string, string> = {
	'pick-rules': 'pick rule',
	'library-folders': 'Library folder',
	downloaders: 'downloader',
	sources: 'search site',
	'outside-lists': 'outside list',
	'own-traits': 'trait',
	'sign-in': 'sign-in'
};

/** changeLine says one settings change in plain words: "Ben turned off search site 1337x". */
export function changeLine(e: Pick<EventRecord, 'Kind' | 'Summary' | 'Data' | 'actor_name'>): string {
	const who = e.actor_name || 'Harbor';
	const data = (e.Data ?? {}) as Record<string, unknown>;
	const area = typeof data.area === 'string' ? data.area : '';
	const action = typeof data.action === 'string' ? data.action : '';
	const name = typeof data.name === 'string' ? data.name : '';
	if (e.Kind === 'secrets_imported') return `${who} brought in keys from the old apps`;
	if (e.Kind === 'settings_changed' && action) {
		const one = AREAS[area];
		if (one && name) return `${who} ${action === 'deleted' ? 'removed' : action} ${one} “${name}”`;
		if (area === 'sign-in') return `${who} changed the sign-in settings`;
		const what = typeof data.what === 'string' ? data.what : area.replace(/-/g, ' ');
		return `${who} ${action} the ${what} settings`;
	}
	return e.Summary || 'A setting changed';
}

/** "Today 10:12 AM", "Yesterday 4:08 AM", "Mon 9 PM", "Nov 2". */
export function whenWords(iso: string, now: number): string {
	const at = Date.parse(iso);
	if (Number.isNaN(at)) return '';
	const d = new Date(at);
	const today = new Date(now);
	const startOf = (x: Date) => new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime();
	const days = Math.round((startOf(today) - startOf(d)) / 86400e3);
	if (days <= 0) return `Today ${clock(at)}`;
	if (days === 1) return `Yesterday ${clock(at)}`;
	if (days < 7) return `${d.toLocaleDateString('en-US', { weekday: 'short' })} ${clock(at)}`;
	return d.toLocaleDateString('en-US', { month: 'short', day: 'numeric' });
}
