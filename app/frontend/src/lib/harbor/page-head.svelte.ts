// What the layout and the page on screen tell each other: the layout shares the
// menus' list and how to make a link; a page that draws HarborTitle also draws
// its own top-bar buttons, so the bar above it leaves them out.
import type { Place, RowId } from './places.ts';

export const pageHead = $state({
	places: [] as Place[],
	link: ((href: string) => href) as (href: string) => string,
	/** How many HarborTitles are on the page now. */
	titles: 0,
	/** A title's own page (HarborTop) draws its own way back, and says which page of the menu it belongs to. */
	own: null as RowId | null
});
