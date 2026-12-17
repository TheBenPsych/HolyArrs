package jobs

// Harbor only (Issues and Stats, Ben said yes 2026-12-17): each finished Job
// and each schedule check is handed to Harbor's issues package, so the Stats
// tab can show how long each job takes and which one keeps failing.

import (
	"sync/atomic"
	"time"
)

// HarborJob is one finished Job or one schedule check.
type HarborJob struct {
	Kind  string
	Took  time.Duration
	Error string
	// Check: a schedule's quick check, not a Job. Limit is its time limit.
	Check bool
	Limit time.Duration
}

var harborJobs atomic.Pointer[func(HarborJob)]

// HarborWatch hands every finished Job and schedule check to f; nil stops it.
func HarborWatch(f func(HarborJob)) {
	if f == nil {
		harborJobs.Store(nil)
		return
	}
	harborJobs.Store(&f)
}

func harborJobDone(kind string, took time.Duration, err error, cancelled bool) {
	p := harborJobs.Load()
	if p == nil || cancelled {
		return
	}
	j := HarborJob{Kind: kind, Took: took}
	if err != nil {
		j.Error = err.Error()
	}
	(*p)(j)
}

func harborProbeDone(kind string, took, limit time.Duration, counts bool) {
	p := harborJobs.Load()
	if p == nil || !counts {
		return
	}
	(*p)(HarborJob{Kind: kind, Took: took, Check: true, Limit: limit})
}
