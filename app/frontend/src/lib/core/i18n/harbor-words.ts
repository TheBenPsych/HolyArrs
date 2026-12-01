// Harbor: lines Harbor says differently from HolyArrs, by key. They win over
// every language (Harbor is English-first); tests keep HolyArrs's own words.
export const HARBOR_WORDS: Record<string, string> = {
	// The one search box is also Harbor's Ask bar (lib/harbor/HarborAsk.svelte).
	'discover.searchField.showsMoviesPeople': 'Ask for anything, or type what you want done',
	// Search buttons in plain words (Ben 2026-11-30): "Get it for me" (Harbor picks
	// the best copy by itself) and "Choose a copy" (pick one by hand).
	'discover.titleLibrary.chooseARelease': 'Choose a copy',
	'discover.titleLibrary.getAllMissing': 'Get missing for me',
	'discover.titleLibrary.getTheMissingEpisodes': 'Get missing for me',
	'discover.titleLibrary.getTheMissingEpisodes2': 'Get the missing episodes of season {number} for me',
	'discover.titleLibrary.chooseAReleaseFor': 'Choose a copy for this season',
	'discover.titleLibrary.chooseAReleaseFor2': 'Choose a copy for season {number}',
	'discover.titleLibrary.lookForItNow': 'Get it for me',
	'discover.titleLibrary.lookForEpisode': 'Get episode {episode} for me',
	'discover.titleLibrary.chooseAReleaseFor3': 'Choose a copy',
	'discover.titleLibrary.chooseAReleaseFor4': 'Choose a copy of episode {episode}',
	'discover.titleOwned.searchNow': 'Get it for me',
	'discover.titleOwned.chooseRelease': 'Choose a copy',
	'discover.titleOwned.checkReleases': 'Choose a copy',
	'library.title.releases': 'Choose a copy',
	'mediafiles.releaseSheet.choose': 'Choose a copy',
	'mediafiles.showReleases.chooseFor': 'Choose a copy: {label}',
	'mediafiles.select.searchNow': 'Look for missing',
	'music.chooseARelease': 'Choose a copy',
	'music.chooseAReleaseFor': 'Choose a copy of {name}'
};
