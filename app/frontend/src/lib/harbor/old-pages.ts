// Links to Explore, New & Popular and Search lead to the one Discover page now
// (redesign 4, batch 2, Ben 2026-12-21). What Discover does not hold (a person,
// an album, a genre or mood page) still opens where it was. Pure, for the test.

const KINDS: Record<string, string> = { movie: 'movie', movies: 'movie', show: 'show', shows: 'show', music: 'music' };

/** Discover's own address for an old link; null when the old page should open. */
export function discoverFor(url: URL): { query: string } | null {
	const p = url.searchParams;
	if (p.get('old') === '1') return null;
	const q = p.get('q')?.trim() ?? '';
	const word = p.get('kind') ?? p.get('type') ?? '';
	for (const k of p.keys()) if (!['q', 'kind', 'type'].includes(k)) return null;
	if (word && word !== 'all' && !KINDS[word]) return null;
	// Search's music page finds albums and songs, which Discover does not; its browse page holds the genres.
	if (KINDS[word] === 'music' && url.pathname.endsWith('/search')) return null;
	const out = new URLSearchParams();
	if (KINDS[word]) out.set('kind', KINDS[word]);
	if (q) out.set('q', q);
	const s = out.toString();
	return { query: s ? `?${s}` : '' };
}
