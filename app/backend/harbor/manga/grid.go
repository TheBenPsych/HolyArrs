package manga

import (
	"context"
	"math"
	"net/http"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// The manga page in the new look (Ben 2026-11-30): a chapter grid showing
// where each chapter came from, the gaps another site filled, and (from
// Glowfin) where Ben is reading. Also when the next chapter usually comes,
// for the Calendar, and the newest chapters of followed titles, for Home.

// GridChapter is one chapter in the grid.
type GridChapter struct {
	Number   float64 `json:"number"`
	Label    string  `json:"label"`
	Source   string  `json:"source"`
	Official bool    `json:"official"`
	Main     bool    `json:"main"`
	New      bool    `json:"new"`
	Title    string  `json:"title,omitempty"`
}

// SourceCount is how many chapters came from one site.
type SourceCount struct {
	Source   string `json:"source"`
	Chapters int    `json:"chapters"`
	Main     bool   `json:"main"`
}

// Grid is one series' chapter grid.
type Grid struct {
	Title     string        `json:"title"`
	Chapters  []GridChapter `json:"chapters"`
	Missing   []string      `json:"missing"`
	Sources   []SourceCount `json:"sources"`
	Total     int           `json:"total,omitempty"`
	Following bool          `json:"following"`
	Sites     []string      `json:"sites"`
	Checked   string        `json:"checked,omitempty"`
	Usual     string        `json:"usual,omitempty"`
	Next      string        `json:"next,omitempty"`
	Volumes   int           `json:"volumes"`
}

// SeriesGrid reads one series from the shelf.
func (s *Service) SeriesGrid(title string, now time.Time) (Grid, bool) {
	sf := readSeries(filepath.Join(s.Lib.Library, SafeName(title), "series.json"))
	if sf.Title == "" && len(sf.Chapters) == 0 && len(sf.Volumes) == 0 {
		return Grid{}, false
	}
	g := Grid{Title: title, Chapters: []GridChapter{}, Missing: []string{}, Sources: []SourceCount{}, Sites: []string{}, Total: sf.Total, Volumes: len(sf.Volumes)}
	if sf.Title != "" {
		g.Title = sf.Title
	}
	count := map[string]int{}
	for _, c := range sf.Chapters {
		count[c.Source]++
	}
	main := ""
	for src, n := range count {
		if n > count[main] || (n == count[main] && src < main) {
			main = src
		}
	}
	for src, n := range count {
		g.Sources = append(g.Sources, SourceCount{Source: src, Chapters: n, Main: src == main})
	}
	sort.Slice(g.Sources, func(i, j int) bool { return g.Sources[i].Chapters > g.Sources[j].Chapters })
	have := map[int]bool{}
	for _, c := range sf.Chapters {
		g.Chapters = append(g.Chapters, GridChapter{Number: c.Number, Label: numKey(c.Number), Source: c.Source, Official: c.Official, Main: c.Source == main, New: isNew(c, now), Title: c.Title})
		if c.Number == math.Trunc(c.Number) {
			have[int(c.Number)] = true
		}
	}
	sort.Slice(g.Chapters, func(i, j int) bool { return g.Chapters[i].Number < g.Chapters[j].Number })
	if n := len(g.Chapters); n > 0 {
		first, last := int(math.Max(1, math.Floor(g.Chapters[0].Number))), int(g.Chapters[n-1].Number)
		for i := first; i <= last && len(g.Missing) < 300; i++ {
			if !have[i] {
				g.Missing = append(g.Missing, numKey(float64(i)))
			}
		}
	}
	s.fmu.Lock()
	for _, f := range s.Lib.loadFollowed() {
		if TitleKey(f.Title) == TitleKey(title) || TitleKey(f.Title) == TitleKey(g.Title) {
			g.Following, g.Checked = true, f.Checked
			for _, o := range f.On {
				if !contains(g.Sites, o.Site) {
					g.Sites = append(g.Sites, o.Site)
				}
			}
		}
	}
	s.fmu.Unlock()
	g.Usual, g.Next = usual(sf.Chapters, now)
	return g, true
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

// usual works out the weekday new chapters usually arrive on and when the
// next one is due, from when the last chapters arrived on the shelf.
func usual(chs []SeriesEntry, now time.Time) (string, string) {
	var at []time.Time
	for _, c := range chs {
		if t, err := time.Parse(time.RFC3339, c.Added); err == nil && now.Sub(t) < 120*24*time.Hour {
			at = append(at, t.Local())
		}
	}
	if len(at) < 3 {
		return "", ""
	}
	sort.Slice(at, func(i, j int) bool { return at[i].Before(at[j]) })
	// Chapters that arrived together (a catch-up) count once.
	var days []time.Time
	for _, t := range at {
		if len(days) == 0 || t.Sub(days[len(days)-1]) > 36*time.Hour {
			days = append(days, t)
		}
	}
	if len(days) < 3 {
		return "", ""
	}
	byDay := map[time.Weekday]int{}
	for _, d := range days {
		byDay[d.Weekday()]++
	}
	best, n := time.Sunday, -1
	for d, c := range byDay {
		if c > n || (c == n && d < best) {
			best, n = d, c
		}
	}
	gaps := make([]float64, 0, len(days)-1)
	for i := 1; i < len(days); i++ {
		gaps = append(gaps, days[i].Sub(days[i-1]).Hours()/24)
	}
	sort.Float64s(gaps)
	gap := gaps[len(gaps)/2]
	words := ""
	switch {
	case n*2 >= len(days) && gap < 10:
		words = "usually " + best.String() + "s"
	case gap < 10:
		words = "about every week"
	case gap < 20:
		words = "about every two weeks"
	default:
		words = "about once a month"
	}
	next := days[len(days)-1].Add(time.Duration(math.Round(gap)) * 24 * time.Hour)
	if n*2 >= len(days) && gap < 10 {
		for next.Weekday() != best {
			next = next.Add(24 * time.Hour)
		}
	}
	for next.Before(now.Add(-24 * time.Hour)) {
		next = next.Add(time.Duration(math.Max(7, math.Round(gap))) * 24 * time.Hour)
	}
	return words, next.Format("2006-01-02")
}

// Coming is one followed title's next chapter, for the Calendar.
type Coming struct {
	Title   string `json:"title"`
	Chapter string `json:"chapter"`
	Date    string `json:"date"`
	Usual   string `json:"usual"`
}

// ComingUp lists when each followed title's next chapter is due.
func (s *Service) ComingUp(now time.Time) []Coming {
	out := []Coming{}
	if s == nil {
		return out
	}
	s.fmu.Lock()
	list := s.Lib.loadFollowed()
	s.fmu.Unlock()
	for _, f := range list {
		g, ok := s.SeriesGrid(f.Title, now)
		if !ok || g.Next == "" || len(g.Chapters) == 0 {
			continue
		}
		last := g.Chapters[len(g.Chapters)-1].Number
		out = append(out, Coming{Title: g.Title, Chapter: numKey(math.Floor(last) + 1), Date: g.Next, Usual: g.Usual})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	return out
}

// NewChapter is the newest chapter of a followed title.
type NewChapter struct {
	Title   string
	Chapter string
	Source  string
	At      time.Time
	Count   int
}

// NewChapters lists followed titles that got chapters since a time, newest first.
func (s *Service) NewChapters(since time.Time) []NewChapter {
	out := []NewChapter{}
	if s == nil {
		return out
	}
	s.fmu.Lock()
	list := s.Lib.loadFollowed()
	s.fmu.Unlock()
	for _, f := range list {
		sf := readSeries(filepath.Join(s.Lib.Library, SafeName(f.Title), "series.json"))
		var nc NewChapter
		for _, c := range sf.Chapters {
			t, err := time.Parse(time.RFC3339, c.Added)
			if err != nil || t.Before(since) {
				continue
			}
			nc.Count++
			if t.After(nc.At) || (t.Equal(nc.At) && numKey(c.Number) > nc.Chapter) {
				nc.At, nc.Chapter, nc.Source = t, numKey(c.Number), c.Source
			}
		}
		if nc.Count > 0 {
			nc.Title = f.Title
			out = append(out, nc)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	return out
}

// FollowingTitles lists the titles the lane keeps up with.
func (s *Service) FollowingTitles() []string {
	out := []string{}
	if s == nil {
		return out
	}
	s.fmu.Lock()
	defer s.fmu.Unlock()
	for _, f := range s.Lib.loadFollowed() {
		out = append(out, f.Title)
	}
	return out
}

// SearchCount asks every allowed site for a title and says how many titles
// were found (the switch-over check's nightly pretend ask).
func (s *Service) SearchCount(ctx context.Context, q string) (int, error) {
	if s == nil || s.Engine == "" {
		return 0, errEngineOff
	}
	s.fmu.Lock()
	rules := s.Lib.loadSiteRules()
	s.fmu.Unlock()
	res, err := Engine{URL: s.Engine}.Search(ctx, q, rules)
	if err != nil {
		return 0, err
	}
	return len(res.Hits), nil
}

type engineOff struct{}

func (engineOff) Error() string { return "the manga engine is not connected" }

var errEngineOff error = engineOff{}

func (s *Service) gridRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /api/v1/harbor/manga/series", func(w http.ResponseWriter, r *http.Request) {
		title := strings.TrimSpace(r.URL.Query().Get("title"))
		if s == nil || title == "" {
			writeJSON2(w, http.StatusNotFound, map[string]string{"error": "That manga isn't on the shelf."})
			return
		}
		g, ok := s.SeriesGrid(title, time.Now())
		if !ok {
			writeJSON2(w, http.StatusNotFound, map[string]string{"error": "That manga isn't on the shelf."})
			return
		}
		writeJSON2(w, http.StatusOK, g)
	})
	m.HandleFunc("GET /api/v1/harbor/manga/coming", func(w http.ResponseWriter, r *http.Request) {
		writeJSON2(w, http.StatusOK, map[string]any{"coming": s.ComingUp(time.Now())})
	})
}
