package jobs

import (
	"bytes"
	"context"
	"log"
	"os"
	"strings"
	"testing"
	"time"
)

func TestHarborLimitedProbeStopsASlowCheck(t *testing.T) {
	old := harborProbeLimit
	harborProbeLimit = 30 * time.Millisecond
	defer func() { harborProbeLimit = old }()
	slow := func(ctx context.Context, _ time.Time) (bool, any, error) {
		<-ctx.Done()
		return false, nil, nil
	}
	began := time.Now()
	_, _, err := harborLimitedProbe(context.Background(), "slow_kind", slow, time.Now())
	if err == nil {
		t.Fatal("a check over its limit must come back as failed, so its job is queued anyway")
	}
	if time.Since(began) > time.Second {
		t.Fatal("the slow check was not stopped at its limit")
	}
	quick := func(context.Context, time.Time) (bool, any, error) { return true, "x", nil }
	if needed, prepared, err := harborLimitedProbe(context.Background(), "quick", quick, time.Now()); !needed || prepared != "x" || err != nil {
		t.Fatalf("a quick check passes through unchanged, got %v %v %v", needed, prepared, err)
	}
}

// A check that ignores its limit outlives the pass. It must still be named and
// counted, or a schedule that never runs leaves no trace of which one it is.
func TestHarborLimitedProbeNamesACheckThatOutlivesThePass(t *testing.T) {
	old := harborProbeLimit
	harborProbeLimit = 10 * time.Millisecond
	defer func() { harborProbeLimit = old }()
	var said bytes.Buffer
	log.SetOutput(&said)
	defer log.SetOutput(os.Stderr)
	pass, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	stubborn := func(context.Context, time.Time) (bool, any, error) {
		time.Sleep(60 * time.Millisecond)
		return false, nil, nil
	}
	_, _, _ = harborLimitedProbe(pass, "stubborn_kind", stubborn, time.Now())
	if !strings.Contains(said.String(), "stubborn_kind") {
		t.Fatalf("the log does not name the check: %q", said.String())
	}
}
