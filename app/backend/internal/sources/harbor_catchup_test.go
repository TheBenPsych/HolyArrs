package sources

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/jobs"
)

// An ask looked for before the switch-over gets its full search again after
// it, and only once.
func TestHarborAskFromBeforeSwitch(t *testing.T) {
	oldC, oldS := HarborInCharge, HarborSince
	defer func() { HarborInCharge, HarborSince = oldC, oldS }()
	for name, tc := range map[string]struct {
		looked string
		charge bool
		asks   float64
	}{
		"looked before the switch": {"2026-12-17T21:04:00Z", true, 1},
		"looked after the switch":  {"2026-12-30T18:00:00Z", true, 0},
		"Sonarr still gets shows":  {"2026-12-17T21:04:00Z", false, 0},
	} {
		HarborInCharge = func(kind string) bool { return kind == "movie" || tc.charge }
		HarborSince = func(kind string) time.Time {
			if kind == "show" && tc.charge {
				return time.Date(2026, 12, 30, 15, 49, 23, 0, time.UTC)
			}
			return time.Time{}
		}
		ts := &tvServer{answer: func(url.Values) []string { return nil }}
		f := seedShow(t, ts.start(t), nil)
		askFor(t, f.fixture, f.titleID, "approved", "2026-12-17T21:03:45Z")
		exec(t, f.fixture, "UPDATE items SET last_searched_at = ?", tc.looked)
		exec(t, f.fixture, `INSERT INTO jobs (created_at, created_by, updated_at, updated_by, kind, subject, params, priority, state, attempt, max_attempts, run_after, asked_by, dedupe_key)
			VALUES (?, '{}', 't', '{}', ?, '{"type":"title","id":1}', '{}', 'normal', 'done', 1, 5, 't', '{}', ?)`,
			tc.looked, jobs.KindSearchMissing, "search_wanted:"+strconv.FormatInt(f.titleID, 10))
		j := runKind(t, f.fixture, &Searcher{Store: f.s}, jobs.KindSearchMissing, nil, nil)
		if n, _ := j.Result["asks"].(float64); j.State != "done" || n != tc.asks {
			t.Fatalf("%s: %s %+v", name, j.State, j.Result)
		}
		if n := episodeSearches(t, f); !tc.charge && n != 0 {
			t.Fatalf("%s: %d episode searches took a place", name, n)
		}
	}
}

func TestHarborNightlyCountsSearches(t *testing.T) {
	list := []missingSlot{
		{id: 1, part: 10, ver: 1, kind: "show"}, {id: 2, part: 10, ver: 1, kind: "show"}, {id: 3, kind: "movie", ver: 2},
		{id: 4, part: 11, ver: 1, kind: "show"}, {id: 5, part: 10, ver: 1, kind: "show"},
	}
	got := harborNightly(list, nil, 2)
	if len(got) != 4 || got[2].id != 3 || got[3].id != 5 {
		t.Fatalf("got %+v", got)
	}
	if got := harborNightly(list, map[int64]bool{1: true}, 2); len(got) != 2 || got[1].id != 2 {
		t.Fatalf("one at a time: %+v", got)
	}
}
