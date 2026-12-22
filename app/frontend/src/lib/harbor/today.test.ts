import { describe, expect, it } from 'vitest';
import { ago } from './today.ts';
import { ask, bestMatch } from './ask-bar.ts';

const now = new Date('2026-11-20T16:10:00');

describe('little words', () => {
	it('says how long ago', () => {
		expect(ago('2026-11-20T15:58:00', now)).toBe('12 minutes ago');
	});
});

describe('Ask bar', () => {
	it('reads commands and questions', () => {
		expect(ask('pause downloads for 2 hours')).toEqual({ kind: 'pause' });
		expect(ask('resume downloads')).toEqual({ kind: 'resume' });
		expect(ask('get dune part three')).toEqual({ kind: 'get', q: 'dune part three' });
		expect(ask('Why is One Piece missing?')).toEqual({ kind: 'why', q: 'One Piece' });
		expect(ask('subtitles')).toMatchObject({ kind: 'go', href: '/settings/subtitles' });
		expect(ask('board')).toMatchObject({ kind: 'go', href: '/requests' });
	});
	it('reads the quick actions', () => {
		expect(ask('approve all')).toEqual({ kind: 'approveAll' });
		expect(ask('Approve every request')).toEqual({ kind: 'approveAll' });
		expect(ask('restart jellyfin')).toEqual({ kind: 'restart', q: 'jellyfin' });
		expect(ask('restart the qbittorrent app')).toEqual({ kind: 'restart', q: 'qbittorrent' });
		expect(ask('restart downloads')).toEqual({ kind: 'resume' });
		expect(ask('get missing for One Piece')).toEqual({ kind: 'missing', q: 'One Piece' });
		expect(ask('find missing episodes of Bluey')).toEqual({ kind: 'missing', q: 'Bluey' });
		expect(ask('get dune')).toEqual({ kind: 'get', q: 'dune' });
	});
	it('leaves plain titles to the normal search', () => {
		expect(ask('dune')).toBeNull();
		expect(ask('the getaway')).toBeNull();
		expect(ask('')).toBeNull();
	});
	it('finds the request a question is about', () => {
		const list = [{ name: 'One Piece' }, { name: 'One Punch Man' }, { name: 'Dune: Part Three' }];
		expect(bestMatch(list, 'one piece episode 12')?.name).toBe('One Piece');
		expect(bestMatch(list, 'dune part three')?.name).toBe('Dune: Part Three');
		expect(bestMatch(list, 'frieren')).toBeUndefined();
	});
});
