package jobs

import (
	"context"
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
