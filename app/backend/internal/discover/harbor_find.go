package discover

import (
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
	engine "github.com/HolyArrs/holyarrs/app/backend/internal/suggest"
)

// Harbor only (not part of HolyArrs): the one Discover page of redesign 4,
// batch 2. The search in plain words also reads a running time ("under 2
// hours") and says back what it understood as chips that can be taken off
// one by one; "Out soon" lists what comes out next with its day.

// HarborChip is one thing the words were understood as. Without is the
// search with that thing taken out; Fixed chips cannot be taken off.
type HarborChip struct {
	Label   string `json:"label"`
	Without string `json:"without"`
	Fixed   bool   `json:"fixed,omitempty"`
}

var (
	harborHours   = regexp.MustCompile(`(?i)\b(?:under|below|less than|shorter than|at most|max(?:imum)?)\s+(?:(an?|one|two|three|[1-9](?:\.5)?)\s*(?:and a half\s+)?(?:hours?|hrs?|h)|([1-9][0-9]{1,2})\s*(?:minutes?|mins?|min|m))\b`)
	harborAndHalf = regexp.MustCompile(`(?i)and a half`)
	harborOrMore  = regexp.MustCompile(`(?i)\b(10|[1-9])\+?\s+(?:or|and)\s+(?:more|higher|better|up|above)\b`)
)

// harborMinutes takes "under 2 hours" out of text: the rest and the minutes
// (0 when no running time is named).
func harborMinutes(text string) (string, int) {
	m := harborHours.FindStringSubmatchIndex(text)
	if m == nil {
		return text, 0
	}
	n := 0
	if m[2] >= 0 {
		w := strings.ToLower(text[m[2]:m[3]])
		switch w {
		case "a", "an", "one":
			n = 60
		case "two":
			n = 120
		case "three":
			n = 180
		default:
			f, _ := strconv.ParseFloat(w, 64)
			n = int(f * 60)
		}
		if harborAndHalf.MatchString(text[m[0]:m[1]]) {
			n += 30
		}
	} else {
		n, _ = strconv.Atoi(text[m[4]:m[5]])
	}
	if n < 10 || n > 600 {
		return text, 0
	}
	return strings.Join(strings.Fields(text[:m[0]]+" "+text[m[1]:]), " "), n
}

// harborPlainWords is ParsePlainWords with Harbor's additions: a running
// time, "rated 8 or more", and a lone "movies" or "shows".
func harborPlainWords(text string) PlainQuery {
	whole := strings.TrimSpace(text)
	if r := []rune(whole); len(r) > maxRunes {
		whole = strings.TrimSpace(string(r[:maxRunes]))
	}
	rest, minutes := harborMinutes(whole)
	rest = harborOrMore.ReplaceAllString(rest, "$1")
	q := ParsePlainWords(rest)
	q.Text = whole
	if k := harborLoneKind(rest); k != "" {
		q.Plain, q.Name, q.Kind = false, "", k
	}
	if minutes > 0 {
		q.MaxMinutes = minutes
		if q.Plain {
			q.Plain = false // the rest is the name
		}
		if q.Kind == "" {
			q.Kind = "movie" // a show has no running time of its own
		}
	}
	return q
}

// harborLoneKind reads a search that is only "movies", "films" or "shows".
func harborLoneKind(text string) string {
	switch strings.ToLower(strings.TrimSpace(text)) {
	case "movies", "films":
		return "movie"
	case "shows", "series", "tv shows":
		return "show"
	}
	return ""
}

// harborLists says whether q names nothing but still picks out a list on its
// own: a running time, a kind, or what the title is about.
func (q PlainQuery) harborLists() bool {
	return q.MaxMinutes > 0 || q.Kind == "movie" || q.Kind == "show" || len(q.Words) > 0
}

// harborNarrow adds what HolyArrs's own list request leaves out: the running
// time, and what the title is about when nothing else picks the list.
func (q PlainQuery) harborNarrow(r engine.Request) engine.Request {
	if r.Kind == "movie" {
		r.MaxMinutes = q.MaxMinutes
	}
	if len(q.Words) > 0 && !q.Filtered() {
		var ks []string
		for _, w := range q.Words {
			for _, k := range []string{w, strings.TrimSuffix(w, "s")} {
				if k != "" && !slices.Contains(ks, k) {
					ks = append(ks, k)
				}
			}
		}
		r.Keywords = strings.Join(ks, "|")
	}
	return r
}

// harborFits: a Library title is short enough (an unknown length is not).
func (q PlainQuery) harborFits(t mediafiles.Title) bool {
	return q.MaxMinutes == 0 || (t.RuntimeMinutes > 0 && t.RuntimeMinutes <= q.MaxMinutes)
}

