package outbound

// Harbor only (Issues and Stats, Ben said yes 2026-12-17): every call to an
// outside service already passes Begin and Finish here, so this is the one
// place that sees whether each search site, subtitle site and info source
// answered. Harbor's issues package counts them; nothing else changes.

import "sync/atomic"

// HarborResult is one finished call (or one call skipped while the service
// rests) as Harbor's Stats see it.
type HarborResult struct {
	Kind, Name string
	Outcome    Outcome
	// Status is the service's HTTP answer when the caller told it (0 when not).
	Status int
	// Rested: the call was not made because the service is resting.
	Rested bool
}

var harborSeen atomic.Pointer[func(HarborResult)]

// HarborWatch hands every result to f (nil stops it). f must be quick.
func HarborWatch(f func(HarborResult)) {
	if f == nil {
		harborSeen.Store(nil)
		return
	}
	harborSeen.Store(&f)
}

func harborNote(r HarborResult) {
	if p := harborSeen.Load(); p != nil && r.Kind != "" {
		(*p)(r)
	}
}

// HarborStatus tells Harbor's Stats the service's HTTP answer, so a refusal
// (401, 403) is told apart from an ordinary "not found". Call it before Finish.
func (o *Operation) HarborStatus(code int) {
	if o != nil {
		o.status = code
	}
}
