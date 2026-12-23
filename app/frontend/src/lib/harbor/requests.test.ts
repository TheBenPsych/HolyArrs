import { describe, expect, it } from 'vitest';
import type { Ask } from '#lib/core/types.ts';
import type { BoardCard } from './board.ts';
import { parseReqTab, requestsTitle, stepLimit, storyOf, track, usedWords, wayOf, wayTitle, weekNote, weekStart } from './requests.ts';

const now = new Date('2026-12-23T18:00:00'); // a Wednesday
const ask = (o: Partial<Ask>): Ask => ({ id: 1, kind: 'movie', tmdb_id: '1', name: 'x', state: 'approved', state_label: '', asked_by: { id: 2, name: 'Sam' }, asked_at: '2026-12-22T10:00:00', people: [], auto_approved: false, mine: false, ...o }) as Ask;
const card = (o: Partial<BoardCard>): BoardCard => ({ key: 'ask-1', lane: 'looking', name: 'x', kind: 'movie', who: '', line: '', byItself: false, href: '', ...o });

describe('Requests page', () => {
	it('its name says how things are', () => {
		expect(requestsTitle(3, true)).toBe('3 need your yes');
		expect(requestsTitle(1, true)).toBe('1 needs your yes');
		expect(requestsTitle(0, true)).toBe('Every request has an answer');
		expect(requestsTitle(2, false)).toBe('2 requests waiting for a yes');
		expect(wayTitle(5)).toBe('5 on their way');
		expect(wayTitle(1)).toBe('1 on its way');
		expect(wayTitle(0)).toBe('Nothing is on its way');
	});
	it('old tab names still open the right one', () => {
		expect(parseReqTab('everyone')).toBe('people');
		expect(parseReqTab('way')).toBe('way');
		expect(parseReqTab('waiting')).toBe('now');
		expect(parseReqTab(null)).toBe('now');
	});
	it('tracks a request like a parcel', () => {
		const looking = track(ask({ step: { kind: 'searching', next_search: '2026-12-23T22:00:00' } }), card({}), now);
		expect(looking.map((x) => x.at)).toEqual(['done', 'here', 'todo', 'todo']);
		expect(looking[1].label).toBe('Tries again at 10:00 PM');
		const coming = track(ask({}), card({ lane: 'coming', eta: 3240, progress: 0.4 }), now);
		expect(coming[2]).toEqual({ label: '54 min left', at: 'here', progress: 0.4 });
		expect(coming[3].label).toBe('Here by 6:55 PM');
		expect(track(ask({}), card({ trouble: 'Only fakes found' }), now)[1]).toEqual({ label: 'Only fakes found', at: 'bad' });
		expect(track(ask({ state: 'available', available_at: '2026-12-23T16:10:00' }), undefined, now)[3].label).toBe('Here at 4:10 PM');
		expect(track(ask({ step: { kind: 'not_out', out_at: '2027-01-12T00:00:00' } }), card({ notOut: true }), now)[1].label).toBe('Out Jan 12');
	});
	it('says the same as four steps with a line under each', () => {
		const a = ask({ asked_by: { id: 2, name: 'Sam' }, asked_at: '2026-12-23T16:00:00' });
		expect(wayOf(a, card({ lane: 'coming', eta: 3240, progress: 0.4 }), now)).toEqual([
			{ name: 'Asked', sub: 'Sam, 2 hours ago', at: 'done' },
			{ name: 'Copy found', sub: '', at: 'done' },
			{ name: 'Downloading', sub: '40%, 54 min left', at: 'here', progress: 0.4 },
			{ name: 'On Glowfin', sub: 'Here by 6:55 PM', at: 'todo' }
		]);
		expect(wayOf(a, card({ trouble: 'Only fakes found' }), now)[1]).toEqual({ name: 'Finding a copy', sub: 'Only fakes found', at: 'bad' });
		expect(wayOf(a, card({ lane: 'inspection' }), now)[3]).toEqual({ name: 'On Glowfin', sub: 'Being put away', at: 'here' });
	});
	it('counts the week from Monday', () => {
		expect(weekStart(now).getDate()).toBe(21);
		const all = [ask({ id: 1, asked_at: '2026-12-21T09:00:00' }), ask({ id: 2, asked_at: '2026-12-22T09:00:00' }), ask({ id: 3, kind: 'show', asked_at: '2026-12-22T09:30:00' }), ask({ id: 4, asked_at: '2026-12-20T09:00:00' })];
		expect(weekNote(all[1], all, 3, now)).toEqual({ text: "Sam's second of 3 movies this week", near: true });
		expect(weekNote(all[2], all, 0, now)).toEqual({ text: "Sam's third request this week", near: false });
		expect(weekNote(all[3], all, 5, now).text).toBe('');
		expect(usedWords({ movies: 2, shows: 1, music: 0 })).toBe('2 movies, 1 show this week');
		expect(usedWords({})).toBe('None this week');
	});
	it('steps a weekly limit', () => {
		expect(stepLimit(5, 1)).toBe(6);
		expect(stepLimit(1, -1)).toBe(1);
		expect(stepLimit(20, 1)).toBe(0);
		expect(stepLimit(0, -1)).toBe(10);
	});
});

describe('the story of one request', () => {
	const at = new Date('2026-12-21T15:00:00');
	const one = (o: Partial<Ask>): Ask => ({ id: 1, kind: 'movie', name: 'Heat', state: 'asked', asked_by: { id: 2, name: 'Sam' }, asked_at: '2026-12-16T10:00:00', people: [{ id: 2, name: 'Sam', asked_at: '' }, { id: 3, name: 'Mom', asked_at: '' }], auto_approved: false, mine: false, ...o }) as Ask;
	it('starts with who asked and waits for a yes', () => {
		expect(storyOf(one({}), undefined, at)).toEqual([
			{ name: 'Sam asked', sub: 'December 16. Mom wants it too', at: 'done' },
			{ name: 'Waiting for a yes', sub: '', at: 'here' }
		]);
	});
	it('says yesterday instead of a date', () => {
		expect(storyOf(one({ asked_at: '2026-12-20T22:00:00', people: [] }), undefined, at)[0].sub).toBe('Yesterday');
	});
	it('says who turned it down and why', () => {
		expect(storyOf(one({ state: 'turned_down', decided_by: { id: 1, name: 'Ben' }, decided_at: '2026-12-17T10:00:00', note: 'We have it' }), undefined, at)[1]).toMatchObject({ name: 'Turned down', sub: 'Ben, December 17: We have it', at: 'bad' });
	});
	it('goes on with the stops after a yes', () => {
		const s = storyOf(one({ state: 'approved', decided_by: { id: 1, name: 'Ben' }, decided_at: '2026-12-17T10:00:00' }), undefined, at);
		expect(s.map((x) => x.name)).toEqual(['Sam asked', 'Approved', 'Looking for a copy', 'Download', 'On Glowfin']);
	});
});
