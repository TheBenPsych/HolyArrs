package media

// The practice score (fixer pick 1, Ben said yes 2026-11-30): while the old
// apps still do the work, Harbor looks at every download Radarr and Sonarr
// sent and works out what it would have picked for the same movie or
// episode, without downloading anything. Each one is scored Same, Harbor
// better or Harbor worse, and the switch-over page shows the week's score
// per kind. It tells us Harbor is safe before it takes over.
//
// Movies use Harbor's release check (a search that is judged but never
// stored or sent). Episodes use a "show only" search on Harbor's own slot
// for that episode; a show Harbor doesn't have yet is noted, not scored.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/jobs"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/releasename"
	"github.com/HolyArrs/holyarrs/app/backend/internal/migrate/secretsfile"
)

const practiceFile = "harbor-practice.json"

// practiceMost is how many new old-app grabs one round looks at, so the
// search sites aren't asked too much at once. A round runs every 2 hours.
const practiceMost = 12

// practiceWeek is how far back the score looks.
const practiceWeek = 7 * 24 * time.Hour

// Practice results.
const (
	ResSame     = "same"
	ResBetter   = "better"
	ResWorse    = "worse"
	ResNothing  = "nothing"  // Harbor found no copy it would take
	ResNotThere = "notthere" // the show isn't in Harbor yet
	ResWaiting  = "waiting"
	ResFailed   = "failed"
)

// PracticeRow is one old-app download and what Harbor would have done.
type PracticeRow struct {
	Key        string `json:"key"`
	At         string `json:"at"`
	App        string `json:"app"`  // radarr, sonarr
	Kind       string `json:"kind"` // movies, shows, anime
	Title      string `json:"title"`
	Episode    string `json:"episode,omitempty"`
	OldName    string `json:"old_name"`
	OldQuality string `json:"old_quality,omitempty"`
	Harbor     string `json:"harbor,omitempty"`
	Result     string `json:"result"`
	Why        string `json:"why,omitempty"`
	JobID      int64  `json:"job_id,omitempty"`
	Scored     string `json:"scored,omitempty"`
	// Judge is the version of the rules the row was scored by (practiceJudge).
	Judge int `json:"judge,omitempty"`

	tmdb, tvdb int
	year       int
	season     int
	episode    int
	imdb       string
}

type practiceState struct {
	Rows    []PracticeRow   `json:"rows"`
	Seen    map[string]bool `json:"seen"`
	Ran     string          `json:"ran,omitempty"`
	Note    string          `json:"note,omitempty"`
	Started string          `json:"started,omitempty"`
	// SitesOn is when a run first saw a search site switched on. Empty
	// while none is on: a "found nothing" then says nothing about Harbor.
	SitesOn string `json:"sites_on,omitempty"`
}

func (s *Service) loadPractice() practiceState {
	st := practiceState{Seen: map[string]bool{}}
	if s.ConfigDir == "" {
		return st
	}
	if b, err := os.ReadFile(filepath.Join(s.ConfigDir, practiceFile)); err == nil {
		_ = json.Unmarshal(b, &st)
	}
	if st.Seen == nil {
		st.Seen = map[string]bool{}
	}
	return st
}

func (s *Service) savePractice(st practiceState) {
	if s.ConfigDir == "" {
		return
	}
	// Keep a month of rows and the keys of the last 2000 grabs.
	cut := time.Now().Add(-30 * 24 * time.Hour)
	rows := st.Rows[:0]
	for _, r := range st.Rows {
		if t, err := time.Parse(time.RFC3339, r.At); err == nil && t.Before(cut) {
			continue
		}
		rows = append(rows, r)
	}
	st.Rows = rows
	if len(st.Seen) > 4000 {
		keep := map[string]bool{}
		for _, r := range st.Rows {
			keep[r.Key] = true
		}
		st.Seen = keep
	}
	b, _ := json.MarshalIndent(st, "", "  ")
	p := filepath.Join(s.ConfigDir, practiceFile)
	if os.WriteFile(p+".part", b, 0o600) == nil {
		_ = os.Rename(p+".part", p)
	}
}

