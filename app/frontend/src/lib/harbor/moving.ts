// Live download news, without reading everything again (redesign 4, E12).
// Harbor hears about every running download every few seconds. Most of that
// news is only "a bit further along", so only the numbers change; anything
// else (it finished, it stopped, it is new) still asks for a fresh read.
import type { DownloadRow } from '#lib/core/types.ts';

/** One download as the live stream carries it (HolyArrs's own field names). */
interface News { ID?: unknown; State?: unknown; Progress?: unknown; Speed?: unknown; ETA?: unknown }

const num = (v: unknown): number | undefined => (typeof v === 'number' && Number.isFinite(v) ? v : undefined);

/** moveRow puts one piece of progress news into the rows, or null when the list has to be read again. */
export function moveRow(rows: DownloadRow[], data: unknown): DownloadRow[] | null {
	const n = data as News | null;
	const id = num(n?.ID);
	const progress = num(n?.Progress);
	if (!n || id === undefined || progress === undefined || progress >= 1) return null;
	const i = rows.findIndex((r) => r.id === id);
	if (i < 0 || !rows[i].state || rows[i].state !== n.State) return null;
	const out = rows.slice();
	out[i] = { ...rows[i], progress, speed: num(n.Speed) ?? 0, eta: num(n.ETA) };
	return out;
}
