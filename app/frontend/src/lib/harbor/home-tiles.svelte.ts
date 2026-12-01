// The six Home tiles (redesign 3, part 1 extra "choose your own 6 tiles in
// Settings"). Chosen in Settings › Appearance and kept by Harbor, so every
// computer and phone shows the same six. An older choice saved on one device
// is brought over the first time.
import { api } from '#lib/core/api.ts';
import { TILE_DEFAULT, readTiles, type TileId } from './home.ts';

const OLD_KEY = 'harbor.home.tiles';

export const homeTiles = $state<{ ids: TileId[]; loaded: boolean }>({ ids: TILE_DEFAULT, loaded: false });

function oldChoice(): TileId[] | null {
	try {
		const v = localStorage.getItem(OLD_KEY);
		if (!v) return null;
		const ids = readTiles(JSON.parse(v));
		return ids === TILE_DEFAULT ? null : ids;
	} catch {
		return null;
	}
}

/** loadTiles reads the six from Harbor. */
export async function loadTiles(): Promise<TileId[]> {
	try {
		const r = await api.get<{ tiles: string[] | null }>('/harbor/home/tiles');
		let ids = r.tiles?.length ? readTiles(r.tiles) : TILE_DEFAULT;
		const old = !r.tiles?.length ? oldChoice() : null;
		if (old) {
			ids = old;
			void saveTiles(old).catch(() => {});
		}
		homeTiles.ids = ids;
	} catch {
		homeTiles.ids = oldChoice() ?? TILE_DEFAULT;
	}
	homeTiles.loaded = true;
	return homeTiles.ids;
}

/** saveTiles keeps a new six (an empty list means the usual six). */
export async function saveTiles(ids: TileId[]): Promise<void> {
	await api.put('/harbor/home/tiles', { tiles: ids });
	homeTiles.ids = ids.length === 6 ? ids : TILE_DEFAULT;
	try {
		localStorage.removeItem(OLD_KEY);
	} catch {
		// Private windows.
	}
}
