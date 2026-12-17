package logs

// Harbor only (Issues and Stats, Ben said yes 2026-12-17): every warning and
// error written to Harbor's log is also handed to Harbor's issues package,
// which counts the same message per hour. On 2026-12-17 "schedules pass
// failed" was written about 180 times and only the log file knew.

import "sync/atomic"

var harborLines atomic.Pointer[func(level, text string)]

// HarborWatch hands every warning and error line (already masked) to f; nil
// stops it. f must be quick and must not write to the log.
func HarborWatch(f func(level, text string)) {
	if f == nil {
		harborLines.Store(nil)
		return
	}
	harborLines.Store(&f)
}

func harborSeeLine(s string) {
	p := harborLines.Load()
	if p == nil {
		return
	}
	ln := parse(s)
	if ln.Level == Info {
		return
	}
	(*p)(ln.Level, ln.Text)
}
