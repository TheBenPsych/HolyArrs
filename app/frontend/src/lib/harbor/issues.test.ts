import { describe, expect, it } from 'vitest';
import { bars, chipCounts, fixList, issuesFor, issuesTitle, statsTitle, tagLine, type Issue } from './issues.ts';

const base: Issue = { key: 'k', level: 'amber', group: 'harbor', state: 'open', title: 'T', text: 'x', did: 'd', tags: [], count: 180, count_word: 'times today', hours: [0, 2, 4], first: '', last: '' };

describe('issues', () => {
	it('sorts into chips', () => {
		const all: Issue[] = [base, { ...base, key: 'b', group: 'site' }, { ...base, key: 'c', state: 'fixed', level: 'green' }, { ...base, key: 'd', state: 'hidden' }];
		expect(issuesFor(all, 'open').map((i) => i.key)).toEqual(['k', 'b']);
		expect(issuesFor(all, 'stopped').map((i) => i.key)).toEqual(['c']);
		expect(chipCounts(all).map((c) => `${c.chip}${c.n}`)).toEqual(['open2', 'harbor1', 'site1', 'stopped1', 'hidden1']);
	});
	it('writes a fix list of open issues only', () => {
		const t = fixList({ issues: [{ ...base, lines: ['Log line: boom'] }, { ...base, state: 'fixed' }], open: 1, version: '1.2', at: '' }, new Date(2026, 11, 17, 16, 32));
		expect(t).toContain('Harbor 1.2');
		expect(t).toContain('1. T: 180 times today.');
		expect(t).toContain('Log line: boom');
		expect(t.match(/^\d\./gm)?.length).toBe(1);
	});
	it('draws quiet hours as a sliver', () => {
		expect(bars([0, 5, 10])).toEqual([4, 50, 100]);
	});
	it('names the pages after what matters', () => {
		expect(issuesTitle({ issues: [] })).toBe('Nothing keeps going wrong');
		expect(issuesTitle({ issues: [base, { ...base, state: 'fixed' }] })).toBe('One thing keeps going wrong');
		expect(statsTitle({ sites_ok: 3, sites_all: 4, freezes: 2, pages: [] })).toBe('One outside site is not answering');
		expect(statsTitle({ sites_ok: 4, sites_all: 4, freezes: 0, pages: [] })).toBe('Everything runs on time');
	});
	it('puts where it was seen in one line', () => {
		expect(tagLine(['Page in your browser', 'Calendar', 'Chrome 158'])).toBe('Page in your browser, calendar, Chrome 158');
	});
});
