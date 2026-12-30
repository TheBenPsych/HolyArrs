package mediafiles

// Harbor only. Release groups number a special after the season it belongs
// to ("Ludwig S02E00 Christmas Special 2026 1080p"), while TMDB and TVDB keep
// it in season 0, so the number alone finds nothing. The words behind the
// number tell which special it is: they must be exactly the special's name,
// then its year or the quality. Anything less sure stays refused.

import (
	"regexp"
	"strings"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/releasename"
)

var (
	harborSpecialTag  = regexp.MustCompile(`(?i)\bs\d{1,2}[ .]?e0{1,2}\b`)
	harborNotWord     = regexp.MustCompile(`[^a-z0-9]+`)
	harborSpecialYear = regexp.MustCompile(`^(19|20)\d\d$`)
	harborAfterName   = regexp.MustCompile(`^(\d{3,4}p|web|webrip|webdl|hdtv|bluray|bdrip|dvdrip|repack|proper|amzn|nf|dsnp|hmax|atvp|ip|x26[45]|h26[45]|hevc|xvid)$`)
)

// harborSpecial is the one season 0 episode an "SxxE00" name tells by its words.
func harborSpecial(p releasename.Result, eps []EpisodeRef) (EpisodeRef, bool) {
	sh := p.Show
	if sh == nil || len(sh.Episodes) != 1 || sh.Episodes[0] != 0 || len(sh.Seasons) == 0 {
		return EpisodeRef{}, false
	}
	at := harborSpecialTag.FindStringIndex(p.Original)
	if at == nil {
		return EpisodeRef{}, false
	}
	plain := func(s string) string {
		return strings.TrimSpace(harborNotWord.ReplaceAllString(strings.ReplaceAll(strings.ToLower(s), "'", ""), " "))
	}
	said := plain(p.Original[at[1]:]) + " "
	var out []EpisodeRef
	for _, e := range eps {
		name := plain(e.Name)
		if e.Season != 0 || name == "" || !strings.HasPrefix(said, name+" ") {
			continue
		}
		next, _, _ := strings.Cut(said[len(name)+1:], " ")
		if next == "" || harborAfterName.MatchString(next) || harborSpecialYear.MatchString(next) && strings.HasPrefix(e.AirDay, next+"-") {
			out = append(out, e)
		}
	}
	if len(out) != 1 {
		return EpisodeRef{}, false
	}
	return out[0], true
}
