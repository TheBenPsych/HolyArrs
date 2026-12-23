package manga

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Glowfin's manga requests (Glowfin Requests > Manga). Glowfin and Harbor
// share the manga folder, so they talk through two small files instead of
// an API key:
//
//   - Manga/.harbor/asks.json is Glowfin's: the manga Ben said yes to, with
//     its names, MyAnimeList's first and AniList's after. Harbor only reads it.
//   - Manga/.harbor/asks-done.json is Harbor's: what happened to each one
//     (got it and following, couldn't find it on any site, or trouble).
//     Glowfin only reads it.
//
// Each ask is handled once, unless a site or the engine was silent
// (asks_try.go). Harbor looks for it on every switched-on site
// under each of its names, takes the copy whose name matches, and gets it
// exactly like pressing Get on the Manga page (official site first, one copy
// of each chapter, new chapters four times a day after that).

// Ask is one manga Glowfin wants.
type Ask struct {
	ID      string   `json:"id"`
	AniList int      `json:"anilist,omitempty"`
	MAL     int      `json:"mal,omitempty"`
	Title   string   `json:"title"`
	Titles  []string `json:"titles,omitempty"`
	Asked   string   `json:"asked,omitempty"`
}

// AskDone is what Harbor did with an ask.
type AskDone struct {
	ID string `json:"id"`
	// State is got, notfound or trouble.
	State  string `json:"state"`
	Shelf  string `json:"shelf,omitempty"`
	Site   string `json:"site,omitempty"`
	Queued int    `json:"queued,omitempty"`
	Total  int    `json:"total,omitempty"`
	Note   string `json:"note,omitempty"`
	Tries  int    `json:"tries,omitempty"`
	At     string `json:"at"`
	// Next is when a trouble ask is tried again (RFC 3339).
	Next string `json:"next,omitempty"`
	// Why is empty (no chapters yet) or silent (sites not answering), so
	// Glowfin can say it in its own words.
	Why string `json:"why,omitempty"`
}

func (l Librarian) asksFile() string { return filepath.Join(l.Library, ".harbor", "asks.json") }
func (l Librarian) asksDoneFile() string {
	return filepath.Join(l.Library, ".harbor", "asks-done.json")
}

func (l Librarian) loadAsks() []Ask {
	var out []Ask
	if b, err := os.ReadFile(l.asksFile()); err == nil {
		_ = json.Unmarshal(b, &out)
	}
	return out
}

func (l Librarian) loadAsksDone() map[string]AskDone {
	var list []AskDone
	if b, err := os.ReadFile(l.asksDoneFile()); err == nil {
		_ = json.Unmarshal(b, &list)
	}
	m := map[string]AskDone{}
	for _, d := range list {
		m[d.ID] = d
	}
	return m
}

func (l Librarian) saveAsksDone(m map[string]AskDone) error {
	list := make([]AskDone, 0, len(m))
	for _, d := range m {
		list = append(list, d)
	}
	p := l.asksDoneFile()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(list, "", "  ")
	tmp := p + ".part"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// askNames is every name to look under, the main one first, at most four.
func askNames(a Ask) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range append([]string{a.Title}, a.Titles...) {
		t = strings.TrimSpace(t)
		if k := TitleKey(t); k != "" && !seen[k] {
			seen[k] = true
			out = append(out, t)
		}
		if len(out) == 4 {
			break
		}
	}
	return out
}

// pickHits are the search hits that are really this manga: their name matches
// one of the ask's names. An official copy goes first, then the most sites.
func pickHits(hits []Hit, names []string) []Hit {
	keys := map[string]bool{}
	for _, n := range names {
		keys[TitleKey(n)] = true
	}
	var out []Hit
	for _, h := range hits {
		if keys[TitleKey(h.Title)] && len(h.On) > 0 {
			out = append(out, h)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Official != out[j].Official {
			return out[i].Official
		}
		return len(out[i].On) > len(out[j].On)
	})
	return out
}

// searcher is the part of the engine asks need (a pretend one in tests).
type searcher interface {
	Search(ctx context.Context, q string, rules SiteRules) (SearchResult, error)
}

// HandleAsks works through Glowfin's new asks, a few at a time.
func (s *Service) HandleAsks(ctx context.Context) {
	if s == nil || s.Engine == "" {
		return
	}
	s.handleAsks(ctx, Engine{URL: s.Engine}, func(ctx context.Context, title string, on []Found) GetResult {
		return s.Get(ctx, title, on)
	})
}

const maxAsksPerRound = 3

func (s *Service) handleAsks(ctx context.Context, eng searcher, get func(context.Context, string, []Found) GetResult) {
	s.askMu.Lock()
	defer s.askMu.Unlock()
	asks := s.Lib.loadAsks()
	if len(asks) == 0 {
		return
	}
	done := s.Lib.loadAsksDone()
	s.fmu.Lock()
	rules := s.Lib.loadSiteRules()
	following := s.Lib.loadFollowed()
	s.fmu.Unlock()
	handled := 0
	for _, a := range asks {
		if a.ID == "" || strings.TrimSpace(a.Title) == "" {
			continue
		}
		if d, ok := done[a.ID]; ok && (d.State != "trouble" || d.Tries >= askTries || notYet(d.Next)) {
			continue
		}
		if handled >= maxAsksPerRound || ctx.Err() != nil {
			break
		}
		handled++
		done[a.ID] = tryAsk(ctx, eng, get, a, done[a.ID].Tries, rules, following)
	}
	if handled > 0 {
		_ = s.Lib.saveAsksDone(done)
	}
}

// followedAs is the followed title that matches one of names.
func followedAs(list []Followed, names []string) (Followed, bool) {
	keys := map[string]bool{}
	for _, n := range names {
		keys[TitleKey(n)] = true
	}
	for _, f := range list {
		if keys[TitleKey(f.Title)] {
			return f, true
		}
		for _, o := range f.On {
			if keys[TitleKey(o.Title)] {
				return f, true
			}
		}
	}
	return Followed{}, false
}
