// Harbor's page for one manga (redesign 4, batch 5): where it stands in one
// sentence, and its chapters in blocks of a hundred so a long series stays
// readable. Pure functions; the words for the shelf itself are in manga.ts.
import type { GridCell, MangaGrid } from './media.ts';

const n = (x: number) => x.toLocaleString('en-US');
const count = (x: number, one: string) => `${n(x)} ${x === 1 ? one : `${one}s`}`;
const list = (xs: string[]) => (xs.length < 2 ? (xs[0] ?? '') : `${xs.slice(0, -1).join(', ')} and ${xs.at(-1)}`);

/** Where a series stands, in one sentence. */
export function mangaSay(g: MangaGrid): { sentence: string; tone: 'landed' | 'need' | 'quiet' } {
	const here = g.chapters.length;
	if (!here && g.volumes) return { tone: 'landed', sentence: `${count(g.volumes, 'volume')} ${g.volumes === 1 ? 'is' : 'are'} on Glowfin.` };
	if (!here) return { tone: 'quiet', sentence: 'No chapters here yet.' };
	const of = Math.max(g.total ?? 0, here + g.missing.length);
	if (of > here) return { tone: 'need', sentence: `${n(here)} of ${n(of)} chapters are on Glowfin${g.missing.length ? `, ${n(g.missing.length)} missing` : ''}.` };
	return { tone: 'landed', sentence: here === 1 ? 'Its one chapter is on Glowfin.' : `All ${n(here)} chapters are on Glowfin.` };
}

/** How full the cover is: all colour, or as far as the chapters are here. */
export function mangaTide(g: MangaGrid): { p: number | null; dim: boolean; still: boolean } {
	const here = g.chapters.length;
	if (!here) return { p: null, dim: !g.volumes, still: true };
	const of = Math.max(g.total ?? 0, here + g.missing.length);
	return { p: of > here ? here / of : null, dim: of > here, still: true };
}

/** "42 chapters came from MANGA Plus, because MangaDex did not have them." or "". */
export function fillLine(g: MangaGrid): string {
	const main = g.sources.find((s) => s.main)?.source;
	const others = g.sources.filter((s) => !s.main);
	if (!main || !others.length) return '';
	const x = others.reduce((a, s) => a + s.chapters, 0);
	return `${count(x, 'chapter')} came from ${list(others.map((s) => s.source))}, because ${main} did not have ${x === 1 ? 'it' : 'them'}.`;
}

/** "New chapters come out usually Fridays, the next about December 26." or "". */
export function nextLine(g: MangaGrid): string {
	if (!g.usual) return '';
	const day = g.next ? new Date(`${g.next}T12:00:00`).toLocaleDateString('en-US', { month: 'long', day: 'numeric' }) : '';
	const usual = /^usually /.test(g.usual) ? `usually come out on ${g.usual.slice(8)}` : /day/i.test(g.usual) ? `come out on ${g.usual}` : `come out ${g.usual}`;
	return `New chapters ${usual}${day ? `, the next about ${day}` : ''}.`;
}

export interface Block { id: number; label: string; cells: GridCell[]; missing: number; fresh: boolean; reading: boolean }

const SIZE = 100;

/** The chapters in blocks of a hundred; a series of 120 or fewer stays whole. */
export function blocks(cells: GridCell[]): Block[] {
	const make = (id: number, label: string, cs: GridCell[]): Block => ({ id, label, cells: cs, missing: cs.filter((c) => c.kind === 'missing').length, fresh: cs.some((c) => c.isNew), reading: cs.some((c) => c.reading) });
	if (!cells.length) return [];
	if (cells.length <= 120) return [make(0, 'All', cells)];
	const by = new Map<number, GridCell[]>();
	for (const c of cells) {
		const b = Math.max(0, Math.floor((Math.ceil(c.number) - 1) / SIZE));
		const at = by.get(b);
		if (at) at.push(c);
		else by.set(b, [c]);
	}
	const last = cells[cells.length - 1].number;
	return [...by].sort((a, b) => a[0] - b[0]).map(([b, cs]) => make(b, `${n(b * SIZE + 1)} to ${n(Math.max(b * SIZE + 1, Math.min((b + 1) * SIZE, Math.ceil(last))))}`, cs));
}

/** The block to open first: where you are reading, else the newest. */
export const firstBlock = (bs: Block[]): number => (bs.find((b) => b.reading) ?? bs[bs.length - 1])?.id ?? 0;
