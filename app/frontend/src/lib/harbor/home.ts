// Harbor's Home (redesign 3, part 1; Ben approved batch 2 on 2026-11-30):
// the Tower line (problems only, worst first, 3 lines then "+N more"), six
// Tower tiles that turn amber or red by themselves, the greeting, This week,
// and the Monday Tower report. Plain logic only, so it is testable.
import type { CalendarEntry } from '#lib/core/types.ts';
import type { TowerAlert, TowerAnswer } from './tower-now.svelte.ts';
import { sameDay } from './board.ts';

// ---------- The Tower line ----------

export const ALERT_LINES = 3;

/** Amber alerts can be hidden for a day: key -> hidden until (ms). */
export type Hidden = Record<string, number>;

/** alertsShown drops amber alerts hidden for a day (red ones never hide). */
export function alertsShown(alerts: TowerAlert[], hidden: Hidden, now: number): TowerAlert[] {
	return alerts.filter((a) => a.level === 'red' || !(hidden[a.key] > now));
}

/** towerWords is the line next to "TOWER": all fine, 1 problem, or N things need a look. */
export function towerWords(shown: TowerAlert[], upSince: string | null, now: Date): { tone: 'ok' | 'bad'; text: string } {
	if (shown.length === 0) {
		const up = Date.parse(upSince ?? '');
		if (!up) return { tone: 'ok', text: 'All fine' };
		const days = Math.floor((now.getTime() - up) / 86_400_000);
		return { tone: 'ok', text: `All fine · on for ${days < 1 ? 'less than a day' : days === 1 ? '1 day' : `${days} days`}` };
	}
	return { tone: 'bad', text: shown.length === 1 ? '1 problem' : `${shown.length} things need a look` };
}

/** dropHidden forgets day-hides that ran out, so the store stays small. */
export function dropHidden(hidden: Hidden, now: number): Hidden {
	const out: Hidden = {};
	for (const [k, v] of Object.entries(hidden)) if (v > now) out[k] = v;
	return out;
}

// ---------- The tiles ----------

export type TileId = 'cpu' | 'arc' | 'memory' | 'watching' | 'space' | 'power' | 'busy' | 'speed' | 'coming' | 'waiting';

export const TILE_DEFAULT: TileId[] = ['cpu', 'arc', 'memory', 'watching', 'space', 'power'];

export const TILE_NAMES: Record<TileId, string> = {
	cpu: 'Processor',
	arc: 'Arc graphics',
	memory: 'Memory',
	watching: 'Watching now',
	space: 'Space',
	power: 'Power',
	busy: 'Processor busy',
	speed: 'Download speed',
	coming: 'Coming in',
	waiting: 'Requests waiting'
};

export const TILE_ICONS: Record<TileId, string> = {
	cpu: 'gauge', arc: 'sparkle', memory: 'grid', watching: 'play', space: 'folder', power: 'plug',
	busy: 'gauge', speed: 'download', coming: 'download', waiting: 'requests'
};

export interface TileFacts {
	tower: TowerAnswer | null;
	watching: number | null;
	freeBytes: number | null;
	speedBps: number | null;
	coming: number | null;
	waiting: number | null;
}

export interface Tile {
	id: TileId;
	label: string;
	icon: string;
	value: string;
	tone: 'ok' | 'amber' | 'red' | 'live';
}

const dash = '–';

export function spaceShort(bytes: number): string {
	const units = ['B', 'KB', 'MB', 'GB', 'TB', 'PB'];
	let v = bytes;
	let i = 0;
	while (v >= 1000 && i < units.length - 1) {
		v /= 1000;
		i++;
	}
	return `${v >= 100 || i === 0 ? Math.round(v) : v.toFixed(1)} ${units[i]}`;
}

