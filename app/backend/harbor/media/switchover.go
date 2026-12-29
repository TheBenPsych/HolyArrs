package media

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/sources"
)

// The switch-over check (Ben 2026-11-30): one card per kind saying which app
// does it today, and a pretend ask every night that checks Harbor's own
// sites would find it, without downloading anything. An old app is only
// turned off once its card has been green for a week.

const switchFile = "harbor-switchover.json"

// GreenNights is how many good nights in a row make a kind ready to move.
const GreenNights = 7

// pretend is one nightly ask: what to look for and the words a found copy's
// name must hold.
type pretend struct {
	Query sources.Query
	Words []string
	Label string
}

// Torznab categories: 2000 movies, 5000 TV, 5070 anime, 3000 audio,
// 3030 audiobooks, 7000 books, 7020 ebooks.
var pretends = map[string][]pretend{
	"movies": {
		{sources.Query{Title: "Dune Part Two", Year: 2024, TMDb: 693134, Categories: []int{2000}}, []string{"dune"}, "Dune: Part Two"},
		{sources.Query{Title: "Oppenheimer", Year: 2023, TMDb: 872585, Categories: []int{2000}}, []string{"oppenheimer"}, "Oppenheimer"},
		{sources.Query{Title: "The Martian", Year: 2015, TMDb: 286217, Categories: []int{2000}}, []string{"martian"}, "The Martian"},
	},
	"shows": {
		{sources.Query{Title: "Severance", TV: true, Season: 1, Episode: "1", TVDB: 371980, Categories: []int{5000}}, []string{"severance"}, "Severance S1 E1"},
		{sources.Query{Title: "The Bear", TV: true, Season: 1, Episode: "1", TVDB: 403245, Categories: []int{5000}}, []string{"bear"}, "The Bear S1 E1"},
	},
	"anime": {
		{sources.Query{Title: "Frieren", TV: true, Season: 1, Episode: "1", Categories: []int{5070, 5000}}, []string{"frieren"}, "Frieren episode 1"},
		{sources.Query{Title: "Spy x Family", TV: true, Season: 1, Episode: "1", Categories: []int{5070, 5000}}, []string{"spy"}, "Spy x Family episode 1"},
	},
	"albums": {
		{sources.Query{Music: true, Artist: "Daft Punk", Album: "Random Access Memories", Categories: []int{3000}}, []string{"random access"}, "Daft Punk, Random Access Memories"},
		{sources.Query{Music: true, Artist: "Taylor Swift", Album: "1989", Categories: []int{3000}}, []string{"1989"}, "Taylor Swift, 1989"},
	},
	"songs": {
		{sources.Query{Title: "Daft Punk Get Lucky", Categories: []int{3000}}, []string{"daft punk"}, "Daft Punk, Get Lucky"},
		{sources.Query{Title: "The Weeknd Blinding Lights", Categories: []int{3000}}, []string{"weeknd"}, "The Weeknd, Blinding Lights"},
	},
	"ebooks": {
		{sources.Query{Title: "Project Hail Mary", Categories: []int{7020, 7000}}, []string{"hail mary"}, "Project Hail Mary (ebook)"},
		{sources.Query{Title: "The Way of Kings", Categories: []int{7020, 7000}}, []string{"way of kings"}, "The Way of Kings (ebook)"},
	},
	"audiobooks": {
		{sources.Query{Title: "Project Hail Mary", Categories: []int{3030}}, []string{"hail mary"}, "Project Hail Mary (audiobook)"},
		{sources.Query{Title: "Dungeon Crawler Carl", Categories: []int{3030}}, []string{"dungeon crawler"}, "Dungeon Crawler Carl (audiobook)"},
	},
	"manga": {
		{Label: "Chainsaw Man", Words: []string{"chainsaw"}},
		{Label: "One Piece", Words: []string{"one piece"}},
	},
}

// KindOrder is the order of the cards.
var KindOrder = []string{"movies", "shows", "anime", "manga", "albums", "songs", "ebooks", "audiobooks"}

// Night is one nightly pretend ask for one kind.
type Night struct {
	Day    string   `json:"day"`
	Asked  string   `json:"asked"`
	Found  int      `json:"found"`
	Sites  int      `json:"sites"`
	Failed []string `json:"failed,omitempty"`
	Note   string   `json:"note,omitempty"`
}

// Card is one kind on the switch-over page.
type Card struct {
	Kind   string  `json:"kind"`
	Name   string  `json:"name"`
	By     string  `json:"by"`
	Old    bool    `json:"old"`
	State  string  `json:"state"` // green, amber, red
	Line   string  `json:"line"`
	Nights []Night `json:"nights"`
	Green  int     `json:"green"`
	Ready  bool    `json:"ready"`
}

var kindNames = map[string]string{"movies": "Movies", "shows": "Shows", "anime": "Anime", "manga": "Manga", "albums": "Albums",
	"songs": "Single songs", "ebooks": "Ebooks", "audiobooks": "Audiobooks"}

type switchState struct {
	Nights map[string][]Night `json:"nights"`
	Ran    string             `json:"ran,omitempty"`
}

