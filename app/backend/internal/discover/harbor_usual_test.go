package discover

import (
	"testing"
	"time"
)

func TestHarborUsualTimes(t *testing.T) {
	air := time.Date(2026, 11, 2, 2, 0, 0, 0, time.UTC)
	week := 7 * 24 * time.Hour
	s := []harborUsualSample{
		{titleID: 1, anchor: air.Add(2 * week), arrived: air.Add(2*week + 3*time.Hour)},
		{titleID: 1, anchor: air.Add(week), arrived: air.Add(week + 2*time.Hour)},
		{titleID: 1, anchor: air, arrived: air.Add(4 * time.Hour)},
		// An old season fetched months later does not count.
		{titleID: 1, anchor: air.Add(-200 * 24 * time.Hour), arrived: air},
		// One arrival is not a pattern.
		{titleID: 2, anchor: air, arrived: air.Add(time.Hour)},
	}
	got := harborUsualTimes(s)
	if len(got) != 1 || got[0].TitleID != 1 || got[0].DelayMin != 180 || got[0].Samples != 3 {
		t.Fatalf("got %+v", got)
	}
}

func TestHarborAirAnchor(t *testing.T) {
	if a, ok := harborAirAnchor("2026-11-02T02:00:00.000000000Z", "2026-11-01", true); !ok || a.Hour() != 2 {
		t.Fatalf("timed: %v %v", a, ok)
	}
	if a, ok := harborAirAnchor("2026-11-02T00:00:00.000000000Z", "", false); !ok || a.Day() != 1 || a.Hour() != 0 {
		t.Fatalf("untimed: %v %v", a, ok)
	}
}
