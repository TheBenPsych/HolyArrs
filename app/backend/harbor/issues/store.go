// Package issues is Harbor's Issues and Stats tabs on the Tower page (Ben
// said yes to all 8 pieces on 2026-12-17). Harbor counts, per hour, what
// keeps going wrong so nobody needs a log file or a browser recording:
//
//   - warnings and errors in Harbor's own log, the same message grouped
//     (the schedule pass timed out about 180 times on 2026-12-17);
//   - every call to an outside site: search sites, subtitle sites and info
//     sources (OpenSubtitles refused every call with 403 since setup);
//   - every Harbor page open in a browser: how fast it showed, how often it
//     asked Tower, and whether it froze or asked in a loop (Explore froze
//     Firefox on 2026-12-17);
//   - every finished Job and every schedule check, with how long it took.
//
// The counts are kept 30 days in harbor-issues.json in Harbor's config
// folder. Nothing here changes Tower, an app or a setting.
package issues

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// FileName is the counts file in Harbor's config folder.
const FileName = "harbor-issues.json"

const (
	keepHours  = 31 * 24
	maxSeries  = 2000
	maxLogKeys = 400
)

// series is one thing counted per hour: a site, a log message, a page, a
// job kind or a schedule check.
type series struct {
	Group  string            `json:"g"`           // site, log, page, job, check
	Kind   string            `json:"k"`           // site kind, log level, job kind
	Name   string            `json:"n"`           // plain name
	Sample string            `json:"s,omitempty"` // last log line, last error, loop route
	Extra  map[string]string `json:"x,omitempty"`
	First  time.Time         `json:"f"`
	// Last is when the newest problem happened (zero: never) and LastVer the
	// Harbor version then, so a problem that stops after an update reads
	// "Fixed in update".
	Last    time.Time                  `json:"l"`
	LastVer string                     `json:"v,omitempty"`
	Hours   map[int64]map[string]int64 `json:"h"`
}

type saved struct {
	Series map[string]*series   `json:"series"`
	Hidden map[string]time.Time `json:"hidden"`
}

// Service keeps the counts and answers the Issues and Stats routes.
type Service struct {
	// Dir is Harbor's config folder ("" keeps everything in memory).
	Dir string
	// Version is this Harbor's version.
	Version string
	// Now is the clock (nil: time.Now).
	Now func() time.Time
	// JobLabel names a Job kind in plain words (nil: the kind itself).
	JobLabel func(kind string) string
	// Extra reads what the counts cannot know: rested search sites and the
	// download numbers (nil: none). Set by main.
	Rested    func() []string
	Downloads func(since time.Time) Funnel

	mu      sync.Mutex
	loaded  bool
	d       saved
	dirty   bool
	reports reportGate
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func hourOf(t time.Time) int64 { return t.Unix() / 3600 }

// load reads the file once. The caller holds mu.
func (s *Service) load() {
	if s.loaded {
		return
	}
	s.loaded = true
	s.d = saved{Series: map[string]*series{}, Hidden: map[string]time.Time{}}
	if s.Dir == "" {
		return
	}
	b, err := os.ReadFile(filepath.Join(s.Dir, FileName))
	if err != nil {
		return
	}
	var in saved
	if json.Unmarshal(b, &in) != nil {
		return
	}
	for k, v := range in.Series {
		if v != nil && v.Hours != nil {
			s.d.Series[k] = v
		}
	}
	for k, v := range in.Hidden {
		s.d.Hidden[k] = v
	}
}

// Save writes the counts when they changed, dropping hours older than 31 days.
func (s *Service) Save() error {
	s.mu.Lock()
	s.load()
	if !s.dirty || s.Dir == "" {
		s.mu.Unlock()
		return nil
	}
	s.prune(s.now())
	b, err := json.Marshal(s.d)
	s.dirty = false
	s.mu.Unlock()
	if err != nil {
		return err
	}
	p := filepath.Join(s.Dir, FileName)
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// prune drops old hours, empty series and long-gone hides. The caller holds mu.
func (s *Service) prune(now time.Time) {
	oldest := hourOf(now) - keepHours
	for k, v := range s.d.Series {
		for h := range v.Hours {
			if h < oldest {
				delete(v.Hours, h)
			}
		}
		if len(v.Hours) == 0 {
			delete(s.d.Series, k)
		}
	}
	for k, until := range s.d.Hidden {
		if now.After(until) {
			delete(s.d.Hidden, k)
		}
	}
}

// bump adds n to field in this hour of the series key, making the series
// with mk when it is new. problem marks it as a problem moment. The caller
// holds mu.
func (s *Service) bump(key string, mk func() *series, field string, n int64, problem bool) *series {
	s.load()
	now := s.now()
	v := s.d.Series[key]
	if v == nil {
		s.roomFor(mk().Group)
		v = mk()
		v.First = now
		v.Hours = map[int64]map[string]int64{}
		s.d.Series[key] = v
	}
	h := hourOf(now)
	m := v.Hours[h]
	if m == nil {
		m = map[string]int64{}
		v.Hours[h] = m
	}
	m[field] += n
	if problem {
		v.Last, v.LastVer = now, s.Version
	}
	s.dirty = true
	return v
}

// top keeps the largest value of field in this hour. The caller holds mu.
func (v *series) top(now time.Time, field string, x int64) {
	m := v.Hours[hourOf(now)]
	if m != nil && x > m[field] {
		m[field] = x
	}
}

// roomFor makes room for one more series, dropping the quietest of the same
// group first. The caller holds mu.
func (s *Service) roomFor(group string) {
	count, total := 0, len(s.d.Series)
	for _, v := range s.d.Series {
		if v.Group == group {
			count++
		}
	}
	limit := maxSeries
	if group == "log" {
		limit = maxLogKeys
	}
	if count < limit && total < maxSeries {
		return
	}
	type kv struct {
		k string
		t time.Time
	}
	var all []kv
	for k, v := range s.d.Series {
		if v.Group == group || total >= maxSeries {
			t := v.Last
			if t.IsZero() {
				t = v.First
			}
			all = append(all, kv{k, t})
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].t.Before(all[j].t) })
	if len(all) > 0 {
		delete(s.d.Series, all[0].k)
	}
}

// sum adds field over the hours [from, to] (unix hours, both included).
func (v *series) sum(field string, from, to int64) int64 {
	var n int64
	for h, m := range v.Hours {
		if h >= from && h <= to {
			n += m[field]
		}
	}
	return n
}

// most is the largest value of field in one hour of [from, to].
func (v *series) most(field string, from, to int64) int64 {
	var n int64
	for h, m := range v.Hours {
		if h >= from && h <= to && m[field] > n {
			n = m[field]
		}
	}
	return n
}

// perHour is field for each of the last n hours, oldest first.
func (v *series) perHour(field string, last int64, n int) []int64 {
	out := make([]int64, n)
	for i := range n {
		if m := v.Hours[last-int64(n-1-i)]; m != nil {
			out[i] = m[field]
		}
	}
	return out
}

// clip keeps s short and on one line.
func clip(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