func (s *Service) loadSwitch() switchState {
	st := switchState{Nights: map[string][]Night{}}
	if s.ConfigDir == "" {
		return st
	}
	b, err := os.ReadFile(filepath.Join(s.ConfigDir, switchFile))
	if err == nil {
		_ = json.Unmarshal(b, &st)
	}
	if st.Nights == nil {
		st.Nights = map[string][]Night{}
	}
	return st
}

func (s *Service) saveSwitch(st switchState) {
	if s.ConfigDir == "" {
		return
	}
	b, _ := json.MarshalIndent(st, "", "  ")
	p := filepath.Join(s.ConfigDir, switchFile)
	if os.WriteFile(p+".part", b, 0o600) == nil {
		_ = os.Rename(p+".part", p)
	}
}

func watchOnly() bool {
	switch os.Getenv("HARBOR_WATCH_ONLY") {
	case "1", "yes", "true":
		return true
	}
	return false
}

// helperKinds is what the helper says about songs, ebooks and audiobooks.
type helperKind struct {
	By       string `json:"by"`
	On       bool   `json:"on"`
	Stuck    int    `json:"stuck"`
	NotFound int    `json:"notFound"`
	Asked    int    `json:"asked"`
}

// Cards builds the switch-over cards.
func (s *Service) Cards(ctx context.Context) []Card {
	s.mu.Lock()
	st := s.loadSwitch()
	s.mu.Unlock()
	hk := map[string]helperKind{}
	_ = s.getJSON(ctx, "kinds", &hk)
	watch := watchOnly()
	out := make([]Card, 0, len(KindOrder))
	for _, k := range KindOrder {
		c := Card{Kind: k, Name: kindNames[k], Nights: st.Nights[k]}
		switch k {
		case "movies":
			c.By, c.Old = "Angler", false
			if watch || !s.InChargeOfKind("movie") { // N4: the app that really does it today
				c.By, c.Old = "Radarr (old)", true
			}
		case "shows", "anime":
			c.By, c.Old = "Angler", false
			if watch || !s.InChargeOfKind("show") { // N4: the app that really does it today
				c.By, c.Old = "Sonarr (old)", true
			}
		case "albums":
			c.By, c.Old = "Angler", false
			if watch || !s.InChargeOfKind("artist") { // N4: the app that really does it today
				c.By, c.Old = "Lidarr (old)", true
			}
		case "manga":
			c.By = "Angler"
			if s.MangaDir == "" {
				c.By = "Nobody yet"
			}
		case "songs":
			c.By, c.Old = "Glowfin helper + Soulseek", true
			if h, ok := hk["songs"]; ok && h.By != "" {
				c.By = h.By
			}
		case "ebooks", "audiobooks":
			c.By, c.Old = "Chaptarr (old)", true
		}
		for i := len(c.Nights) - 1; i >= 0 && c.Nights[i].Found > 0; i-- {
			c.Green++
		}
		last := Night{}
		if n := len(c.Nights); n > 0 {
			last = c.Nights[n-1]
		}
		switch {
		case len(c.Nights) == 0:
			c.State, c.Line = "amber", "No pretend ask yet. The first runs tonight at 3:30 AM."
		case last.Found == 0:
			c.State, c.Line = "red", "Last night's pretend ask for "+last.Asked+" found nothing"+failedWords(last)+"."
		case c.Green >= GreenNights:
			c.State, c.Line = "green", "Pretend asks found it every night for a week ("+plural(last.Found, "copy", "copies")+" last night)."
		default:
			c.State, c.Line = "green", "Last night's pretend ask found "+plural(last.Found, "copy", "copies")+" of "+last.Asked+"."
		}
		if h, ok := hk[k]; ok && c.Old {
			if h.NotFound > 0 && h.Asked > 0 {
				c.Line += " With " + c.By + ": " + itoa(h.NotFound) + " of " + itoa(h.Asked) + " asks never found."
				if h.NotFound*2 >= h.Asked {
					c.State = "red"
				}
			}
			if h.Stuck > 0 {
				c.Line += " " + plural(h.Stuck, "ask", "asks") + " stuck over a week."
				if c.State == "green" {
					c.State = "amber"
				}
			}
		}
		c.Ready = c.Old && c.Green >= GreenNights
		if len(c.Nights) > 14 {
			c.Nights = c.Nights[len(c.Nights)-14:]
		}
		out = append(out, c)
	}
	return out
}

