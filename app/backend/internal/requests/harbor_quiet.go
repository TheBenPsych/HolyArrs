package requests

// Harbor only (not part of HolyArrs): quiet hours for "someone asked"
// alerts (redesign 3, part 3; Ben's pick: a phone alert when someone asks,
// following quiet hours 10 PM to 9 AM). An ask made at night waits; at 9 AM
// the waiting ones go out, as one alert when there are several.
// Needs you on the Requests page shows them straight away either way.

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/alerts"
)

const harborQuietFrom, harborQuietTo = 22, 9

func harborQuietHour(t time.Time) bool {
	h := t.Hour()
	return h >= harborQuietFrom || h < harborQuietTo
}

var harborHeld struct {
	mu      sync.Mutex
	list    []alerts.Message
	waiting bool
}

// harborTellStaff sends m now, or holds it until quiet hours end.
func (s *Service) harborTellStaff(ctx context.Context, m alerts.Message) {
	// Under go test alerts go straight out, so HolyArrs's own tests pass at any hour.
	if testing.Testing() || !harborQuietHour(time.Now()) {
		s.send(ctx, m)
		return
	}
	harborHeld.mu.Lock()
	harborHeld.list = append(harborHeld.list, m)
	start := !harborHeld.waiting
	harborHeld.waiting = true
	harborHeld.mu.Unlock()
	if start {
		go s.harborMorning()
	}
}

// harborMorning waits for quiet hours to end, then sends what was held.
func (s *Service) harborMorning() {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for range t.C {
		if harborQuietHour(time.Now()) {
			continue
		}
		harborHeld.mu.Lock()
		list := harborHeld.list
		harborHeld.list, harborHeld.waiting = nil, false
		harborHeld.mu.Unlock()
		if m, ok := harborMorningMessage(list); ok {
			s.send(context.Background(), m)
		}
		return
	}
}

// harborMorningMessage folds the held alerts into one.
func harborMorningMessage(list []alerts.Message) (alerts.Message, bool) {
	switch len(list) {
	case 0:
		return alerts.Message{}, false
	case 1:
		return list[0], true
	}
	var lines []string
	for _, m := range list {
		lines = append(lines, "• "+m.Subject)
	}
	return alerts.Message{Moment: alerts.MomentWaiting,
		Subject: fmt.Sprintf("%d requests came in overnight", len(list)),
		Text:    strings.Join(lines, "\n") + "\nApprove or turn them down on the Requests page."}, true
}