/** tileOf says one tile's value and colour. The levels match Harbor's alert rules. */
export function tileOf(id: TileId, f: TileFacts): Tile {
	const t = f.tower?.tiles;
	const base = { id, label: TILE_NAMES[id], icon: TILE_ICONS[id] };
	switch (id) {
		case 'cpu': {
			const c = t?.cpu_temp;
			if (c == null) return { ...base, value: t?.cpu_busy != null ? `${t.cpu_busy}% busy` : dash, tone: 'ok' };
			return { ...base, value: `${c}°C`, tone: c >= 85 ? 'red' : c >= 80 ? 'amber' : 'ok' };
		}
		case 'arc': {
			const a = t?.arc_temp;
			const jobs = t?.arc_jobs ? ` · ${t.arc_jobs} ${t.arc_jobs === 1 ? 'job' : 'jobs'}` : '';
			if (a == null) return { ...base, value: dash, tone: 'ok' };
			return { ...base, value: `${a}°C${jobs}`, tone: a >= 90 ? 'red' : a >= 85 ? 'amber' : 'ok' };
		}
		case 'memory': {
			if (t?.mem_used_gb == null || !t.mem_all_gb) return { ...base, value: dash, tone: 'ok' };
			const p = (t.mem_used_gb / t.mem_all_gb) * 100;
			return { ...base, value: `${t.mem_used_gb} of ${t.mem_all_gb} GB`, tone: p >= 95 ? 'red' : p >= 90 ? 'amber' : 'ok' };
		}
		case 'watching':
			return { ...base, value: f.watching == null ? dash : f.watching === 1 ? '1 person' : `${f.watching} people`, tone: 'live' };
		case 'space':
			return { ...base, value: f.freeBytes == null ? dash : `${spaceShort(f.freeBytes)} free`, tone: f.freeBytes != null && f.freeBytes < 100e9 ? 'red' : f.freeBytes != null && f.freeBytes < 500e9 ? 'amber' : 'ok' };
		case 'power':
			if (!t?.power) return { ...base, value: dash, tone: 'ok' };
			return t.power === 'mains' ? { ...base, value: 'On mains', tone: 'ok' } : { ...base, value: 'On battery', tone: 'red' };
		case 'busy':
			return { ...base, value: t?.cpu_busy == null ? dash : `${t.cpu_busy}%`, tone: 'ok' };
		case 'speed':
			return { ...base, value: f.speedBps == null ? dash : f.speedBps ? `${spaceShort(f.speedBps)}/s` : 'Resting', tone: 'live' };
		case 'coming':
			return { ...base, value: f.coming == null ? dash : String(f.coming), tone: 'live' };
		case 'waiting':
			return { ...base, value: f.waiting == null ? dash : String(f.waiting), tone: f.waiting ? 'amber' : 'ok' };
	}
}

/** readTiles keeps a saved choice of six known, different tiles; anything else is the default. */
export function readTiles(raw: unknown): TileId[] {
	if (!Array.isArray(raw)) return TILE_DEFAULT;
	const ok = [...new Set(raw.filter((x): x is TileId => typeof x === 'string' && x in TILE_NAMES))];
	return ok.length === 6 ? ok : TILE_DEFAULT;
}

// ---------- This week ----------

export interface WeekRow {
	key: string;
	day: string;
	name: string;
	what: string;
	href: string;
}

/** weekRows is what comes out in the next 7 days, one row per title per day, soonest first. */
export function weekRows(calendar: CalendarEntry[], now: Date, max = 4): WeekRow[] {
	const start = new Date(now);
	start.setHours(0, 0, 0, 0);
	const end = start.getTime() + 7 * 86_400_000;
	const seen = new Set<string>();
	const rows: (WeekRow & { at: number })[] = [];
	for (const e of [...calendar].sort((a, b) => Date.parse(a.date) - Date.parse(b.date))) {
		const at = new Date(e.date);
		if (Number.isNaN(at.getTime()) || at.getTime() < start.getTime() || at.getTime() >= end) continue;
		if (e.state === 'in_library') continue;
		const dayKey = `${e.title_id}-${at.toDateString()}`;
		if (seen.has(dayKey)) continue;
		seen.add(dayKey);
		const what =
			e.kind === 'episode' ? (e.season != null && e.episode != null ? `S${e.season} E${e.episode}` : 'New episode')
			: e.kind === 'album' ? (e.album ?? 'New album')
			: e.kind === 'cinema' ? 'In cinemas'
			: 'Movie';
		const day = sameDay(at, now) ? 'Today' : at.toLocaleDateString('en-US', { weekday: 'short' });
		rows.push({ key: dayKey, day, name: e.name, what, href: `/library/${e.title_id}`, at: at.getTime() });
	}
	return rows.slice(0, max).map(({ at: _at, ...r }) => r);
}

// ---------- The Monday Tower report ----------

/** weekKey names the week a Monday report belongs to ("2026-11-30"). */
export function mondayKey(now: Date): string | null {
	if (now.getDay() !== 1) return null;
	return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`;
}

/** "Done by about 6:15 PM" for the Coming in card, from the longest time left. */
export function doneBy(secondsLeft: number[], now: Date): string {
	const s = Math.max(0, ...secondsLeft.filter((x) => x > 0));
	if (!s) return '';
	const at = new Date(now.getTime() + s * 1000);
	const time = at.toLocaleTimeString('en-US', { hour: 'numeric', minute: '2-digit' });
	return sameDay(at, now) ? `all done by about ${time}` : `all done by ${at.toLocaleDateString('en-US', { weekday: 'long' })} ${time}`;
}
