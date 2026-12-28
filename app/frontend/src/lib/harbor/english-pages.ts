// Harbor speaks English only, so its own words are typed straight into its pages.
// HolyArrs's check for English in a page (lib/core/i18n/page-words.test.ts) still guards every HolyArrs page:
// english-pages.json holds how many typed lines Harbor has in each page it shares with HolyArrs, and one more fails.
import allowed from './english-pages.json';

/** The typed English lines that are not Harbor's own: every line of a page that has more than Harbor put there. */
export function notHarborEnglish(lines: string[]): string[] {
	const byPage = new Map<string, string[]>();
	for (const line of lines) {
		const page = line.split(':')[0];
		if (page.startsWith('lib/harbor/')) continue;
		byPage.set(page, [...(byPage.get(page) ?? []), line]);
	}
	return [...byPage].filter(([page, own]) => own.length > ((allowed as Record<string, number>)[page] ?? 0)).flatMap(([, own]) => own);
}
