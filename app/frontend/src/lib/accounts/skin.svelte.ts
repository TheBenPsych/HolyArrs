// Harbor's themes (Ben 2026-12-01): the normal Harbor Sea look, or one of two
// retro desktop looks, "Harbor 95" (grey bevelled windows, like a mid-90s PC)
// and "Harbor Glass" (shiny glass frames, like a late-2000s PC). Saved in this
// browser, like light/dark. The first paint reads the same key in app.html and
// sets <html data-skin>, so the page never flashes the other look.
// Both retro looks are light pages, so they show with data-theme="light";
// picking Light, Dark or System again goes back to Harbor Sea.

export type Skin = 'sea' | 'retro' | 'glass';

export const SKINS: readonly Skin[] = ['sea', 'retro', 'glass'];

const KEY = 'harbor-skin';

export const skin = $state<{ value: Skin }>({ value: typeof document === 'undefined' ? 'sea' : current() });

/** Reads a saved or asked-for value; anything unknown is Harbor Sea. */
export function skinFrom(v: string | null | undefined): Skin {
	return v === 'retro' || v === 'glass' ? v : 'sea';
}

/** Puts a look on the page and remembers it. `themeFor` gives back the light/dark to show for Harbor Sea. */
export function applySkin(s: Skin, themeFor: () => 'light' | 'dark') {
	skin.value = s;
	if (typeof document !== 'undefined' && document.documentElement) {
		const root = document.documentElement;
		if (s === 'sea') {
			delete root.dataset.skin;
			root.dataset.theme = themeFor();
		} else {
			root.dataset.skin = s;
			root.dataset.theme = 'light';
		}
	}
	try {
		if (s === 'sea') localStorage.removeItem(KEY);
		else localStorage.setItem(KEY, s);
	} catch {
		// Private windows may refuse storage; the choice then lasts this visit.
	}
}

function current(): Skin {
	const d = document.documentElement?.dataset?.skin;
	if (d) return skinFrom(d);
	try {
		return skinFrom(localStorage.getItem(KEY));
	} catch {
		return 'sea';
	}
}
