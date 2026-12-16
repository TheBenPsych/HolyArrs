package discover

import "testing"

func TestHarborMissingRows(t *testing.T) {
	rows := harborMissingRows([]harborMissingItem{
		{titleID: 1, itemKind: "episode", season: 2, episode: 10, hasNums: true, airDate: "2026-11-20", state: "wanted", searched: "2026-11-30T10:00:00Z"},
		{titleID: 1, itemKind: "episode", season: 2, episode: 9, hasNums: true, airDate: "2026-11-13", state: "failed", reason: "only fakes found"},
		{titleID: 1, itemKind: "episode", season: 3, episode: 1, hasNums: true, airDate: "2027-01-01", state: "not_out_yet"},
		{titleID: 2, itemKind: "track", partName: "Homework", partDate: "1997-01-20", state: "wanted"},
		{titleID: 2, itemKind: "track", partName: "Homework", partDate: "1997-01-20", state: "wanted"},
		{titleID: 3, itemKind: "movie", state: "better_wanted"},
		{titleID: 4, itemKind: "episode", season: 0, episode: 3, hasNums: true, state: "wanted"},
		{titleID: 4, itemKind: "episode", season: 0, episode: 4, hasNums: true, state: "wanted"},
		{titleID: 5, itemKind: "movie", state: "in_library"},
	})
	got := map[int64]map[string]HarborMissingRow{}
	for _, r := range rows {
		if got[r.TitleID] == nil {
			got[r.TitleID] = map[string]HarborMissingRow{}
		}
		got[r.TitleID][r.Tab] = r
	}
	if r := got[1]["missing"]; r.What != "S2 E9, E10" || r.Count != 2 || !r.Failed || r.AiredAt != "2026-11-13" || r.Reason != "only fakes found" || r.LastLook == "" {
		t.Fatalf("show row: %+v", r)
	}
	if r := got[1]["waiting"]; r.What != "S3 E1" {
		t.Fatalf("waiting row: %+v", r)
	}
	if r := got[2]["missing"]; r.What != "Homework (1997)" || r.Count != 1 {
		t.Fatalf("album row: %+v", r)
	}
	if r := got[3]["better"]; r.Count != 1 {
		t.Fatalf("movie row: %+v", r)
	}
	if r := got[4]["specials"]; r.What != "Specials 3, 4" {
		t.Fatalf("specials row: %+v", r)
	}
	if _, ok := got[4]["missing"]; ok {
		t.Fatal("specials must stay off the Missing tab")
	}
	if _, ok := got[5]; ok {
		t.Fatal("a title that is here must not be listed")
	}
}
