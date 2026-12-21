// Harbor's Home: the Tower lines (problems only, worst first, 3 lines then
// "+N more"), six Tower readings that turn amber or red by themselves, and the
// Monday Tower report. The row of covers and This week are in tonight.ts.
// Plain logic only, so it is testable.
import type { TowerAlert, TowerAnswer } from './tower-now.svelte.ts';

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
	/** 0 to 100 for the thin bar under it, when a full mark means something. */
	fill?: number;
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
			return { ...base, value: `${c}°C`, fill: c, tone: c >= 85 ? 'red' : c >= 80 ? 'amber' : 'ok' };
		}
		case 'arc': {
			const a = t?.arc_temp;
			const jobs = t?.arc_jobs ? `, ${t.arc_jobs} ${t.arc_jobs === 1 ? 'job' : 'jobs'}` : '';
			if (a == null) return { ...base, value: dash, tone: 'ok' };
			return { ...base, value: `${a}°C${jobs}`, fill: a, tone: a >= 90 ? 'red' : a >= 85 ? 'amber' : 'ok' };
		}
		case 'memory': {
			if (t?.mem_used_gb == null || !t.mem_all_gb) return { ...base, value: dash, tone: 'ok' };
			const p = (t.mem_used_gb / t.mem_all_gb) * 100;
			return { ...base, value: `${t.mem_used_gb} of ${t.mem_all_gb} GB`, fill: Math.round(p), tone: p >= 95 ? 'red' : p >= 90 ? 'amber' : 'ok' };
		}
		case 'watching':
			return { ...base, value: f.watching == null ? dash : f.watching === 1 ? '1 person' : `${f.watching} people`, tone: 'live' };
		case 'space':
			return { ...base, value: f.freeBytes == null ? dash : `${spaceShort(f.freeBytes)} free`, tone: f.freeBytes != null && f.freeBytes < 100e9 ? 'red' : f.freeBytes != null && f.freeBytes < 500e9 ? 'amber' : 'ok' };
		case 'power':
			if (!t?.power) return { ...base, value: dash, tone: 'ok' };
			return t.power === 'mains' ? { ...base, value: 'On mains', tone: 'ok' } : { ...base, value: 'On battery', tone: 'red' };
		case 'busy':
			return { ...base, value: t?.cpu_busy == null ? dash : `${t.cpu_busy}%`, fill: t?.cpu_busy ?? undefined, tone: 'ok' };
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

// ---------- The Monday Tower report ----------

/** weekKey names the week a Monday report belongs to ("2026-11-30"). */
export function mondayKey(now: Date): string | null {
	if (now.getDay() !== 1) return null;
	return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`;
}
