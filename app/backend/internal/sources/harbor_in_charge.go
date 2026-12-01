package sources

// Harbor only (not part of HolyArrs): the switch-over gate (fixer pick 3).
// Until an old app is switched over, it still gets that kind of title
// (Radarr movies, Sonarr shows, Lidarr music) and Harbor must not download
// the same things beside it. So Harbor's own searches, its feed and every
// pick only go ahead for the kinds Harbor is in charge of. "Show only"
// searches (Choose a copy, the practice score) still run: they never send.

import (
	"context"
	"fmt"
)

// HarborInCharge says Harbor gets a kind of title itself now ("movie",
// "show", "artist"). Nil (upstream HolyArrs, and tests) means yes.
var HarborInCharge func(kind string) bool

// oldAppFor names the old app that still gets a kind.
func oldAppFor(kind string) string {
	switch kind {
	case "show":
		return "Sonarr"
	case "artist":
		return "Lidarr"
	}
	return "Radarr"
}

func inChargeOf(kind string) bool {
	if HarborInCharge == nil {
		return true
	}
	if kind != "show" && kind != "artist" {
		kind = "movie"
	}
	return HarborInCharge(kind)
}

// notInChargeErr is an ErrBusy, so callers that skip a busy Slot skip it.
func notInChargeErr(kind string) error {
	return fmt.Errorf("%w: %s still gets these until it is switched over to Harbor (Tower › Switch-over)", ErrBusy, oldAppFor(kind))
}

// slotKindGate refuses picks for Slots of a kind Harbor isn't in charge of.
func (s *Searcher) slotKindGate(ctx context.Context, slotIDs []int64) error {
	if HarborInCharge == nil {
		return nil
	}
	for _, id := range slotIDs {
		var kind string
		err := s.Store.Read().QueryRowContext(ctx, `SELECT t.kind FROM slots s JOIN items i ON i.id = s.item_id JOIN titles t ON t.id = i.title_id WHERE s.id = ?`, id).Scan(&kind)
		if err == nil && !inChargeOf(kind) {
			return notInChargeErr(kind)
		}
	}
	return nil
}