// oldApp is an old app's saved address and key (from the Import page).
func (s *Service) oldApp(ctx context.Context, kind string) (string, string, bool) {
	if s.Store == nil || s.Vault == nil {
		return "", "", false
	}
	c, ok, err := secretsfile.ReadMoveCredential(ctx, s.Store, s.Vault, kind)
	if err != nil || !ok || c.Address == "" || c.APIKey == "" {
		return "", "", false
	}
	return c.Address, c.APIKey, true
}

func (s *Service) oldGet(ctx context.Context, base, key, path string, q url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(base, "/")+path+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-Api-Key", key)
	req.Header.Set("Accept", "application/json")
	c, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	res, err := s.client().Do(req.WithContext(c))
	if err != nil {
		return err
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("answered %d", res.StatusCode)
	}
	return json.Unmarshal(b, out)
}

// oldGrabs reads the old app's newest downloads ("grabbed" history).
func (s *Service) oldGrabs(ctx context.Context, app string, since time.Time) ([]PracticeRow, error) {
	base, key, ok := s.oldApp(ctx, app)
	if !ok {
		return nil, errNoOldKey
	}
	q := url.Values{"page": {"1"}, "pageSize": {"100"}, "sortKey": {"date"}, "sortDirection": {"descending"}, "eventType": {"1"}}
	if app == "radarr" {
		q.Set("includeMovie", "true")
	} else {
		q.Set("includeSeries", "true")
		q.Set("includeEpisode", "true")
	}
	var env struct {
		Records []map[string]any `json:"records"`
	}
	if err := s.oldGet(ctx, base, key, "/api/v3/history", q, &env); err != nil {
		return nil, err
	}
	return grabRows(app, env.Records, since), nil
}

var errNoOldKey = errors.New("no saved key")

func mapOf(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

func strOf(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		return strconv.FormatInt(int64(x), 10)
	}
	return ""
}

func intOf(v any) int {
	switch x := v.(type) {
	case float64:
		return int(x)
	case string:
		n, _ := strconv.Atoi(x)
		return n
	}
	return 0
}

// grabRows turns history records into practice rows. A season pack is one
// grab in the old app's history per episode; it is kept once.
func grabRows(app string, recs []map[string]any, since time.Time) []PracticeRow {
	out := []PracticeRow{}
	seenName := map[string]bool{}
	for _, m := range recs {
		if !strings.EqualFold(strOf(m["eventType"]), "grabbed") {
			continue
		}
		at, err := time.Parse(time.RFC3339, strOf(m["date"]))
		if err != nil || at.Before(since) {
			continue
		}
		name := strOf(m["sourceTitle"])
		if name == "" || seenName[name] {
			continue
		}
		seenName[name] = true
		r := PracticeRow{App: app, At: at.UTC().Format(time.RFC3339), OldName: name, Result: ResWaiting}
		if ql := mapOf(mapOf(m["quality"])["quality"]); ql != nil {
			r.OldQuality = strOf(ql["name"])
		}
		if dl := strOf(m["downloadId"]); dl != "" {
			r.Key = app + ":" + strings.ToLower(dl)
		} else {
			r.Key = app + ":" + strOf(m["id"])
		}
		if app == "radarr" {
			mv := mapOf(m["movie"])
			if mv == nil {
				continue
			}
			r.Kind, r.Title = "movies", strOf(mv["title"])
			r.tmdb, r.year, r.imdb = intOf(mv["tmdbId"]), intOf(mv["year"]), strOf(mv["imdbId"])
		} else {
			se, ep := mapOf(m["series"]), mapOf(m["episode"])
			if se == nil {
				continue
			}
			r.Kind, r.Title = "shows", strOf(se["title"])
			if strings.EqualFold(strOf(se["seriesType"]), "anime") {
				r.Kind = "anime"
			}
			r.tvdb = intOf(se["tvdbId"])
			if ep != nil {
				r.season, r.episode = intOf(ep["seasonNumber"]), intOf(ep["episodeNumber"])
				r.Episode = fmt.Sprintf("S%d E%d", r.season, r.episode)
			}
			if p := releasename.Parse(name, releasename.Hints{}); p.Show != nil && isPack(p.Show) {
				r.Episode = fmt.Sprintf("Season %d pack", r.season)
			}
		}
		out = append(out, r)
	}
	return out
}

