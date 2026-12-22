// Harbor's music pages (redesign 4, batch 5): an artist's albums as covers that
// fill with colour as their songs arrive, and one sentence on where an artist
// or an album stands. Pure functions, so every part tells the same story.
import type { AlbumSummary } from '#lib/core/types.ts';

const plural = (n: number, one: string) => `${n.toLocaleString('en-US')} ${n === 1 ? one : `${one}s`}`;
const day = (iso: string) => new Date(iso.length > 10 ? iso : `${iso}T12:00:00`).toLocaleDateString('en-US', { month: 'long', day: 'numeric' });

type Album = Pick<AlbumSummary, 'state' | 'tracks' | 'in_library' | 'missing' | 'included' | 'not_out_yet' | 'better_wanted' | 'release_date' | 'keep_up_to_date'>;

export interface Say {
	tone: 'landed' | 'moving' | 'need' | 'bad' | 'quiet';
	sentence: string;
}

const soon = (a: Album, now: number) => (a.not_out_yet > 0 && a.in_library === 0) || a.state === 'not_out_yet' || (a.state === 'no_tracks' && !!a.release_date && Date.parse(a.release_date) > now);

/** Where an album stands, in one sentence. */
export function albumSay(a: Album, now = Date.now()): Say {
	const have = `${a.in_library} of ${plural(a.tracks, 'song')}`;
	if (!a.included) return { tone: 'quiet', sentence: a.in_library ? `${have} are on Glowfin. Harbor leaves the rest of this album out.` : 'Harbor leaves this album out.' };
	if (a.state === 'downloading') return { tone: 'moving', sentence: a.in_library ? `Coming in now. ${have} are on Glowfin.` : 'Coming in now.' };
	if (soon(a, now)) return { tone: 'quiet', sentence: a.release_date && Date.parse(a.release_date) > now ? `It comes out ${day(a.release_date)}, and comes in by itself then.` : 'Not out yet. It comes in by itself when it is.' };
	if (!a.tracks) return { tone: 'quiet', sentence: 'Harbor does not have the list of songs yet.' };
	if (a.in_library >= a.tracks) return { tone: 'landed', sentence: `All ${plural(a.tracks, 'song')} are on Glowfin.${a.better_wanted ? ' Harbor is watching for a better copy.' : ''}`.replace('All 1 song are', 'The song is') };
	if (a.state === 'failed') return { tone: 'bad', sentence: 'The last download failed. Harbor will look for another copy.' };
	const rest = a.keep_up_to_date ? '' : ' Harbor is not looking for the rest.';
	if (!a.in_library) return { tone: a.keep_up_to_date ? 'need' : 'quiet', sentence: a.keep_up_to_date ? 'Not on Glowfin yet. Harbor is looking for a good copy.' : 'Not on Glowfin, and Harbor is not looking for it.' };
	return { tone: a.keep_up_to_date ? 'need' : 'quiet', sentence: `${have} are on Glowfin${a.missing ? `, ${a.missing} missing` : ''}.${rest}` };
}

/** How an album's cover is drawn: full colour when every song is here, part of it when some are, grey when none is. */
export function albumTide(a: Album): { p: number | null; dim: boolean; still: boolean } {
	if (!a.in_library) return { p: null, dim: true, still: true };
	return a.tracks > a.in_library ? { p: a.in_library / a.tracks, dim: true, still: true } : { p: null, dim: false, still: true };
}

/** The one line under an album's cover: what needs saying, else its year. */
export function albumWords(a: Album, now = Date.now()): { text: string; tone: string } {
	const year = a.release_date?.slice(0, 4) ?? '';
	if (!a.included) return { text: year, tone: '' };
	if (a.state === 'downloading') return { text: 'Coming in', tone: 'here' };
	if (soon(a, now)) return { text: a.release_date && Date.parse(a.release_date) > now ? `Out ${new Date(a.release_date).toLocaleDateString('en-US', { month: 'short', day: 'numeric', timeZone: 'UTC' })}` : 'Not out yet', tone: '' };
	if (a.state === 'failed') return { text: 'Download failed', tone: 'bad' };
	if (a.tracks && !a.in_library && a.missing) return { text: 'Missing', tone: 'wait' };
	if (a.in_library && a.missing) return { text: `${plural(a.missing, 'song')} missing`, tone: 'wait' };
	return { text: year, tone: '' };
}
