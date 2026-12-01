// Light, dark or follow the system. The first paint reads the same key in app.html, so the page never flashes the wrong colours. `value` is always the colours in use; `choice` is what the person picked.

export type Theme = 'light' | 'dark';
export type ThemeChoice = Theme | 'system';

import { applySkin, skin, type Skin } from './skin.svelte.ts';

const KEY = 'holyarrs-theme';

export const theme = $state<{ value: Theme; choice: ThemeChoice }>({
	value: current(),
	choice: typeof document === 'undefined' ? 'system' : storedChoice()
});

export function setTheme(t: ThemeChoice) {
	theme.choice = t;
	// Picking light or dark means the Harbor Sea look again (the retro themes are light only).
	if (skin.value !== 'sea') applySkin('sea', () => (t === 'system' ? systemTheme() : t));
	apply(t === 'system' ? systemTheme() : t);
	try {
		if (t === 'system') localStorage.removeItem(KEY);
		else localStorage.setItem(KEY, t);
	} catch {
		// Private windows may refuse storage; the choice then lasts this visit.
	}
}

/** Picks one of Harbor's themes: Harbor Sea (with the light/dark choice), Harbor 95 or Harbor Glass. */
export function setSkin(s: Skin) {
	applySkin(s, () => (theme.choice === 'system' ? systemTheme() : theme.choice));
	theme.value = s === 'sea' ? (theme.choice === 'system' ? systemTheme() : theme.choice) : 'light';
}

// Follow the system while the person has not picked one.
if (typeof matchMedia !== 'undefined') {
	try {
		matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
			if (theme.choice === 'system' && skin.value === 'sea') apply(systemTheme());
		});
	} catch {
		// Old browsers without addEventListener on media queries keep the first answer.
	}
}


function systemTheme(): Theme {
	return 'dark'; // Harbor: dark unless Light is picked (redesign 3)
}

function storedChoice(): ThemeChoice {
	try {
		const t = localStorage.getItem(KEY);
		return t === 'light' || t === 'dark' ? t : 'system';
	} catch {
		return 'system';
	}
}

function current(): Theme {
	if (typeof document === 'undefined') return 'light';
	return document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light';
}

function apply(t: Theme) {
	theme.value = t;
	if (typeof document !== 'undefined') document.documentElement.dataset.theme = t;
}
