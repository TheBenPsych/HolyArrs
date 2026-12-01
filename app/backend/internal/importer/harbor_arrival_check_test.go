package importer

import (
	"strings"
	"testing"
)

func TestWayOffWhy(t *testing.T) {
	cases := []struct {
		secs, minutes int
		off           bool
	}{
		{120 * 60, 120, false},
		{100 * 60, 120, false}, // a small difference is fine
		{60 * 60, 120, true},   // half the movie
		{250 * 60, 120, true},  // over twice as long
		{5 * 60, 10, false},    // shorts are skipped
		{0, 120, false},        // unknown length
	}
	for _, c := range cases {
		why := wayOffWhy(c.secs, c.minutes)
		if (why != "") != c.off {
			t.Errorf("%d s for %d min: %q", c.secs, c.minutes, why)
		}
		if why != "" && !strings.HasSuffix(why, ArrivalMark) {
			t.Errorf("reason must end with the mark: %q", why)
		}
	}
}

func TestSpotSpots(t *testing.T) {
	got := spotSpots(7200)
	if len(got) != 3 || got[0] != 30 || got[1] != 3600 || got[2] != 7200-600 {
		t.Fatalf("spots %v", got)
	}
	if s := spotSpots(40); len(s) != 1 || s[0] != 0 {
		t.Fatalf("short spots %v", s)
	}
}
