package requests

import (
	"testing"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/alerts"
)

func TestHarborQuietHour(t *testing.T) {
	at := func(h int) time.Time { return time.Date(2026, 12, 1, h, 30, 0, 0, time.Local) }
	for h, want := range map[int]bool{21: false, 22: true, 23: true, 0: true, 8: true, 9: false, 14: false} {
		if harborQuietHour(at(h)) != want {
			t.Fatalf("%d:30 quiet should be %v", h, want)
		}
	}
}

func TestHarborMorningMessage(t *testing.T) {
	if _, ok := harborMorningMessage(nil); ok {
		t.Fatal("nothing held, nothing sent")
	}
	one := alerts.Message{Moment: alerts.MomentWaiting, Subject: "Sam asked for Dune"}
	if m, ok := harborMorningMessage([]alerts.Message{one}); !ok || m.Subject != one.Subject {
		t.Fatalf("one: %+v", m)
	}
	m, ok := harborMorningMessage([]alerts.Message{one, {Subject: "Mia asked for GNX"}})
	if !ok || m.Subject != "2 requests came in overnight" || m.Moment != alerts.MomentWaiting {
		t.Fatalf("two: %+v", m)
	}
}
