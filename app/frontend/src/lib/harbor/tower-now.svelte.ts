// What Tower is doing right now, for Home's Tower line and the side menu's
// Tower dot (redesign 3, part 1). One shared copy, asked of Harbor every
// minute while the app is open (people who manage the Library only).
import { api } from '#lib/core/api.ts';

export interface TowerAlert {
	key: string;
	level: 'red' | 'amber';
	kind: string;
	title: string;
	text: string;
	button?: string;
	href?: string;
	/** An API path the button posts to (Start or Restart a stopped app) instead of following href. */
	do?: string;
}

export interface TowerTiles {
	cpu_temp: number | null;
	cpu_busy: number | null;
	arc_temp: number | null;
	arc_jobs: number;
	mem_used_gb: number | null;
	mem_all_gb: number | null;
	power: 'mains' | 'battery' | null;
}

export interface TowerAnswer {
	/** Tower's own health files are shared with Harbor. */
	linked: boolean;
	up_since: string | null;
	tiles: TowerTiles;
	alerts: TowerAlert[];
	quiet: { from: number; to: number };
}

export const towerNow = $state<{ answer: TowerAnswer | null; loaded: boolean }>({ answer: null, loaded: false });

let asking: Promise<void> | null = null;

export function refreshTowerNow(): Promise<void> {
	asking ??= api
		.get<TowerAnswer>('/harbor/home/tower')
		.then((a) => {
			towerNow.answer = a;
		})
		.catch(() => {})
		.finally(() => {
			towerNow.loaded = true;
			asking = null;
		});
	return asking;
}
