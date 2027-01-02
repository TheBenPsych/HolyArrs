import type { Plugin } from 'vite';

// Harbor: two lines of a list with the same key must never take the page down
// (Ben 2027-01-02, "Something went wrong: each_key_duplicate"). Svelte stops
// drawing when that happens, and the app then shows its error page instead of
// everything else that was fine. In the built app the second line gets a key
// of its own, both lines show, and the console names the key so the list can
// be put right. `vite dev` is left as it is, so a repeat still shouts there.
//
// A Svelte update that moves the lines below stops the build, so this can't
// quietly go missing.

const EACH = /svelte[\\/]src[\\/]internal[\\/]client[\\/]dom[\\/]blocks[\\/]each\.js$/;

/** What the built app carries: the key itself, or one of its own when the list has it already. */
export const ONLY_KEY = `
function harbor_only_key(seen, key, say) {
	if (!seen.has(key)) return key;
	var n = 2;
	var own;
	do own = String(key) + '\\u0000' + n++; while (seen.has(own));
	if (say) console.warn('Angler: two lines of a list share the key "' + String(key) + '"');
	return own;
}
function harbor_all_keys(array, get_key) {
	var seen = new Set();
	for (var i = 0; i < array.length; i += 1) seen.add(harbor_only_key(seen, get_key(array[i], i), false));
	return [...seen];
}
`;

const CHANGES: [from: string, to: string, times: number][] = [
	// The first draw and every change.
	['var key = get_key(value, index);', 'var key = harbor_only_key(keys, get_key(value, index), true);', 1],
	// Putting the lines in order reads the keys again, and may look at one line twice, so they are all made first.
	['var is_animated = (flags & EACH_IS_ANIMATED) !== 0;', 'var harbor_keys = harbor_all_keys(array, get_key);\nvar is_animated = (flags & EACH_IS_ANIMATED) !== 0;', 1],
	['key = get_key(value, i);', 'key = harbor_keys[i];', 2]
];

export function sameKeys(code: string): string {
	let out = code.replaceAll('\r\n', '\n');
	for (const [from, to, times] of CHANGES) {
		const parts = out.split(from);
		if (parts.length !== times + 1) throw new Error(`harbor-same-keys: Svelte's each.js changed ("${from.trim()}" is there ${parts.length - 1} times, not ${times}). Look at harbor-same-keys.ts again.`);
		out = parts.join(to);
	}
	return out + ONLY_KEY;
}

export function harborSameKeys(): Plugin {
	return {
		name: 'harbor-same-keys',
		apply: 'build',
		enforce: 'pre',
		transform(code, id) {
			return EACH.test(id.split('?')[0]) ? { code: sameKeys(code), map: null } : null;
		}
	};
}
