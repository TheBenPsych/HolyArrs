import { describe, expect, it } from 'vitest';
import type { ScheduleRow } from '#lib/health/index.ts';
import { changeLine, clock, labelRows, dayLine, everyWords, nextUp, settingsGroups, wasName, weekDots, weekWords, whenWords } from './tower-bold.ts';

describe('weekDots', () => {
	const week = { days: ['1', '2', '3', '4', '5', '6', '7'], keys: { a: ['', '', 'ok', 'ok', 'fail', 'ok', 'ok'], b: ['', '', 'ok', 'wait', 'ok', 'ok', 'ok'] } };
	it('shows the worst of a tile’s rows each day, and today live', () => {
		expect(weekDots(['a', 'b'], week, 'wait')).toEqual(['none', 'none', 'ok', 'wait', 'fail', 'ok', 'wait']);
	});
	it('is all empty but today before anything was noted', () => {
		expect(weekDots(['z'], null, 'ok')).toEqual(['none', 'none', 'none', 'none', 'none', 'none', 'ok']);
	});
	it('says how the week went', () => {
		expect(weekWords(['none', 'none', 'none', 'none', 'none', 'none', 'ok'])).toBe('Started keeping track today');
		expect(weekWords(['ok', 'ok', 'ok', 'ok', 'ok', 'ok', 'ok'])).toBe('Fine all week');
		expect(weekWords(['none', 'none', 'ok', 'ok', 'ok', 'ok', 'ok'])).toBe('Fine for 5 days');
		expect(weekWords(['ok', 'fail', 'ok', 'wait', 'ok', 'ok', 'ok'])).toBe('Trouble on 2 days');
	});
});

describe('dayLine', () => {
	const at = (h: number, m = 0) => new Date(2026, 10, 22, h, m).getTime();
	const iso = (ms: number) => new Date(ms).toISOString();
	const sch = (p: Partial<ScheduleRow>): ScheduleRow => ({ kind: 'k', label: 'Job', about: '', every_s: 86400, min_s: 60, max_s: 86400, step_s: 60, enabled: true, state: 'waiting', part: 'core', ...p });
	const now = at(14, 10);
	it('lays out what ran, what runs and what repeats all day', () => {
		const line = dayLine(
			[
				sch({ kind: 'backup', label: 'Backup', last_run: iso(at(3)), next_run: iso(at(27)) }),
				sch({ kind: 'manga', label: 'Manga check', every_s: 12 * 3600, last_run: iso(at(6)), next_run: iso(at(18)) }),
				sch({ kind: 'rss', label: 'Feed check', every_s: 900, next_run: iso(at(14, 15)) }),
				sch({ kind: 'off', label: 'Off job', enabled: false, next_run: iso(at(16)) }),
				sch({ kind: 'sweep', label: 'Missing sweep', every_s: 6 * 3600, state: 'running' })
			],
			now
		);
		expect(line.points.map((p) => `${p.name}@${p.time}:${p.state}`)).toEqual(['Backup@3 AM:done', 'Manga check@6 AM:done', 'Missing sweep@Now:now', 'Manga check@6 PM:next']);
		expect(line.often).toEqual([{ kind: 'rss', name: 'Feed check', every: 'every 15 minutes', state: 'ok' }]);
		expect(line.now).toBeCloseTo((14 * 60 + 10) / 1440, 5);
		expect(nextUp(line)?.name).toBe('Manga check');
	});
	it('draws a few runs ahead of an hourly job, no more', () => {
		const line = dayLine([sch({ kind: 'h', label: 'Hourly', every_s: 3600, next_run: iso(at(15)) })], now);
		expect(line.points.map((p) => p.time)).toEqual(['3 PM', '4 PM', '5 PM', '6 PM']);
	});
	it('marks a failed run red', () => {
		const line = dayLine([sch({ last_run: iso(at(2)), last_job: 'failed' })], now);
		expect(line.points[0].state).toBe('fail');
	});
	it('says times and gaps plainly', () => {
		expect(clock(at(0))).toBe('12 AM');
		expect(clock(at(18, 30))).toBe('6:30 PM');
		expect(everyWords(300)).toBe('every 5 minutes');
		expect(everyWords(7200)).toBe('every 2 hours');
		expect(everyWords(86400)).toBe('every day');
	});
});

describe('settingsGroups', () => {
	const s = (href: string) => ({ href });
	it('puts pages into their groups, and unknown pages into Angler itself', () => {
		const g = settingsGroups([s('/settings/sources'), s('/settings/downloaders'), s('/settings/new-thing'), s('/settings/account'), s('/settings/backups'), s('/settings/appearance')]);
		expect(g.map((x) => x.group.label)).toEqual(['Finding and downloading', 'Angler itself', 'Just you']);
		expect(g[1].items.map((i) => i.href)).toEqual(['/settings/backups', '/settings/new-thing']);
	});
});

describe('wasName', () => {
	it('says what a page was called in the old apps', () => {
		expect(wasName('/settings/sources')).toBe('Prowlarr indexers');
		expect(wasName('/settings/changes')).toBe('');
	});
});

describe('What changed lately', () => {
	it('says each change in plain words', () => {
		expect(changeLine({ Kind: 'settings_changed', Summary: '', actor_name: 'Ben', Data: { area: 'sources', action: 'changed', name: '1337x' } })).toBe('Ben changed search site “1337x”');
		expect(changeLine({ Kind: 'settings_changed', Summary: '', actor_name: 'Ben', Data: { area: 'downloaders', action: 'deleted', name: 'qBit' } })).toBe('Ben removed download app “qBit”');
		expect(changeLine({ Kind: 'settings_changed', Summary: '', actor_name: 'Ben', Data: { area: 'release-gate', action: 'changed' } })).toBe('Ben changed the “when a movie counts as out” settings');
		expect(changeLine({ Kind: 'secrets_imported', Summary: '', actor_name: '' })).toBe('Angler brought in keys from the old apps');
		expect(changeLine({ Kind: 'setting_changed', Summary: 'Theme set to dark', actor_name: 'Ben' })).toBe('Theme set to dark');
	});
	it('says when', () => {
		const now = new Date(2026, 10, 22, 14, 0).getTime();
		expect(whenWords(new Date(2026, 10, 22, 10, 12).toISOString(), now)).toBe('Today 10:12 AM');
		expect(whenWords(new Date(2026, 10, 21, 4, 8).toISOString(), now)).toBe('Yesterday 4:08 AM');
		expect(whenWords(new Date(2026, 10, 2, 4, 8).toISOString(), now)).toBe('Nov 2');
	});
});

describe('labelRows', () => {
	it('puts close names above and below in turn, and drops a third', () => {
		expect(labelRows([0.08, 0.12, 0.17, 0.2, 0.5])).toEqual(['up', 'down', 'none', 'up', 'up']);
	});
	it('leaves the room above the line to the word Now', () => {
		expect(labelRows([0.1, 0.39, 0.6], 0.4)).toEqual(['up', 'down', 'up']);
	});
});