func isPack(n *releasename.ShowNumbers) bool {
	return len(n.Episodes) != 1 && len(n.Absolute) != 1 && n.AirDate == ""
}

// moviePickRules is the Pick rules most movies use.
func moviePickRules(ctx context.Context, db *database.Store, kind string) int64 {
	var id int64
	_ = db.Read().QueryRowContext(ctx, `SELECT v.pick_rules_id FROM versions v JOIN titles t ON t.id = v.title_id
		WHERE t.kind = ? AND t.state != 'removed' GROUP BY v.pick_rules_id ORDER BY count(*) DESC LIMIT 1`, kind).Scan(&id)
	return id
}

// episodeSlot finds Harbor's slot for one episode of a show, by TVDB id.
func episodeSlot(ctx context.Context, db *database.Store, tvdb, season, episode int) (int64, bool) {
	var id int64
	err := db.Read().QueryRowContext(ctx, `SELECT s.id FROM slots s JOIN items i ON i.id = s.item_id JOIN titles t ON t.id = i.title_id
		JOIN versions v ON v.id = s.version_id
		WHERE t.kind = 'show' AND t.state != 'removed' AND json_extract(t.source_ids, '$.tvdb') IN (?, ?)
		AND json_extract(i.numbers, '$.season') = ? AND json_extract(i.numbers, '$.episode') = ?
		ORDER BY v.is_main DESC, s.id LIMIT 1`, tvdb, strconv.Itoa(tvdb), season, episode).Scan(&id)
	return id, err == nil
}

// startRow queues Harbor's own look for one row.
func (s *Service) startRow(ctx context.Context, r *PracticeRow) {
	if s.Queue == nil || s.Store == nil {
		r.Result, r.Why = ResFailed, "Angler's job list isn't ready"
		return
	}
	by := domain.Actor{Kind: "system"}
	if r.App == "radarr" {
		rules := moviePickRules(ctx, s.Store, "movie")
		if r.tmdb <= 0 || rules <= 0 {
			r.Result, r.Why = ResFailed, "Angler has no movie Pick rules yet"
			return
		}
		params := map[string]any{"by_hand": true, "tmdb": r.tmdb, "imdb": r.imdb, "name": r.Title, "year": r.year, "pick_rules_id": rules}
		id, _, err := s.Queue.Enqueue(ctx, jobs.KindReleaseCheck, nil, params, "practice_check:"+strconv.Itoa(r.tmdb), by)
		if err != nil {
			r.Result, r.Why = ResFailed, "couldn't start Angler's search"
			return
		}
		r.JobID = id
		return
	}
	slot, ok := episodeSlot(ctx, s.Store, r.tvdb, r.season, r.episode)
	if !ok {
		r.Result, r.Why = ResNotThere, "this show isn't in Angler yet (Import again brings it over)"
		return
	}
	params := map[string]any{"by_hand": true, "choose": false}
	id, _, err := s.Queue.Enqueue(ctx, jobs.KindSearchSlot, &database.Subject{Type: "slot", ID: slot}, params, "practice_slot:"+strconv.FormatInt(slot, 10), by)
	if err != nil {
		r.Result, r.Why = ResFailed, "couldn't start Angler's search"
		return
	}
	r.JobID = id
}

// judged is one release as Harbor judged it.
type judged struct {
	Name   string
	Passed bool
	Rank   int
	Points int
	Why    string
	// Have: the only thing against it is the copy already in the library.
	// The old app has usually filed its own download by the time Harbor
	// looks, so Harbor would have taken this one with the shelf still empty.
	Have bool
}