// harborGenreWords says a genre the way the page's own chips do.
var harborGenreWords = map[string]string{"Horror": "Scary", "Comedy": "Funny", "Science Fiction": "Space and sci-fi"}

// harborFacets are the things q was understood as: a stable key and words.
func harborFacets(q PlainQuery) [][2]string {
	var out [][2]string
	add := func(key, label string) { out = append(out, [2]string{key, label}) }
	for _, g := range q.Genres {
		label := g
		if w := harborGenreWords[g]; w != "" {
			label = w
		}
		add("genre "+g, label)
	}
	for _, w := range q.Words {
		add("about "+w, "About "+w)
	}
	for _, p := range q.People {
		add("person "+p, "With "+p)
	}
	switch q.Kind {
	case "movie":
		add("kind movie", "Movies")
	case "show":
		add("kind show", "Shows")
	case "music":
		add("kind music", "Music")
	}
	switch y, z := q.YearFrom, q.YearTo; {
	case y == 0 && z == 0:
	case y == z:
		add("years", "From "+strconv.Itoa(y))
	case y%10 == 0 && z == y+9:
		add("years", "From the "+harborDecade(y))
	case z == 0:
		add("years", "From "+strconv.Itoa(y)+" on")
	case y == 0:
		add("years", "Up to "+strconv.Itoa(z))
	default:
		add("years", "From "+strconv.Itoa(y)+" to "+strconv.Itoa(z))
	}
	if q.MaxMinutes > 0 {
		add("minutes", "Under "+harborLength(q.MaxMinutes))
	}
	if q.MinRating > 0 {
		add("min", "Rated "+strconv.FormatFloat(q.MinRating, 'f', -1, 64)+" or more")
	}
	if q.MaxRating > 0 {
		add("max", "Rated "+strconv.FormatFloat(q.MaxRating, 'f', -1, 64)+" or less")
	}
	for _, w := range q.Without {
		add("no "+w, "No "+w)
	}
	if q.Series {
		add("series", "The whole series")
	}
	return out
}

func harborDecade(y int) string {
	if y >= 1930 && y < 2000 {
		return strconv.Itoa(y%100) + "s"
	}
	return strconv.Itoa(y) + "s"
}

func harborLength(m int) string {
	switch {
	case m == 60:
		return "1 hour"
	case m%60 == 0:
		return strconv.Itoa(m/60) + " hours"
	case m > 60 && m%60 == 30:
		return strconv.Itoa(m/60) + "½ hours"
	}
	return strconv.Itoa(m) + " minutes"
}

// maxHarborRun is the most words one understood thing is written with
// ("rated at least 7 or more", "between 1972 and 1982").
const maxHarborRun = 6

// harborChips are q's facets with, for each, the shortest cut of the typed
// words that drops that one and keeps every other.
func harborChips(text string) []HarborChip {
	q := harborPlainWords(text)
	out := []HarborChip{}
	if q.Plain {
		return out
	}
	facets := harborFacets(q)
	words := strings.Fields(q.Text)
	if len(words) > maxTokens {
		words = words[:maxTokens]
	}
	// Every short cut is read once; the chips then look for theirs.
	type cut struct {
		text string
		name string
		has  map[string]bool
	}
	var cuts []cut
	for n := 1; n <= maxHarborRun && n <= len(words); n++ {
		for i := 0; i+n <= len(words); i++ {
			t := harborTidy(append(slices.Clone(words[:i]), words[i+n:]...))
			p := harborPlainWords(t)
			c := cut{text: t, name: p.Name, has: map[string]bool{}}
			for _, f := range harborFacets(p) {
				c.has[f[0]] = true
			}
			cuts = append(cuts, c)
		}
	}
	for _, f := range facets {
		chip := HarborChip{Label: f[1], Fixed: true}
		for _, c := range cuts {
			if c.has[f[0]] || len(c.has) != len(facets)-1 || (c.text != "" && c.name != q.Name) {
				continue
			}
			ok := true
			for _, g := range facets {
				if g[0] != f[0] && !c.has[g[0]] {
					ok = false
					break
				}
			}
			if ok {
				chip.Without, chip.Fixed = c.text, false
				break
			}
		}
		out = append(out, chip)
	}
	return out
}

// harborDangling are words left hanging once a chip is taken out.
var harborDangling = map[string]bool{"from": true, "the": true, "in": true, "of": true, "and": true, "or": true, "with": true, "a": true, "about": true}

func harborTidy(words []string) string {
	var out []string
	for i := len(words) - 1; i >= 0; i-- {
		// Hanging: nothing after it, or a "no ..." that starts something new.
		if harborDangling[strings.ToLower(words[i])] && (len(out) == 0 || without[strings.ToLower(out[0])]) {
			continue
		}
		out = append([]string{words[i]}, out...)
	}
	return strings.Join(out, " ")
}

