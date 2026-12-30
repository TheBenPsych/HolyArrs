package mediafiles

import (
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/releasename"
)

func TestHarborSpecialNumberedAfterItsSeason(t *testing.T) {
	eps := []EpisodeRef{
		{ItemID: 1, Season: 0, Episode: 1, Name: "Christmas Special", AirDay: "2026-12-26"},
		{ItemID: 2, Season: 1, Episode: 1, Name: "Episode 1", AirDay: "2024-09-25"},
		{ItemID: 3, Season: 2, Episode: 1, Name: "Episode 1", AirDay: "2026-11-01"},
	}
	for name, want := range map[string]int64{
		"Ludwig S02E00 Christmas Special 2026 1080p WEB H264-OUTPOST31":    1,
		"Ludwig.S02E00.Christmas.Special.2026.1080p.HEVC.x265-MeGusta":     1,
		"Ludwig S02E00 Christmas Special 1080p WEB H264-OUTPOST31":         1,
		"Ludwig S02E00 Christmas Special 2024 1080p WEB H264-OUTPOST31":    0,
		"Ludwig S02E00 Behind The Scenes Special 1080p WEB H264-OUTPOST31": 0,
		"Ludwig S02E00 1080p WEB H264-OUTPOST31":                           0,
	} {
		p := releasename.Parse(name, releasename.Hints{Show: true})
		got, why := MatchEpisodes(p, "aired", eps)
		if want == 0 && len(got) != 0 || want != 0 && (len(got) != 1 || got[0].ItemID != want) {
			t.Errorf("%s: got %v (%s), kind %s, show %+v", name, got, why, p.Kind.Value, p.Show)
		}
	}
	// Two specials with one name: nothing is guessed.
	eps = append(eps, EpisodeRef{ItemID: 4, Season: 0, Episode: 2, Name: "Christmas Special", AirDay: "2025-12-25"})
	p := releasename.Parse("Ludwig S02E00 Christmas Special 1080p WEB H264-OUTPOST31", releasename.Hints{Show: true})
	if got, _ := MatchEpisodes(p, "aired", eps); len(got) != 0 {
		t.Errorf("two specials share the name, got %v", got)
	}
}
