package tower

import (
	"strconv"
	"strings"
	"time"
)

// nextCron is the next time a five-field cron line ("40 3 * * *") runs after
// now, looking up to 40 days ahead. It understands *, numbers, lists (1,15),
// ranges (1-5) and steps (*/2). ok is false for an empty or odd line.
func nextCron(line string, now time.Time) (time.Time, bool) {
	f := strings.Fields(line)
	if len(f) < 5 {
		return time.Time{}, false
	}
	mins, ok1 := cronField(f[0], 0, 59)
	hours, ok2 := cronField(f[1], 0, 23)
	doms, ok3 := cronField(f[2], 1, 31)
	months, ok4 := cronField(f[3], 1, 12)
	dows, ok5 := cronField(f[4], 0, 7)
	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 {
		return time.Time{}, false
	}
	if dows[7] {
		dows[0] = true
	}
	domAny, dowAny := f[2] == "*", f[4] == "*"
	t := now.Truncate(time.Minute).Add(time.Minute)
	end := now.Add(40 * 24 * time.Hour)
	for t.Before(end) {
		if !months[int(t.Month())] {
			t = time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, t.Location())
			continue
		}
		dayOK := doms[t.Day()] && dows[int(t.Weekday())]
		if !domAny && !dowAny {
			dayOK = doms[t.Day()] || dows[int(t.Weekday())]
		}
		if !dayOK {
			t = time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location())
			continue
		}
		if !hours[t.Hour()] {
			t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour()+1, 0, 0, 0, t.Location())
			continue
		}
		if mins[t.Minute()] {
			return t, true
		}
		t = t.Add(time.Minute)
	}
	return time.Time{}, false
}

func cronField(s string, lo, hi int) (map[int]bool, bool) {
	out := map[int]bool{}
	for _, part := range strings.Split(s, ",") {
		step := 1
		if a, b, found := strings.Cut(part, "/"); found {
			n, err := strconv.Atoi(b)
			if err != nil || n < 1 {
				return nil, false
			}
			part, step = a, n
		}
		from, to := lo, hi
		switch {
		case part == "*":
		case strings.Contains(part, "-"):
			a, b, _ := strings.Cut(part, "-")
			x, err1 := strconv.Atoi(a)
			y, err2 := strconv.Atoi(b)
			if err1 != nil || err2 != nil {
				return nil, false
			}
			from, to = x, y
		default:
			x, err := strconv.Atoi(part)
			if err != nil {
				return nil, false
			}
			from, to = x, x
			if step > 1 {
				to = hi
			}
		}
		if from < lo || to > hi || from > to {
			return nil, false
		}
		for v := from; v <= to; v += step {
			out[v] = true
		}
	}
	return out, true
}
