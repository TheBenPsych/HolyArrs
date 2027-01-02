import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';
import { ONLY_KEY, sameKeys } from '../../../harbor-same-keys.ts';

const onlyKey = new Function(`${ONLY_KEY}; return harbor_only_key;`)() as (seen: Set<unknown>, key: unknown, say: boolean) => unknown;
const keysOf = (list: unknown[]) => {
	const seen = new Set<unknown>();
	for (const k of list) seen.add(onlyKey(seen, k, false));
	return [...seen];
};

test('a key that comes back gets one of its own, the same one every time', () => {
	const list = ['a', 7, 'a', undefined, 'a', undefined];
	expect(keysOf(list)).toHaveLength(list.length);
	expect(keysOf(list).slice(0, 2)).toEqual(['a', 7]);
	expect(keysOf(list)).toEqual(keysOf(list));
});

test("the installed Svelte's list code still has the lines the build changes", () => {
	const code = readFileSync('node_modules/svelte/src/internal/client/dom/blocks/each.js', 'utf8');
	expect(sameKeys(code)).not.toMatch(/key = get_key\(value, (i|index)\);/);
	expect(() => sameKeys('nothing here')).toThrow(/each\.js changed/);
});