// practiceJudge 1: "Have" counts, and a special numbered after its season
// ("S02E00 Christmas Special 2026") is found.
const practiceJudge = 1

func verdictOf(name string, v map[string]any) judged {
	j := judged{Name: name}
	j.Passed, _ = v["passed"].(bool)
	j.Rank = intOf(v["rank"])
	j.Points = intOf(v["points"])
	if rs, ok := v["reasons"].([]any); ok {
		// A refused copy keeps its points, and heavy minus points are
		// how the rules say never.
		j.Have = !j.Passed && j.Points >= 0
		fails := 0
		for _, x := range rs {
			m := mapOf(x)
			if m == nil || strOf(m["effect"]) != "fail" {
				continue
			}
			if fails++; fails == 1 {
				j.Why = strOf(m["detail"])
			}
			if strOf(m["step"]) != "better" {
				j.Have = false
			}
		}
		j.Have = j.Have && fails > 0
	}
	return j
}

// finishRow reads what Harbor's search found. false: still running.
func (s *Service) finishRow(ctx context.Context, r *PracticeRow) bool {
	var j jobs.Job
	if err := database.Get(ctx, s.Store.Read(), "jobs", r.JobID, &j); err != nil {
		r.Result, r.Why = ResFailed, "Angler's search was lost"
		return true
	}
	switch j.State {
	case "queued", "running":
		return false
	case "failed", "cancelled":
		r.Result, r.Why = ResFailed, "Angler's search didn't finish"
		if j.Error != nil && j.Error.Message != "" {
			r.Why += ": " + j.Error.Message
		}
		return true
	}
	var all []judged
	if r.App == "radarr" {
		if s.CheckResult == nil {
			r.Result, r.Why = ResFailed, "no check results"
			return true
		}
		views, ok := s.CheckResult(r.JobID)
		if !ok {
			r.Result, r.Why = ResFailed, "Angler's search results were no longer kept"
			return true
		}
		for _, v := range views {
			all = append(all, verdictOf(v.Name, v.Verdict))
		}
	} else {
		rels, err := database.Select[domain.Release](ctx, s.Store.Read(), "releases", "job_id = ?", r.JobID)
		if err != nil {
			r.Result, r.Why = ResFailed, "couldn't read Angler's search"
			return true
		}
		for _, x := range rels {
			all = append(all, verdictOf(x.Name, x.Verdict))
		}
	}
	scoreRow(r, all)
	return true
}

var nonName = regexp.MustCompile(`[^a-z0-9]+`)

func sameName(a, b string) bool {
	clean := func(s string) string {
		s = strings.ToLower(s)
		for _, ext := range []string{".mkv", ".mp4", ".avi", ".torrent", ".nzb"} {
			s = strings.TrimSuffix(s, ext)
		}
		return nonName.ReplaceAllString(s, "")
	}
	return clean(a) != "" && clean(a) == clean(b)
}

// qualityRank puts a release name on one line: resolution first, then how
// good its source is. Higher is better.
func qualityRank(name string) (int, string) {
	p := releasename.Parse(name, releasename.Hints{})
	src := p.Source.Value
	order := map[string]int{"remux": 7, "bluray": 6, "web_dl": 5, "web_rip": 4, "tv": 3, "dvd": 2}
	words := map[string]string{"remux": "Remux", "bluray": "Blu-ray", "web_dl": "WEB-DL", "web_rip": "WEBRip", "tv": "TV", "dvd": "DVD"}
	res := p.Resolution.Value
	label := ""
	if res > 0 {
		label = strconv.Itoa(res) + "p"
	}
	if w := words[src]; w != "" {
		label = strings.TrimSpace(label + " " + w)
	}
	return res*10 + order[src], label
}

