import { describe, expect, it } from 'vitest';
import type { Reason } from '#lib/core/types.ts';
import { copyHead, copyTone, copyWhy, sharing } from './copy-words.ts';

const base = { name: 'X', outcome: 'passed_over', passed: true, state: 'judged', reasons: [] as Reason[] };

describe('Choose a copy words', () => {
	it('says the copy in plain words', () => {
		expect(copyHead({ name: 'n', read: { resolution: 1080, source: 'web_dl', languages: ['en', 'ja'] } })).toBe('1080p · Web · dual audio');
		expect(copyHead({ name: 'Raw.Name', read: undefined })).toBe('Raw.Name');
	});
	it('says why', () => {
		expect(copyWhy({ ...base, outcome: 'chosen' })).toBe('Matches your rule. Harbor would pick this one.');
		expect(copyTone({ ...base, passed: false, outcome: 'refused' })).toBe('no');
		expect(copyWhy({ ...base, passed: false, outcome: 'refused', reasons: [{ code: 'x', effect: 'fail', text: 'bigger than your rule allows' } as Reason] })).toBe('Bigger than your rule allows.');
		expect(copyWhy(base)).toBe('Matches your rule.');
	});
	it('says how many share it', () => {
		expect(sharing({ seeders: 1204, protocol: 'torrent' })).toBe('1,204 sharing');
		expect(sharing({ protocol: 'usenet' })).toBe('Usenet');
	});
});
