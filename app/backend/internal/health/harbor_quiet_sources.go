package health

// Harbor only (gap check N5, Ben said yes 2026-12-17).
//
// A search site a person paused can't be searched, so a warning that it
// can't be reached helps nobody. On Tower the first set of sites linked from
// Prowlarr stayed paused and each kept a warning for two weeks, which buried
// the one real warning of the day. Paused sites give no warning now.
//
// Health messages also said "HolyArrs"; this app is called Harbor.

import (
	"strings"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
)

// harborQuietSource says a Source's trouble is not worth a warning.
func harborQuietSource(s domain.Source) bool {
	return s.State == "paused"
}

// harborWords puts Harbor's name in the messages, in place.
func harborWords(rs []Result) {
	for i := range rs {
		rs[i].Message = strings.ReplaceAll(rs[i].Message, "HolyArrs", "Harbor")
	}
}
