import { describe, expect, it } from 'vitest';
import { albumSay, albumTide, albumWords } from './music.ts';

const now = Date.parse('2026-12-21T12:00:00Z');
const album = (o: Record<string, unknown> = {}) => ({ state: 'in_library', tracks: 14, in_library: 14, missing: 0, included: true, not_out_yet: 0, better_wanted: 0, release_date: '2001-03-12', keep_up_to_date: true, ...o }) as unknown as Parameters<typeof albumSay>[0];

describe('an album', () => {
	it('says where it stands', () => {
		expect(albumSay(album(), now)).toEqual({ tone: 'landed', sentence: 'All 14 songs are on Glowfin.' });
		expect(albumSay(album({ in_library: 11, missing: 3 }), now)).toEqual({ tone: 'need', sentence: '11 of 14 songs are on Glowfin, 3 missing.' });
		expect(albumSay(album({ state: 'downloading', in_library: 0 }), now).tone).toBe('moving');
		expect(albumSay(album({ included: false, in_library: 0 }), now).sentence).toBe('Angler leaves this album out.');
		expect(albumSay(album({ tracks: 1, in_library: 1 }), now).sentence).toBe('The song is on Glowfin.');
	});
	it('fills its cover as songs arrive', () => {
		expect(albumTide(album()).dim).toBe(false);
		expect(albumTide(album({ in_library: 7 })).p).toBe(0.5);
		expect(albumTide(album({ in_library: 0 }))).toMatchObject({ p: null, dim: true });
	});
	it('says one thing under the cover, else the year', () => {
		expect(albumWords(album(), now).text).toBe('2001');
		expect(albumWords(album({ in_library: 0, missing: 14 }), now)).toEqual({ text: 'Missing', tone: 'wait' });
		expect(albumWords(album({ in_library: 13, missing: 1 }), now).text).toBe('1 song missing');
		expect(albumWords(album({ state: 'not_out_yet', in_library: 0, not_out_yet: 14, release_date: '2027-01-09' }), now).text).toBe('Out Jan 9');
	});
});
