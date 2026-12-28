import { describe, expect, it } from 'vitest';
import { notHarborEnglish } from './english-pages.ts';

describe('English typed into a page', () => {
	it('is fine in Harbor’s own pages', () => {
		expect(notHarborEnglish(['lib/harbor/HarborAsk.svelte:1 Answers'])).toEqual([]);
	});

	it('is told in a HolyArrs page Harbor never touched', () => {
		expect(notHarborEnglish(['routes/explore/+page.svelte:3 Popular'])).toEqual(['routes/explore/+page.svelte:3 Popular']);
	});

	it('is told once a shared page has more than Harbor put there', () => {
		const line = (n: number) => `lib/accounts/AnglerWord.svelte:${n} Angler`;
		expect(notHarborEnglish([line(1)])).toEqual([]);
		expect(notHarborEnglish([line(1), line(2)])).toEqual([line(1), line(2)]);
	});
});
