package media

import (
	"testing"
	"time"
)

func TestScoreRow(t *testing.T) {
	old := "Dune.Part.Two.2024.1080p.WEB-DL.DDP5.1.H.264-FLUX"
	cases := []struct {
		name string
		all  []judged
		want string
	}{
		{"nothing found", nil, ResNothing},
		{"same copy", []judged{{Name: old, Passed: true, Rank: 1, Points: 50}}, ResSame},
		{"old turned down", []judged{{Name: "Dune.Part.Two.2024.2160p.BluRay.REMUX-FGT", Passed: true, Rank: 1, Points: 80}, {Name: old, Passed: false, Why: "blocked group"}}, ResBetter},
		{"higher points", []judged{{Name: "Dune.Part.Two.2024.1080p.BluRay.x264-SPARKS", Passed: true, Rank: 1, Points: 80}, {Name: old, Passed: true, Rank: 2, Points: 50}}, ResBetter},
		{"lower quality, old not found", []judged{{Name: "Dune.Part.Two.2024.720p.WEBRip.x264-YTS", Passed: true, Rank: 1, Points: 10}}, ResWorse},
		{"the old app filed its copy first", []judged{{Name: "Dune.Part.Two.2024.720p.WEBRip.x264-YTS", Points: 90, Have: true}, {Name: "Dune.Part.Two.2024.1080p.WEB-DL.DDP5.1.H.264-NTb", Points: 10, Have: true}}, ResSame},
		{"only a lower one, and a copy is here", []judged{{Name: "Dune.Part.Two.2024.720p.WEBRip.x264-YTS", Points: 90, Have: true}}, ResWorse},
		{"the very copy that is here", []judged{{Name: old, Points: 50, Have: true}}, ResSame},
		{"same quality, other group", []judged{{Name: "Dune.Part.Two.2024.1080p.WEB-DL.DDP5.1.H.264-NTb", Passed: true, Rank: 1, Points: 10}}, ResSame},
	}
	for _, c := range cases {
		r := PracticeRow{OldName: old, OldQuality: "WEBDL-1080p"}
		scoreRow(&r, c.all)
		if r.Result != c.want {
			t.Errorf("%s: got %s (%s), want %s", c.name, r.Result, r.Why, c.want)
		}
	}
}

// A copy counts as one Angler would take only when nothing but the copy
// already in the library speaks against it.
func TestVerdictHave(t *testing.T) {
	fail := func(step string) any { return map[string]any{"step": step, "effect": "fail", "detail": step} }
	for _, c := range []struct {
		name    string
		points  float64
		reasons []any
		have    bool
	}{
		{"not better than the copy here", 0, []any{fail("better")}, true},
		{"no seeders either", 0, []any{fail("hard"), fail("better")}, false},
		{"another episode", 0, []any{fail("match")}, false},
		{"points that say never", -10000, []any{fail("better")}, false},
		{"passed", 5, []any{}, false},
	} {
		if j := verdictOf("x", map[string]any{"passed": c.name == "passed", "points": c.points, "reasons": c.reasons}); j.Have != c.have {
			t.Errorf("%s: have %v", c.name, j.Have)
		}
	}
}

func TestGrabRows(t *testing.T) {
	now := time.Now().UTC()
	recs := []map[string]any{
		{"eventType": "grabbed", "date": now.Format(time.RFC3339), "sourceTitle": "Show.S01.1080p.WEB-DL-GRP", "downloadId": "ABC",
			"series": map[string]any{"title": "Show", "tvdbId": float64(5), "seriesType": "anime"}, "episode": map[string]any{"seasonNumber": float64(1), "episodeNumber": float64(1)}},
		{"eventType": "grabbed", "date": now.Format(time.RFC3339), "sourceTitle": "Show.S01.1080p.WEB-DL-GRP", "downloadId": "ABC",
			"series": map[string]any{"title": "Show", "tvdbId": float64(5)}, "episode": map[string]any{"seasonNumber": float64(1), "episodeNumber": float64(2)}},
		{"eventType": "downloadFolderImported", "date": now.Format(time.RFC3339), "sourceTitle": "x"},
		{"eventType": "grabbed", "date": now.Add(-30 * 24 * time.Hour).Format(time.RFC3339), "sourceTitle": "Old.S01E01-GRP"},
	}
	rows := grabRows("sonarr", recs, now.Add(-practiceWeek))
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1 (a pack is one grab)", len(rows))
	}
	if rows[0].Kind != "anime" || rows[0].Key != "sonarr:abc" || rows[0].Episode != "Season 1 pack" {
		t.Fatalf("row = %+v", rows[0])
	}
}
