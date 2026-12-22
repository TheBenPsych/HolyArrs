// Harbor finish pass (Ben 2026-12-15, H2): one page frame.
// HarborPageBar (drawn by the layout on every page) shares the side-menu row's
// page links here; a page that draws HarborPageHead shows them as one row of
// tabs under its name, and the bar above stops drawing them.
import type { RowId, SideRow } from './sidemenu.ts';

export const pageHead = $state({
	row: null as SideRow | null,
	tab: null as string | null,
	link: ((href: string) => href) as (href: string) => string,
	/** How many HarborPageHead are on the page now. */
	heads: 0,
	/** How many of them are a HarborTitle, which also draws the page's own top-bar buttons. */
	titles: 0,
	/** A title's own page (HarborTitleTop) draws its own way back, and says which side-menu row it belongs to. */
	own: null as RowId | null
});