// scoreRow decides Same, Harbor better or Harbor worse.
func scoreRow(r *PracticeRow, all []judged) {
	r.Scored, r.Judge = time.Now().UTC().Format(time.RFC3339), practiceJudge
	var pick *judged
	var old *judged
	for i := range all {
		if all[i].Passed && all[i].Rank == 1 {
			pick = &all[i]
		}
		if sameName(all[i].Name, r.OldName) {
			old = &all[i]
		}
	}
	if pick == nil {
		for i := range all {
			if all[i].Passed && (pick == nil || all[i].Rank < pick.Rank) {
				pick = &all[i]
			}
		}
	}
	if pick == nil {
		// Only the copy already here stood in the way: the best of those.
		best := 0
		for i := range all {
			if q, _ := qualityRank(all[i].Name); all[i].Have && (pick == nil || q > best || q == best && all[i].Points > pick.Points) {
				pick, best = &all[i], q
			}
		}
	}
	if pick == nil {
		r.Result = ResNothing
		r.Why = fmt.Sprintf("Angler's sites found %d copies, but none passed Angler's rules", len(all))
		if len(all) == 0 {
			r.Why = "Angler's sites found no copy at all"
		}
		if old != nil && old.Why != "" {
			r.Why += ". The old app's pick was turned down: " + old.Why
		}
		return
	}
	r.Harbor = pick.Name
	if sameName(pick.Name, r.OldName) {
		r.Result, r.Why = ResSame, "Angler would have picked the very same copy"
		return
	}
	if old != nil {
		switch {
		case !old.Passed && !old.Have:
			r.Result = ResBetter
			r.Why = "Angler's rules turn the old app's pick down"
			if old.Why != "" {
				r.Why += " (" + old.Why + ")"
			}
			return
		case pick.Points > old.Points:
			r.Result, r.Why = ResBetter, fmt.Sprintf("Angler scores its pick %d and the old pick %d", pick.Points, old.Points)
			return
		case pick.Points == old.Points:
			r.Result, r.Why = ResSame, "a different copy of the same quality"
			return
		}
	}
	hr, hl := qualityRank(pick.Name)
	or, ol := qualityRank(r.OldName)
	if ol == "" {
		ol = r.OldQuality
	}
	switch {
	case hr > or:
		r.Result, r.Why = ResBetter, "Angler's pick is "+orWord(hl)+", the old app's "+orWord(ol)
	case hr < or:
		r.Result, r.Why = ResWorse, "Angler's pick is "+orWord(hl)+", the old app's "+orWord(ol)
	default:
		r.Result, r.Why = ResSame, "a different copy of the same quality ("+orWord(hl)+")"
	}
}

func orWord(s string) string {
	if s == "" {
		return "unknown quality"
	}
	return s
}

// RunPractice reads the old apps' newest downloads and scores what is new.
func (s *Service) RunPractice(ctx context.Context, now time.Time) {
	s.pmu.Lock()
	defer s.pmu.Unlock()
	st := s.loadPractice()
	if st.Started == "" {
		st.Started = now.UTC().Format(time.RFC3339)
	}
	// First finish the searches already running.
	for i := range st.Rows {
		r := &st.Rows[i]
		if r.Result == ResWaiting && r.JobID > 0 {
			s.finishRow(ctx, r)
		}
	}
	s.judgeAgain(ctx, st.Rows)
	since := now.Add(-practiceWeek)
	notes := []string{}
	started := 0
	// With no search site switched on, Harbor can only find nothing, which
	// would turn the score red for a week. Wait for sites instead.
	if s.Store != nil && s.count(ctx, "SELECT count(*) FROM sources WHERE state = 'enabled'") == 0 {
		st.SitesOn = ""
		st.Note = "No search site is switched on in Angler yet, so practice waits. Link Prowlarr in Settings › Search sites, then press Resume on its sites there."
		st.Ran = now.UTC().Format(time.RFC3339)
		s.savePractice(st)
		return
	}
	if st.SitesOn == "" {
		// Sites just came on: forget every "found nothing" so far, so the
		// loop below reads those downloads again from the old app and
		// Harbor searches with its sites this time.
		st.SitesOn = now.UTC().Format(time.RFC3339)
		keep := st.Rows[:0]
		for _, r := range st.Rows {
			if r.Result == ResNothing {
				delete(st.Seen, r.Key)
				continue
			}
			keep = append(keep, r)
		}
		st.Rows = keep
	}
	for _, app := range []string{"radarr", "sonarr"} {
		if s.inCharge(app) {
			continue // Harbor does this kind now: nothing to compare with
		}
		rows, err := s.oldGrabs(ctx, app, since)
		if errors.Is(err, errNoOldKey) {
			notes = append(notes, appName(app)+" isn't connected (add it once on Settings › Bring in the old apps)")
			continue
		}
		if err != nil {
			notes = append(notes, appName(app)+" didn't answer")
			continue
		}
		for _, r := range rows {
			if started >= practiceMost {
				break
			}
			if st.Seen[r.Key] {
				if i := rowAt(st.Rows, r.Key); i >= 0 && s.lookAgain(ctx, st.Rows[i], r) {
					s.startRow(ctx, &r)
					r.Judge = practiceJudge
					st.Rows[i] = r
					started++
				}
				continue
			}
			st.Seen[r.Key] = true
			s.startRow(ctx, &r)
			st.Rows = append(st.Rows, r)
			started++
		}
	}
	st.Note = strings.Join(notes, ". ")
	st.Ran = now.UTC().Format(time.RFC3339)
	s.savePractice(st)
}

