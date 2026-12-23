import { describe, expect, it } from 'vitest';
import { readFileSync } from 'node:fs';

// #1349: the Keep switch and "Leaves on" badge belong under the banner, in the
// title header's status line, on every page a library movie or show opens on.
const read = (path: string) => readFileSync(new URL(path, import.meta.url), 'utf8');
const route = read('../../routes/library/[id]/+page.svelte');
const pages = {
	'shared title page': read('../discover/TitlePage.svelte'),
	'show page': read('../shows/ShowPage.svelte'),
	'movie page (library route)': route
};
/** The text of the hero's byline snippet, which renders under the banner. */
const byline = (src: string) => src.match(/\{#snippet byline\(\)\}([\s\S]*?)\{\/snippet\}/)?.[1] ?? '';

describe('Keep switch sits under the banner', () => {
	it('the library route renders nothing above the title page', () => {
		const top = route.slice(route.indexOf('{#if title}'), route.indexOf('{#if shared(title)}'));
		expect(top).not.toContain('LeavingBadge');
	});
	it('the library route keeps the badge in its hero status line', () => {
		expect(byline(route)).toContain('<LeavingBadge titleId=');
		expect(route.match(/<LeavingBadge\b/g)).toHaveLength(1);
	});
	// The show page names the leave date in the ⋯ menu's facts instead.
	it('show page shows it in the title menu', () => {
		expect(pages['show page']).not.toContain('<LeavingBadge');
		expect(pages['show page']).toMatch(/<TitleInfoMenu titleId=/);
	});
	// Harbor's shared title page has it in the line under its own top, and in the menu.
	it('shared title page shows it under the banner once', () => {
		const src = pages['shared title page'];
		expect(src.match(/\{#snippet heroByline\(\)\}([\s\S]*?)\{\/snippet\}/)?.[1] ?? '').toContain('<LeavingBadge titleId=');
		expect(src.match(/<LeavingBadge\b/g)).toHaveLength(1);
		expect(src).toMatch(/<TitleInfoMenu titleId=/);
	});
	it('the title menu names the leave date', () => {
		const menu = read('../ui/TitleInfoMenu.svelte');
		expect(menu).toContain('data-testid="title-leaving"');
	});
});
