import { describe, expect, it } from 'vitest';
import { hasWords, lacksWords, subsTitle, bySeason, chipKind, offsetLabel, movedLine, percent, shiftBars, sourceWords, subtitleNeeds, tabSentence, type TabFile, type Stats } from './subtitles.ts';
import type { SubtitleRow } from '#lib/subtitles/index.ts';

const sub = (o: Partial<SubtitleRow>): SubtitleRow => ({ ID: 1, file_id: 1, language: 'en', forced: false, hearing_impaired: false, place: 'built_in', score_parts: [], origin: 'found', state: 'present', tries: 0, sync: {}, ...o });
const ep = (n: number, subs: SubtitleRow[], missing: SubtitleRow[] = []): TabFile => ({ file_id: n, item_id: n, season: 1, episode: n, name: `Ep ${n}`, wants: [{ language: 'en', hearing_impaired: 'normal', forced: false }], subtitles: subs, missing });

describe('Harbor subtitles', () => {
	it('colours marks: inside the video, Harbor added, missing', () => {
		expect(chipKind(sub({}))).toBe('inside');
		expect(chipKind(sub({ place: 'beside', origin: 'found' }))).toBe('inside');
		expect(chipKind(sub({ place: 'beside', origin: 'fetched' }))).toBe('harbor');
		expect(chipKind(sub({ place: 'wish', state: 'wanted' }))).toBe('missing');
	});
	it('says what an episode has and where it came from', () => {
		expect(sourceWords(ep(1, [sub({})]))).toBe('Inside the video');
		expect(sourceWords(ep(3, [sub({ place: 'beside', origin: 'fetched', site: 'OpenSubtitles', sync: { from_subtitle_id: 4, offset_ms: -1200 } })]))).toBe('From OpenSubtitles, timing fixed by 1.2 s');
		expect(sourceWords(ep(5, [], [sub({ place: 'wish', state: 'none_good_enough', tries: 0 })]))).toBe('Not looked for yet');
		expect(sourceWords(ep(4, [sub({})], [sub({ place: 'wish', state: 'wanted', forced: true })]))).toBe('Inside the video, forced one not found yet');
	});
	it('names what is here and what is not', () => {
		expect(hasWords(ep(1, [sub({}), sub({ language: 'es' }), sub({ forced: true })]))).toBe('English, Spanish and English (signs and songs)');
		expect(lacksWords(ep(2, [], [sub({ place: 'wish' })]))).toBe('No English yet');
		expect(subsTitle({ missing: 119, reported: 1 } as Stats)).toBe('120 videos need subtitles');
		expect(subsTitle({ missing: 0, reported: 0 } as Stats)).toBe('Everything has its subtitles');
	});
	it('writes the sentence on top', () => {
		const files = [ep(1, [sub({})]), ep(4, [sub({})], [sub({ place: 'wish', forced: true })]), ep(5, [], [sub({ place: 'wish' })])];
		expect(tabSentence(files, false)).toBe('2 of 3 episodes have English subtitles. Episode 5 has none yet, and episode 4 is missing its forced (signs and songs) subtitles.');
		expect(tabSentence([ep(1, [sub({})])], false)).toBe('The one episode here has English subtitles.');
	});
	it('groups by season', () => {
		const g = bySeason([{ ...ep(1, []), season: 2 }, ep(1, []), ep(2, [])]);
		expect(g.map((x) => [x.season, x.files.length])).toEqual([[2, 1], [1, 2]]);
	});
	it('words timing changes', () => {
		expect(offsetLabel(-1800)).toBe('-1.8 s');
		expect(offsetLabel(400)).toBe('+0.4 s');
		expect(movedLine(-1800)).toBe('Every line moved 1.8 s earlier.');
		expect(shiftBars([1, 0, 0, 0], 400)).toEqual([0, 0, 1, 0]);
	});
	it('rounds the English tile honestly', () => {
		expect(percent(3180, 3312)).toBe('96%');
		expect(percent(999, 1000)).toBe('99%');
		expect(percent(0, 0)).toBe('–');
	});
	it('puts subtitle problems on Home', () => {
		const s = { arrived_today: 3, reported: 1, look_hours: 6, watch_only: false } as Stats;
		expect(subtitleNeeds(s).map((l) => l.title)).toEqual(['3 things that came in today have no subtitles yet', 'Someone said subtitles are wrong in Glowfin']);
		expect(subtitleNeeds({ ...s, arrived_today: 0, reported: 0 })).toEqual([]);
	});
});