func rowAt(rows []PracticeRow, key string) int {
	for i := range rows {
		if rows[i].Key == key {
			return i
		}
	}
	return -1
}

// lookAgain says a download already looked at deserves a new search: its
// show has come to Harbor since, or its episode number can be read now.
// now is the same download as the old app tells it, with its ids.
func (s *Service) lookAgain(ctx context.Context, was, now PracticeRow) bool {
	switch {
	case was.App != "sonarr":
		return false
	case was.Result == ResNotThere:
		_, ok := episodeSlot(ctx, s.Store, now.tvdb, now.season, now.episode)
		return ok
	case was.Result == ResNothing && was.Judge < practiceJudge:
		return strings.Contains(was.Why, "the show has no episode")
	}
	return false
}

// judgeAgain scores rows that found nothing under older rules once more,
// from the copies that search kept. With none kept the row stays as it is.
func (s *Service) judgeAgain(ctx context.Context, rows []PracticeRow) {
	if s.Store == nil {
		return
	}
	for i := range rows {
		r := &rows[i]
		if r.App != "sonarr" || r.Result != ResNothing || r.Judge >= practiceJudge || r.JobID <= 0 || strings.Contains(r.Why, "the show has no episode") {
			continue
		}
		if s.count(ctx, "SELECT count(*) FROM releases WHERE job_id = ?", r.JobID) <= 0 {
			r.Judge = practiceJudge
			continue
		}
		again := *r
		if s.finishRow(ctx, &again) && again.Result != ResFailed {
			*r = again
		}
	}
}

// finishWaiting collects results of searches that finished since the last
// round, so the page doesn't wait 2 hours for them.
func (s *Service) finishWaiting(ctx context.Context) {
	s.pmu.Lock()
	defer s.pmu.Unlock()
	st := s.loadPractice()
	changed := false
	for i := range st.Rows {
		r := &st.Rows[i]
		if r.Result == ResWaiting && r.JobID > 0 && s.finishRow(ctx, r) {
			changed = true
		}
	}
	if changed {
		s.savePractice(st)
	}
}

func appName(app string) string {
	return map[string]string{"radarr": "Radarr", "sonarr": "Sonarr", "lidarr": "Lidarr", "prowlarr": "Prowlarr",
		"seerr": "Seerr", "bazarr": "Bazarr", "cleanuparr": "Cleanuparr", "chaptarr": "Chaptarr"}[app]
}

