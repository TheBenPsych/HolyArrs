package jobs

// Harbor only (gap check N1, Ben said yes 2026-12-17). The schedules pass
// runs every minute and first asks each schedule's quick check ("is there
// anything to do?"). All checks shared the pass's one minute, so a single
// slow check made the whole pass fail with "context deadline exceeded" (about
// 180 times on 2026-12-17) and every schedule behind it started late.
//
// Each check now gets its own short limit. A check that runs out is named in
// the log and its job is queued anyway (the job does the real work and finds
// out for itself whether there is anything to do), as for a failed check.
// A check that goes on past its limit, until the pass itself has ended, is
// named in the log too: the pass can no longer queue its job.

import (
	"context"
	"fmt"
	"log"
	"time"
)

// harborProbeLimit is how long one schedule's check may take.
var harborProbeLimit = 20 * time.Second

func harborLimitedProbe(ctx context.Context, kind string, probe ScheduleProbe, now time.Time) (bool, any, error) {
	pctx, cancel := context.WithTimeout(ctx, harborProbeLimit)
	defer cancel()
	began := time.Now()
	needed, prepared, err := safeScheduleProbe(pctx, probe, now)
	took := time.Since(began)
	over := took >= harborProbeLimit
	// The app stopping also ends the pass; a check cut short by that is no fault.
	harborProbeDone(kind, took, harborProbeLimit, over || ctx.Err() == nil)
	switch {
	case over && ctx.Err() != nil:
		log.Printf("jobs: schedule %s: its check took %s (limit %s) and the schedules pass ended without it", kind, took.Round(time.Second), harborProbeLimit)
	case over:
		log.Printf("jobs: schedule %s: its check took %s (limit %s), so the job was queued without it", kind, took.Round(time.Second), harborProbeLimit)
		if err == nil {
			err = fmt.Errorf("schedule %s: check took longer than %s", kind, harborProbeLimit)
		}
	}
	return needed, prepared, err
}