func failedWords(n Night) string {
	if len(n.Failed) == 0 {
		if n.Note != "" {
			return " (" + n.Note + ")"
		}
		return ""
	}
	return " (" + strings.Join(n.Failed, ", ") + " didn't answer)"
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return itoa(n) + " " + many
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

var nonWord = regexp.MustCompile(`[^a-z0-9]+`)

func squash(s string) string {
	return strings.TrimSpace(nonWord.ReplaceAllString(strings.ToLower(s), " "))
}

// askOne runs one pretend ask on every switched-on site.
func (s *Service) askOne(ctx context.Context, kind string, p pretend, day string) Night {
	n := Night{Day: day, Asked: p.Label}
	if kind == "manga" {
		if s.MangaSearch == nil {
			n.Note = "manga is off"
			return n
		}
		c, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		found, err := s.MangaSearch(c, p.Label)
		n.Sites = 1
		if err != nil {
			n.Failed = []string{"the manga engine"}
		}
		n.Found = found
		return n
	}
	if s.Store == nil {
		return n
	}
	srcs, err := database.Select[domain.Source](ctx, s.Store.Read(), "sources", "state = 'enabled' AND format != 'bridge' ORDER BY priority, id")
	if err != nil {
		n.Note = "couldn't read the sites"
		return n
	}
	if len(srcs) == 0 {
		n.Note = "no sites switched on in Angler"
		return n
	}
	for _, src := range srcs {
		cfg, err := sources.ConfigFor(ctx, src, s.Vault)
		if err != nil {
			n.Failed = append(n.Failed, src.Name)
			continue
		}
		c, cancel := context.WithTimeout(ctx, 60*time.Second)
		items, err := sources.New(cfg).Search(c, p.Query)
		cancel()
		n.Sites++
		if err != nil {
			n.Failed = append(n.Failed, src.Name)
			continue
		}
		for _, it := range items {
			name := squash(it.Title)
			for _, w := range p.Words {
				if strings.Contains(name, w) {
					n.Found++
					break
				}
			}
		}
	}
	return n
}

// RunPretend makes tonight's pretend asks, one per kind.
func (s *Service) RunPretend(ctx context.Context, now time.Time) {
	day := now.Format("2006-01-02")
	nights := map[string]Night{}
	for _, k := range KindOrder {
		list := pretends[k]
		if len(list) == 0 {
			continue
		}
		p := list[now.YearDay()%len(list)]
		nights[k] = s.askOne(ctx, k, p, day)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.loadSwitch()
	for k, n := range nights {
		list := st.Nights[k]
		if len(list) > 0 && list[len(list)-1].Day == day {
			list = list[:len(list)-1]
		}
		list = append(list, n)
		if len(list) > 30 {
			list = list[len(list)-30:]
		}
		st.Nights[k] = list
	}
	st.Ran = now.Format(time.RFC3339)
	s.saveSwitch(st)
}

// Run makes the pretend asks every night at about 3:30 AM until ctx ends.
func (s *Service) Run(ctx context.Context) {
	go s.keepStoppedLoop(ctx) // moved apps stay stopped (switch_watch.go)
	t := time.NewTicker(10 * time.Minute)
	defer t.Stop()
	for {
		now := time.Now()
		s.mu.Lock()
		st := s.loadSwitch()
		s.mu.Unlock()
		ran, _ := time.Parse(time.RFC3339, st.Ran)
		if now.Hour() == 3 && now.Minute() >= 30 && ran.Format("2006-01-02") != now.Format("2006-01-02") {
			s.RunPretend(ctx, now)
		}
		// Switches Ben pressed move on a step (fixer pick 3).
		s.advance(ctx)
		// Eight titles saved in an anime folder by mistake, once.
		s.fixAnimeFolders(ctx)
		// Folders added by hand, every night at 3 AM (fixer pick 7).
		s.nightFolders(ctx, now)
		// What someone asked for and waits on goes first (fixer pick 14).
		s.frontWaiting(ctx)
		// The practice score: every 2 hours, the old apps' newest downloads.
		if s.Queue != nil {
			s.pmu.Lock()
			pran, _ := time.Parse(time.RFC3339, s.loadPractice().Ran)
			s.pmu.Unlock()
			if now.Sub(pran) >= 2*time.Hour {
				s.RunPractice(ctx, now)
			} else {
				s.finishWaiting(ctx)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

type switchView struct {
	Cards []Card `json:"cards"`
	Ran   string `json:"ran,omitempty"`
	Watch bool   `json:"watch_only"`
	Note  string `json:"note"`
}

func (s *Service) switchover(w http.ResponseWriter, r *http.Request) {
	cards := s.Cards(r.Context())
	s.mu.Lock()
	ran := s.loadSwitch().Ran
	s.mu.Unlock()
	old := []string{}
	for _, c := range cards {
		if c.Old && !c.Ready {
			name := strings.TrimSuffix(c.By, " (old)")
			if !contains(old, name) {
				old = append(old, name)
			}
		}
	}
	sort.Strings(old)
	note := "Every kind is ready to move to Angler."
	if len(old) > 0 {
		note = "Don't turn " + joinAnd(old) + " off yet. Each kind moves to Angler first; the old app can go once its card is green for a week."
	}
	writeJSON(w, http.StatusOK, switchView{Cards: cards, Ran: ran, Watch: watchOnly(), Note: note})
}

func (s *Service) switchoverRun(w http.ResponseWriter, r *http.Request) {
	ctx := context.WithoutCancel(r.Context())
	go s.RunPretend(ctx, time.Now())
	writeJSON(w, http.StatusAccepted, map[string]string{"words": "Testing every kind now. The cards update in a few minutes."})
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

func joinAnd(xs []string) string {
	if len(xs) <= 1 {
		return strings.Join(xs, "")
	}
	return strings.Join(xs[:len(xs)-1], ", ") + " or " + xs[len(xs)-1]
}
