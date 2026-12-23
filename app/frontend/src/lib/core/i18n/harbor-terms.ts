// The words HolyArrs has for things, in the words Angler's own pages and menus
// use: an Indexer is a search site, a Downloader is a download app, and one
// Release is a copy. HolyArrs writes these with a capital anywhere in a line;
// Angler only does at the start of one. English only, and never in tests, which
// keep HolyArrs's own words. A line that needs more than this goes in
// harbor-words.ts, which wins.

/** Words after "Release" that make it the ordinary word: a release date, a release group. */
const PLAIN_RELEASE = 'gates?|dates?|feeds?|groups?|policy|notes|pages?|rules|kinds|lists|languages|names?|&';

const TERMS: [RegExp, string][] = [
	[/\bDownloader apps?\b/g, 'download app'],
	[/\b[Dd]ownloaders\b/g, 'download apps'],
	[/\b[Dd]ownloader\b/g, 'download app'],
	[/\bExplore rows\b/g, 'rows on Find'],
	[/\bExplore row titles\b/g, 'row titles on Find'],
	[/\bExplore suggestions\b/g, 'suggestions on Find'],
	[/\bIndexers\b|(?<!Prowlarr |HolyArrs )\bindexers\b/g, 'search sites'],
	[/\b[Ii]ndexer\b/g, 'search site'],
	[/\b[Oo]utside lists\b/g, 'lists'],
	[/\b[Oo]utside list\b/g, 'list'],
	[/\bPick rules\b/g, 'quality rules'],
	[/\bPick rule\b/g, 'quality rule'],
	[/\bLibrary folders\b/g, 'library folders'],
	[/\bLibrary folder\b/g, 'library folder'],
	[new RegExp(`\\bRelease(?= (?:${PLAIN_RELEASE})(?!\\w))`, 'g'), 'release'],
	[new RegExp(`\\bReleases\\b(?! (?:${PLAIN_RELEASE})(?!\\w))`, 'g'), 'copies'],
	[new RegExp(`\\bRelease\\b(?! (?:${PLAIN_RELEASE})(?!\\w))`, 'g'), 'copy'],
	[/\bPressings\b/g, 'editions'],
	[/\bPressing\b/g, 'edition'],
	[/\bVersions\b/g, 'versions'],
	[/\bVersion\b/g, 'version'],
	[/\bAlerts\b/g, 'alerts'],
	[/\bAlert\b/g, 'alert']
];
/** Names of pages keep their capital wherever they stand. */
const NAMES: [RegExp, string][] = [
	[/\bExplore\b(?! more)/g, 'Find'],
	[/\bNew & Popular\b/g, 'Popular now'],
	[/(?<=(?:Settings [>›]|under|Open) )Media servers\b/g, 'Glowfin and players'],
	[/\bMy account\b/g, 'Your account']
];

/** Music keeps "Releases": there it is an artist's own records, not a copy to download. */
const MUSIC = /^(music\.|library\.album\.|server\.music\.|requests\.addArtist\.)/;

const START = /(?:^|[.!?…›]["”)]?\s+)["“]?$/;

/** Lines the server sends name only the things that are never part of a title or a file name. */
const SERVER = /download app|search site|^lists?$|quality rule/;
/** The server's own word for a search site, only where it names one. */
const SOURCE: [RegExp, string] = [/\bThe Source(?= \S)/g, 'the search site'];

/** A line from the server in Angler's words. Its titles and file names stay as they are. */
export function harborServerTerms(line: string): string {
	return swap([SOURCE, ...TERMS.filter(([, say]) => SERVER.test(say))], line);
}

/** One English line in Angler's words. */
export function harborTerms(key: string, line: string): string {
	let out = swap(MUSIC.test(key) ? TERMS.filter(([, say]) => say !== 'copy' && say !== 'copies') : TERMS, line);
	for (const [find, say] of NAMES) out = out.replace(find, say);
	return out;
}

function swap(terms: [RegExp, string][], line: string): string {
	let out = line;
	for (const [find, say] of terms) {
		out = out.replace(find, (_, at: number, whole: string) => (START.test(whole.slice(0, at).replace(/<[^>]*>/g, '')) ? say[0].toUpperCase() + say.slice(1) : say));
	}
	return out.replace(/\b([Aa])n (?=(?:<[^>]*>)?(?:search site|list|copy|quality|version)\b)/g, '$1 ').replace(/\b([Aa]) (?=(?:<[^>]*>)?edition\b)/g, '$1n ');
}