// PracticeScore is one kind's score for the last 7 days.
type PracticeScore struct {
	Kind     string `json:"kind"`
	Same     int    `json:"same"`
	Better   int    `json:"better"`
	Worse    int    `json:"worse"`
	Nothing  int    `json:"nothing"`
	NotThere int    `json:"not_there"`
	Waiting  int    `json:"waiting"`
	Scored   int    `json:"scored"`
	State    string `json:"state"` // green, amber, red, grey
	Line     string `json:"line"`
	Ready    bool   `json:"ready"`
}

// practiceMin is how many scored downloads a kind needs before it can be
// called ready, and practiceWorst the share of worse ones allowed.
const (
	practiceMin   = 5
	practiceWorst = 0.15
)

// Scores sums the last week per kind.
func (s *Service) Scores(now time.Time) map[string]PracticeScore {
	s.pmu.Lock()
	st := s.loadPractice()
	s.pmu.Unlock()
	out := map[string]PracticeScore{}
	since := now.Add(-practiceWeek)
	for _, k := range []string{"movies", "shows", "anime"} {
		out[k] = PracticeScore{Kind: k}
	}
	for _, r := range st.Rows {
		t, err := time.Parse(time.RFC3339, r.At)
		if err != nil || t.Before(since) {
			continue
		}
		p := out[r.Kind]
		p.Kind = r.Kind
		switch r.Result {
		case ResSame:
			p.Same++
		case ResBetter:
			p.Better++
		case ResWorse:
			p.Worse++
		case ResNothing:
			p.Nothing++
		case ResNotThere:
			p.NotThere++
		case ResWaiting:
			p.Waiting++
		}
		out[r.Kind] = p
	}
	for k, p := range out {
		p.Scored = p.Same + p.Better + p.Worse + p.Nothing
		bad := p.Worse + p.Nothing
		switch {
		case p.Scored == 0:
			p.State, p.Line = "grey", "No downloads to compare yet this week."
			if p.NotThere > 0 {
				p.Line = fmt.Sprintf("%s weren't in Angler yet, so they couldn't be compared. Import again to bring them over.", plural(p.NotThere, "download", "downloads"))
			}
		case p.Scored < practiceMin:
			p.State = "amber"
			p.Line = fmt.Sprintf("%s compared so far; %d more needed before it counts.", plural(p.Scored, "download", "downloads"), practiceMin-p.Scored)
		case float64(bad) > practiceWorst*float64(p.Scored):
			p.State = "red"
			p.Line = fmt.Sprintf("Angler would have done worse on %d of %d. Look at those below before switching.", bad, p.Scored)
		default:
			p.State, p.Ready = "green", true
			p.Line = fmt.Sprintf("Angler matched or beat the old app on %d of %d.", p.Same+p.Better, p.Scored)
		}
		out[k] = p
	}
	return out
}

type practiceView struct {
	Scores  map[string]PracticeScore `json:"scores"`
	Rows    []PracticeRow            `json:"rows"`
	Ran     string                   `json:"ran,omitempty"`
	Started string                   `json:"started,omitempty"`
	Note    string                   `json:"note,omitempty"`
}

func (s *Service) practice(w http.ResponseWriter, r *http.Request) {
	s.finishWaiting(r.Context())
	s.pmu.Lock()
	st := s.loadPractice()
	s.pmu.Unlock()
	rows := []PracticeRow{}
	since := time.Now().Add(-practiceWeek)
	for i := len(st.Rows) - 1; i >= 0 && len(rows) < 150; i-- {
		if t, err := time.Parse(time.RFC3339, st.Rows[i].At); err == nil && t.Before(since) {
			continue
		}
		rows = append(rows, st.Rows[i])
	}
	writeJSON(w, http.StatusOK, practiceView{Scores: s.Scores(time.Now()), Rows: rows, Ran: st.Ran, Started: st.Started, Note: st.Note})
}

func (s *Service) practiceRun(w http.ResponseWriter, r *http.Request) {
	go s.RunPractice(context.WithoutCancel(r.Context()), time.Now())
	writeJSON(w, http.StatusAccepted, map[string]string{"words": "Looking at the old apps' newest downloads now. Scores fill in over the next few minutes."})
}