// harborSoonDays is how far ahead Out soon looks.
const harborSoonDays = 75

// HarborSoonItem is one title of Out soon with the day it comes out.
type HarborSoonItem struct {
	ItemView
	Out string `json:"out"` // YYYY-MM-DD: in cinemas, or the first episode
}

// harborSoon answers GET /api/v1/harbor/soon?kind=movie|show: well-known
// movies and new shows that come out in the next weeks, the soonest first.
func (h *Handlers) harborSoon(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	if kind != "" && kind != "movie" && kind != "show" {
		webserver.Fail(w, http.StatusBadRequest, "kind must be movie or show")
		return
	}
	out := []HarborSoonItem{}
	me := h.UserID(r)
	if !h.Cache.Allow(me, time.Now()) {
		w.Header().Set("Retry-After", "60")
		webserver.Fail(w, http.StatusTooManyRequests, "too many Explore requests; try again in a minute")
		return
	}
	if h.Explore == nil {
		webserver.WriteJSON(w, http.StatusOK, map[string]any{"items": out})
		return
	}
	ctx := WithLookupMemo(r.Context())
	src := h.LiveExplore(ctx)
	now := time.Now().UTC()
	from, to := now.Format("2006-01-02"), now.AddDate(0, 0, harborSoonDays).Format("2006-01-02")
	days := map[string]string{}
	var items []metadata.DiscoverItem
	var failed error
	for _, k := range h.KindsOn(kind) {
		got, err := src.List(ctx, engine.Request{List: "discover", Kind: k, From: from, To: to})
		if err != nil {
			failed = err
			continue
		}
		for _, it := range got {
			if it.Released < from || it.Released > to || it.Poster == "" {
				continue
			}
			days[it.Kind+it.TMDBID] = it.Released
			items = append(items, metadata.DiscoverItem{TMDBID: it.TMDBID, Kind: it.Kind, Name: it.Name, Year: it.Year, Poster: it.Poster,
				Backdrop: it.Backdrop, Overview: it.Overview, Genres: it.Genres, Released: it.Released, Lang: it.Lang})
		}
	}
	if len(items) == 0 && failed != nil {
		Fail(w, failed)
		return
	}
	items = h.KidItems(ctx, h.KidMax(r), items, plainSearchMax*2)
	slices.SortStableFunc(items, func(a, b metadata.DiscoverItem) int { return strings.Compare(a.Released, b.Released) })
	items, err := h.DropNeverAdd(ctx, items)
	if err != nil {
		webserver.Internal(w, "discover", err)
		return
	}
	views, err := h.JoinItems(ctx, items, me, plainSearchMax)
	if err != nil {
		webserver.Internal(w, "discover", err)
		return
	}
	for _, v := range views {
		out = append(out, HarborSoonItem{ItemView: v, Out: days[v.Kind+v.TMDBID]})
	}
	webserver.WriteJSON(w, http.StatusOK, map[string]any{"items": out})
}

// harborSizes answers GET /api/v1/harbor/sizes: how big things usually are
// in this Library (bytes per movie, per episode of a show, per episode of
// anime, per album), to say about how big a new title will be. 0: not known.
func (h *Handlers) harborSizes(w http.ResponseWriter, r *http.Request) {
	rows, err := h.Store.Read().QueryContext(r.Context(), `SELECT CASE WHEN t.kind = 'show' AND t.original_language = 'ja' AND lower(t.genres) LIKE '%anim%' THEN 'anime' ELSE t.kind END AS k,
		CAST(AVG(f.size) AS INTEGER), COUNT(*) FROM files f JOIN versions v ON v.id = f.version_id JOIN titles t ON t.id = v.title_id
		WHERE f.state = 'present' AND f.role = 'main' AND f.size > 0 GROUP BY k`)
	if err != nil {
		webserver.Internal(w, "discover", err)
		return
	}
	defer rows.Close()
	out := map[string]int64{"movie": 0, "show": 0, "anime": 0}
	for rows.Next() {
		var k string
		var size, n int64
		if err := rows.Scan(&k, &size, &n); err != nil {
			webserver.Internal(w, "discover", err)
			return
		}
		// A few files say too little about the next one.
		if _, ok := out[k]; ok && n >= 5 {
			out[k] = size
		}
	}
	if err := rows.Err(); err != nil {
		webserver.Internal(w, "discover", err)
		return
	}
	h.Caching(w, r, "private, max-age=600")
	webserver.WriteJSON(w, http.StatusOK, out)
}
