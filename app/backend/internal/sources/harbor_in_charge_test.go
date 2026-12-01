package sources

import (
	"errors"
	"testing"
)

func TestHarborInChargeGate(t *testing.T) {
	old := HarborInCharge
	defer func() { HarborInCharge = old }()
	HarborInCharge = nil
	if !inChargeOf("movie") {
		t.Fatal("no gate must let everything through")
	}
	HarborInCharge = func(kind string) bool { return kind == "movie" }
	if !inChargeOf("movie") || inChargeOf("show") || inChargeOf("artist") {
		t.Fatal("gate must follow HarborInCharge")
	}
	if !inChargeOf("") {
		t.Fatal("a title with no kind is a movie")
	}
	if err := notInChargeErr("show"); !errors.Is(err, ErrBusy) {
		t.Fatal("the gate's error must be an ErrBusy so callers skip the Slot")
	}
}
