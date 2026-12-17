package importer

// Harbor only (gap check N2, Ben said yes 2026-12-17): a download Harbor
// itself sent for one movie, whose single video is named by one of that
// movie's other names without a year ("[DB]Kimetsu no Yaiba Movie Mugen
// Ressha-hen" for Demon Slayer: Mugen Train), matched "by name only" and was
// refused as too unsure, so the file sat in Downloads. The name match and
// the grab agree on the same movie, so it is filed.

import (
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/releasename"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// harborGrabbedGuess lifts a name-only guess to likely when the download
// was grabbed for this very movie. It stays a guess when the file names a
// year, is one of several videos, looks like an extra, or names another
// movie in the library.
func harborGrabbedGuess(c Candidate, p releasename.Result, m mediafiles.Match, t Target, videos int) mediafiles.Match {
	if m.Title == nil || m.Conf != releasename.Guess || t.ReleaseName == "" || videos != 1 {
		return m
	}
	if m.Title.ID != t.TitleID || p.Year.Value != 0 || extraName(c.Path) || namesOther(c.Path, p, t.Others) {
		return m
	}
	m.Conf = releasename.Likely
	m.Detail = "the movie the download was grabbed for (" + m.Detail + ")"
	return m
}
