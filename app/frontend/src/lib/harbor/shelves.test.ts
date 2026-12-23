import { describe, expect, it } from 'vitest';
import type { SeasonSummary, TitleView } from '#lib/core/types.ts';
import { hasGap, lowQuality, isAnime, seasonBlock, seasonBlocks, titleStory, biggest, readTidyTab, type Saver } from './shelves.ts';

const base = (o: Partial<TitleView>): TitleView => ({ id: 1, kind: 'movie', name: 'X', ids: null, keep_up_to_date: true, why_added: '', release_gate: '', gate_delay_days: 0, stage: 'released', gate_open: true, gate_reason: '', artwork: ['p.jpg'], versions: [], slots: [], ...o }) as TitleView;
const season = (o: Partial<SeasonSummary>): SeasonSummary => ({ number: 1, name: '', keep_up_to_date: true, episodes: 10, aired: 10, in_library: 10, missing: 0, not_out_yet: 0, better_wanted: 0, ...o });

describe('season blocks', () => {
	it('colours each season', () => {
		expect(seasonBlock(season({})).state).toBe('complete');
		expect(seasonBlock(season({ in_library: 8, missing: 2 }))).toEqual({ number: 1, state: 'gaps', label: 'Season 1: 2 episodes missing' });
		expect(seasonBlock(season({ in_library: 8, downloading: 2 })).state).toBe('coming');
		expect(seasonBlock(season({ aired: 0, in_library: 0, not_out_yet: 10 })).state).toBe('unaired');
		expect(seasonBlock(season({ in_library: 0, keep_up_to_date: false })).label).toBe('Season 1: not asked for');
	});
	it('leaves specials out', () => {
		const t = base({ kind: 'show', show: { seasons: [season({ number: 0 }), season({ number: 1 })] } as TitleView['show'] });
		expect(seasonBlocks(t).map((b) => b.number)).toEqual([1]);
	});
});

describe('title story', () => {
	it('says a movie is on Glowfin with its quality and size', () => {
		const t = base({ size_bytes: 2.8e9, slots: [{ id: 1, version: '', version_id: 1, state: 'in_library', state_label: '', file: { RelativePath: 'a', Size: 1, AddedAt: '', Quality: { resolution: 1080 } } }] });
		expect(titleStory(t)).toEqual({ tone: 'landed', sentence: 'On Glowfin.', facts: ['1080p', '2.8 GB'] });
	});
	it('counts a show’s missing episodes', () => {
		const t = base({ kind: 'show', show: { episodes: 62, not_out_yet: 0, missing: 4, in_library: 58, seasons: [] } as unknown as TitleView['show'] });
		expect(titleStory(t).sentence).toBe('58 of 62 aired episodes are on Glowfin, 4 episodes missing.');
		expect(hasGap(t)).toBe(true);
	});
});

describe('shelves', () => {
	it('lists the biggest titles, with what the shrinker could save', () => {
		const saver = { title_id: 9, name: 'Small but fat', kind: 'movie', files: 1, size: 5, could_save: 3, can_shrink: true, asked: false } satisfies Saver;
		const list = biggest([base({ id: 1, name: 'Big', size_bytes: 90 }), base({ id: 2, name: 'Mid', size_bytes: 40 }), base({ id: 3, name: 'None' })], [saver], 1);
		expect(list.map((x) => [x.name, x.saver?.could_save])).toEqual([['Big', undefined], ['Small but fat', 3]]);
	});
	it('opens Tidy up on Doubles unless the address says another list', () => {
		expect([readTidyTab(null), readTidyTab('low'), readTidyTab('nope')]).toEqual(['doubles', 'low', 'doubles']);
	});
	it('lists DVD-quality movies, best-loved first', () => {
		const f = (resolution: number) => [{ id: 1, version: '', version_id: 1, state: 'have', state_label: '', file: { Quality: { resolution } } }] as never;
		const list = lowQuality([
			base({ id: 1, name: 'Sharp', slots: f(1080), score: 9, votes: 9000 }),
			base({ id: 2, name: 'Old VHS', slots: f(480), score: 6, votes: 50 }),
			base({ id: 3, name: 'Loved DVD', slots: f(576), score: 8.5, votes: 20000 }),
			base({ id: 4, name: 'No file', slots: [] }),
			base({ id: 5, name: 'Show', kind: 'show', slots: f(480) })
		]);
		expect(list.map((t) => t.name)).toEqual(['Loved DVD', 'Old VHS']);
	});
});
