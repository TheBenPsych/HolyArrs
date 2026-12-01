package discover

import "strings"

// Harbor only (not part of HolyArrs): small helpers for Harbor's Discover
// page (redesign 3, part 3).

// harborAnime says whether a movie or show is anime: Japanese and animated,
// the same test Harbor's Library uses.
func harborAnime(lang string, genres []string) bool {
	if lang != "ja" {
		return false
	}
	for _, g := range genres {
		if strings.Contains(strings.ToLower(g), "anim") {
			return true
		}
	}
	return false
}
