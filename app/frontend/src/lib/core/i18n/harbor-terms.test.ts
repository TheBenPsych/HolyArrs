import { describe, expect, it } from 'vitest';
import { harborServerTerms, harborTerms } from './harbor-terms.ts';

const say = (line: string, key = 'x.y') => harborTerms(key, line);

describe('Angler words for HolyArrs terms', () => {
	it('names things the way the menus do, with a capital only at the start', () => {
		expect(say('Indexers')).toBe('Search sites');
		expect(say('Add an Indexer to find releases')).toBe('Add a search site to find releases');
		expect(say('Add it in Settings › Downloaders. Downloaders wait.')).toBe('Add it in Settings › Download apps. Download apps wait.');
		expect(say('{n} Downloader')).toBe('{n} download app');
		expect(say('These Alerts came over')).toBe('These alerts came over');
		expect(say('an Outside list is synced')).toBe('a list is synced');
	});
	it('calls one thing to download a copy, but leaves ordinary uses of the word', () => {
		expect(say('Searching for the next Release')).toBe('Searching for the next copy');
		expect(say('Turn down Releases posted before release')).toBe('Turn down copies posted before release');
		expect(say('Release gate')).toBe('Release gate');
		expect(say('After the Release gate opens')).toBe('After the release gate opens');
		expect(say('Release group, like FLUX')).toBe('Release group, like FLUX');
	});
	it('keeps an artist’s releases', () => {
		expect(say('Releases your artists appear on', 'server.music.a')).toBe('Releases your artists appear on');
	});
	it('looks through links inside a line', () => {
		expect(say('Each <a>Library folder</a> has its own')).toBe('Each <a>library folder</a> has its own');
		expect(say('<a>Outside lists</a>: the rules titles from a list get.')).toBe('<a>Lists</a>: the rules titles from a list get.');
	});
	it('knows the page names', () => {
		expect(say('Back to Explore')).toBe('Back to Find');
		expect(say('Explore more')).toBe('Explore more');
		expect(say('under My account')).toBe('under Your account');
	});
});

it('changes only the names of things in a line from the server', () => {
	expect(harborServerTerms('Read Outside lists')).toBe('Read lists');
	expect(harborServerTerms('No such Downloader.')).toBe('No such download app.');
	expect(harborServerTerms('The Source Nyaa is not answering')).toBe('The search site Nyaa is not answering');
	expect(harborServerTerms('Press.Release.2024 has no Version')).toBe('Press.Release.2024 has no Version');
});
