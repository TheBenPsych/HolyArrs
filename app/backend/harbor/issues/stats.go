package issues

import (
	"sort"
	"strings"
	"time"
)

// Funnel is what happened to downloads in a time range (from History).
type Funnel struct {
	Sent     int64 `json:"sent"`
	Finished int64 `json:"finished"`
	Failed   int64 `json:"failed"`
	Imported int64 `json:"imported"`
	Refused  int64 `json:"refused"`
}

// SiteRow is one outside site on the Stats tab.
type SiteRow struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Label    string `json:"label"`
	Tries    int64  `json:"tries"`
	Worked   int64  `json:"worked"`
	Refused  int64  `json:"refused"`
	NoAnswer int64  `json:"no_answer"`
	Rested   int64  `json:"rested"`
	// Share is the share of tries that worked, 0-100 (-1: no tries).
	Share int `json:"share"`
}

// JobRow is one background job or schedule check.
type JobRow struct {
	Name   string  `json:"name"`
	Kind   string  `json:"kind"`
	Runs   int64   `json:"runs"`
	Failed int64   `json:"failed"`
	MaxS   float64 `json:"max_s"`
	AvgS   float64 `json:"avg_s"`
	// LimitS and Over: schedule checks only.
	LimitS float64 `json:"limit_s,omitempty"`
	Over   int64   `json:"over,omitempty"`
}

// PageRow is one Harbor page.
type PageRow struct {
	Name    string  `json:"name"`
	Path    string  `json:"path"`
	Opens   int64   `json:"opens"`
	LoadS   float64 `json:"load_s"`
	Asks    int64   `json:"asks"`
	PerOpen float64 `json:"asks_per_open"`
	Freezes int64   `json:"freezes"`
	Loops   int64   `json:"loops"`
}

// Stats is the Stats tab.
type Stats struct {
	Range     string    `json:"range"`
	Open      int       `json:"open"`
	NewToday  int       `json:"new_today"`
	LogErrors int64     `json:"log_errors"`
	LogTop    int64     `json:"log_top"`
	SitesOK   int       `json:"sites_ok"`
	SitesAll  int       `json:"sites_all"`
	Freezes   int64     `json:"freezes"`
	FreezeAt  string    `json:"freeze_page"`
	Sites     []SiteRow `json:"sites"`
	Jobs      []JobRow  `json:"jobs"`
	Checks    []JobRow  `json:"checks"`
	Pages     []PageRow `json:"pages"`
	Downloads Funnel    `json:"downloads"`
}

// RangeHours reads 24h, 7d or 30d (anything else: 24h).
func RangeHours(r string) (string, int) {
	switch r {
	case "7d":
		return r, 7 * 24
	case "30d":
		return r, 30 * 24
	}
	return "24h", 24
}

// StatsFor builds the Stats tab for the last n hours.
func (s *Service) StatsFor(r string) Stats {
	r, n := RangeHours(r)
	list := s.List()
	s.mu.Lock()
	now := s.now()
	h := hourOf(now)
	from, to := h-int64(n)+1, h
	out := Stats{Range: r, Open: list.Open, Sites: []SiteRow{}, Jobs: []JobRow{}, Checks: []JobRow{}, Pages: []PageRow{}}
	for _, is := range list.Issues {
		if is.State == "open" && now.Sub(is.First) < 24*time.Hour {
			out.NewToday++
		}
	}
	var topFreeze int64
	for key, v := range s.d.Series {
		switch v.Group {
		case "log":
			c := v.sum("n", from, to)
			out.LogErrors += c
			out.LogTop = max(out.LogTop, c)
		case "site":
			row := SiteRow{Name: v.Name, Kind: v.Kind, Label: kindWord(v.Kind), Tries: v.sum("tries", from, to), Worked: v.sum("worked", from, to),
				Refused: v.sum("refused", from, to), NoAnswer: v.sum("noanswer", from, to), Rested: v.sum("rested", from, to), Share: -1}
			if row.Tries == 0 && row.Rested == 0 {
				continue
			}
			if row.Tries > 0 {
				row.Share = int(row.Worked * 100 / row.Tries)
			}
			out.SitesAll++
			if row.Tries > 0 && row.Worked*2 >= row.Tries {
				out.SitesOK++
			}
			out.Sites = append(out.Sites, row)
		case "job":
			runs := v.sum("runs", from, to)
			if runs == 0 {
				continue
			}
			out.Jobs = append(out.Jobs, JobRow{Name: v.Name, Kind: v.Kind, Runs: runs, Failed: v.sum("failed", from, to),
				MaxS: float64(v.most("maxms", from, to)) / 1000, AvgS: float64(v.sum("summs", from, to)) / 1000 / float64(runs)})
		case "check":
			runs := v.sum("runs", from, to)
			if runs == 0 {
				continue
			}
			out.Checks = append(out.Checks, JobRow{Name: v.Name, Kind: v.Kind, Runs: runs, Over: v.sum("over", from, to),
				MaxS: float64(v.most("maxms", from, to)) / 1000, LimitS: float64(v.most("limitms", from, to)) / 1000})
		case "page":
			opens, asks := v.sum("opens", from, to), v.sum("asks", from, to)
			fz := v.sum("freezes", from, to)
			if opens == 0 && asks == 0 && fz == 0 {
				continue
			}
			row := PageRow{Name: v.Name, Path: strings.TrimPrefix(key, "page|"), Opens: opens, Asks: asks, Freezes: fz, Loops: v.sum("loops", from, to)}
			if opens > 0 {
				row.LoadS = float64(v.sum("loadms", from, to)) / 1000 / float64(opens)
				row.PerOpen = float64(asks) / float64(opens)
			}
			out.Freezes += fz
			if fz > topFreeze {
				topFreeze, out.FreezeAt = fz, v.Name
			}
			out.Pages = append(out.Pages, row)
		}
	}
	s.mu.Unlock()
	// Worst first: sites by share, jobs by fails then slowest, pages by freezes then slowest.
	sort.Slice(out.Sites, func(i, j int) bool {
		a, b := out.Sites[i], out.Sites[j]
		if a.Share != b.Share {
			return a.Share < b.Share
		}
		return a.Tries > b.Tries
	})
	sort.Slice(out.Jobs, func(i, j int) bool {
		a, b := out.Jobs[i], out.Jobs[j]
		if a.Failed != b.Failed {
			return a.Failed > b.Failed
		}
		return a.MaxS > b.MaxS
	})
	sort.Slice(out.Checks, func(i, j int) bool {
		return out.Checks[i].MaxS/max(out.Checks[i].LimitS, 1) > out.Checks[j].MaxS/max(out.Checks[j].LimitS, 1)
	})
	sort.Slice(out.Pages, func(i, j int) bool {
		a, b := out.Pages[i], out.Pages[j]
		if a.Freezes+a.Loops != b.Freezes+b.Loops {
			return a.Freezes+a.Loops > b.Freezes+b.Loops
		}
		return a.LoadS > b.LoadS
	})
	if s.Downloads != nil {
		out.Downloads = s.Downloads(now.Add(-time.Duration(n) * time.Hour))
	}
	return out
}
