import { describe, expect, it } from 'vitest';
import type { EventRecord } from '#lib/core/types.ts';
import { changeViews, keyWords, readSettingsFile, settingsFileName } from './settings-file.ts';

const ev = (id: number, data: Record<string, unknown>): EventRecord => ({ ID: id, At: '2026-12-01T10:00:00Z', Kind: 'settings_changed', Summary: '', TitleID: null, Data: data, actor_name: 'Ben' });

describe('changeViews', () => {
	it('offers Undo only on the newest change of each page', () => {
		const v = changeViews([
			ev(3, { path: '/settings/search', before: { a: 2 }, changes: [{ key: 'a', old: '2', new: '3' }] }),
			ev(2, { path: '/settings/search', before: { a: 1 }, changes: [{ key: 'a', old: '1', new: '2' }] }),
			ev(1, { path: '/settings/naming', changes: [{ key: 'pattern', old: 'x', new: 'y' }] })
		]);
		expect(v.map((c) => c.undo)).toEqual([true, false, false]);
		expect(v[0].changes[0]).toEqual({ key: 'a', old: '2', new: '3' });
	});
});

describe('the settings file', () => {
	it('reads back only an Angler settings file', () => {
		expect(readSettingsFile('{"harbor_settings":1,"pages":{"/settings/search":{}}}')?.pages).toEqual({ '/settings/search': {} });
		expect(readSettingsFile('{"pages":{}}')).toBeNull();
		expect(readSettingsFile('not json')).toBeNull();
	});
	it('names the file by day', () => {
		expect(settingsFileName(new Date(2026, 11, 1))).toBe('harbor-settings-2026-12-01.json');
	});
	it('says keys in words', () => {
		expect(keyWords('search.max_age_days')).toBe('Search › max age days');
	});
});
