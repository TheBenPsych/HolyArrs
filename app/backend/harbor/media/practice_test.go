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
