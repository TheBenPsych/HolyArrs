package sources

// Harbor only (not part of HolyArrs): what is missing comes in without a
// press (Ben 2026-12-31, Bad Monkey).
//
// A show asked for before its old app was switched over was looked for by
// Harbor then, but Harbor wasn't allowed to fetch it. That look counted as
// its one catch-up, so after the switch the show only had its turn in the
// nightly search. That search took 20 episodes a night out of 1,900, so its
// turn was months away. Now:
//
//   - a look from before the switch doesn't count: approved asks are caught
//     up again after it, 30 titles a night instead of 3;
//   - the nightly search counts a season as one search, as the sites see it;
//   - kinds an old app still gets take no place in the nightly search.

import (
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
)

// HarborSince says when Harbor took over a kind of title. Zero (upstream
// HolyArrs, and tests) means it always had it.
var HarborSince func(kind string) time.Time

const harborAsksPerRun = 30

// harborAsks is how many approved asks one nightly search catches up.
func harborAsks(n int) int {
	if HarborInCharge == nil {
		return n
	}
	return max(n, harborAsksPerRun)
}

// harborSinceSQL is the time Harbor took over the kind of title id, as the
// database writes times, or an empty text, which is before every time.
func harborSinceSQL(id string) string {
	at := func(kind string) string {
		if HarborSince == nil {
			return "''"
		}
		if t := HarborSince(kind); !t.IsZero() {
			return "'" + database.FormatTime(t.UTC()) + "'"
		}
		return "''"
	}
	return "(SELECT CASE kind WHEN 'show' THEN " + at("show") + " WHEN 'artist' THEN " + at("artist") + " ELSE " + at("movie") + " END FROM titles WHERE id = " + id + ")"
}

// harborNightly cuts the nightly list to limit searches. Several episodes of
// a season, or an album's tracks, are one search. few holds the Versions
// whose episodes are searched one at a time.
func harborNightly(list []missingSlot, few map[int64]bool, limit int) []missingSlot {
	type key struct{ part, ver, slot int64 }
	seen := map[key]bool{}
	var out []missingSlot
	for _, f := range list {
		k := key{part: f.part, ver: f.ver}
		if f.part == 0 || f.kind == "movie" || f.kind == "show" && few[f.ver] {
			k = key{slot: f.id}
		}
		if !seen[k] && len(seen) >= limit {
			continue
		}
		seen[k] = true
		out = append(out, f)
	}
	return out
}
