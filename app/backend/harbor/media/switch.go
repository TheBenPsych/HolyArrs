package media

// Switch over, one app at a time (fixer pick 3, Ben said yes 2026-11-30).
// Order from the fixers page: Radarr, then Sonarr, then Prowlarr, Seerr,
// Cleanuparr, Bazarr, Lidarr last. Each old app is stopped, not deleted, so
// "Put it back" starts it again.
//
// For Radarr, Sonarr and Lidarr the switch-over page shows a short list of
// checks (practice score, a week of good pretend asks, Glowfin's connection
// test, sites and a download app switched on in Harbor). Only when every
// check is green can Ben press the button. Pressing it:
//  1. asks Tower to set Harbor up again with its media folder writable
//     (benflix-health.sh does it within a minute; only the first time),
//  2. once that is done, points Seerr's Radarr or Sonarr at Harbor, so
//     requests from Glowfin go to Harbor,
//  3. marks the app as Harbor's job: Glowfin's helper follows within 5
//     minutes and Harbor's own searches open for that kind,
//  4. asks Tower to stop the old app.
//
// The other old apps move with the fixer that replaces their job
// (Cleanuparr with 4, Bazarr with 16, Seerr with Ben's pick; Prowlarr last,
// since Lidarr and Chaptarr still search through it).
// Recyclarr and Unpackerr follow Radarr and Sonarr (fixer 6).

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/harbor/tower"
)

// pendingSwitch is a switch Ben pressed that is still on its way.
type pendingSwitch struct {
	Since string `json:"since"`
	Step  string `json:"step"` // mode, seerr, drain, stop
	Note  string `json:"note,omitempty"`
	Back  bool   `json:"back,omitempty"`  // putting it back
	Drain string `json:"drain,omitempty"` // when Harbor started waiting for the old app's downloads
}

// SwitchCheck is one line of an app's list.
type SwitchCheck struct {
	Name string `json:"name"`
	OK   bool   `json:"ok"`
	Line string `json:"line"`
	Must bool   `json:"must"` // the button waits for it
	Link string `json:"link,omitempty"`
}

// SwitchApp is one old app on the switch-over page.
type SwitchApp struct {
	App     string        `json:"app"`
	Name    string        `json:"name"`
	Job     string        `json:"job"`
	State   string        `json:"state"` // old, moving, harbor, later
	Line    string        `json:"line"`
	Checks  []SwitchCheck `json:"checks,omitempty"`
	CanMove bool          `json:"can_move"`
	CanBack bool          `json:"can_back"`
	Since   string        `json:"since,omitempty"`
}

var appJobs = map[string]string{
	"radarr": "Gets movies", "sonarr": "Gets shows and anime", "lidarr": "Gets music",
	"prowlarr": "Finds search sites", "seerr": "Holds requests from Glowfin", "cleanuparr": "Clears stuck downloads",
	"bazarr": "Gets subtitles",
}

// laterApps move with a later fixer.
var laterApps = map[string]string{
	"prowlarr": "Moves last. Leave Prowlarr running: Angler's search sites that came from Prowlarr still go through it, and so do Lidarr and Chaptarr (books). It can stop once Angler has those sites as its own and both apps are done with it.",
}

func (s *Service) chargeSet(fn func(st *chargeState)) error {
	s.cmu.Lock()
	defer s.cmu.Unlock()
	st := s.loadCharge()
	fn(&st)
	s.chargeAt = time.Time{}
	return s.saveCharge(st)
}

// count runs a small count query; -1 on error.
func (s *Service) count(ctx context.Context, q string, args ...any) int {
	if s.Store == nil {
		return -1
	}
	var n int
	if err := s.Store.Read().QueryRowContext(ctx, q, args...).Scan(&n); err != nil {
		return -1
	}
	return n
}

// checks lists what must be true before an app moves to Harbor.
func (s *Service) checks(ctx context.Context, app string, cards []Card, scores map[string]PracticeScore, link map[string]linkTestApp) []SwitchCheck {
	out := []SwitchCheck{}
	if app == "cleanuparr" {
		return s.cleanupChecks(ctx)
	}
	if app == "bazarr" {
		return s.bazarrChecks(ctx)
	}
	if app == "seerr" {
		return s.seerrChecks(ctx, link)
	}
	kinds := map[string][]string{"radarr": {"movies"}, "sonarr": {"shows", "anime"}, "lidarr": {"albums"}}[app]
	// Practice score (movies and shows only: Lidarr has no score yet).
	for _, k := range kinds {
		p, ok := scores[k]
		if !ok {
			continue
		}
		c := SwitchCheck{Name: "Practice score: " + kindNames[k], OK: p.Ready, Line: p.Line, Must: true}
		if k == "anime" && p.Scored == 0 {
			c.OK, c.Must, c.Line = true, false, "No anime downloads this week to compare. That's fine."
		}
		out = append(out, c)
	}
	for _, c := range cards {
		for _, k := range kinds {
			if c.Kind == k {
				out = append(out, SwitchCheck{Name: "A week of good pretend asks: " + c.Name, OK: c.Green >= GreenNights,
					Line: fmt.Sprintf("%d of 7 good nights in a row.", min(c.Green, GreenNights)), Must: true})
			}
		}
	}
	if a, ok := link[app]; ok {
		line := "Every call Glowfin's fixers make works on Angler."
		if !a.OK {
			bad := []string{}
			for _, c := range a.Checks {
				if !c.OK {
					bad = append(bad, c.Name)
				}
			}
			line = "These don't work on Angler yet: " + strings.Join(bad, ", ") + "."
			if a.Note != "" {
				line = a.Note
			}
		}
		out = append(out, SwitchCheck{Name: "Glowfin's connection", OK: a.OK, Line: line, Must: true})
	} else {
		out = append(out, SwitchCheck{Name: "Glowfin's connection", OK: false, Line: "Glowfin's helper hasn't answered the test yet.", Must: true})
	}
	n := s.count(ctx, "SELECT count(*) FROM sources WHERE state = 'enabled'")
	sites := SwitchCheck{Name: "Search sites on in Angler", OK: n > 0, Must: true, Link: "/settings/sources",
		Line: plural(n, "site is", "sites are") + " switched on."}
	if n <= 0 {
		sites.Line = "No search site is switched on in Angler yet. Link Prowlarr in Settings › Search sites."
		// Sites from Prowlarr arrive paused, so a person turns them on.
		if p := s.count(ctx, "SELECT count(*) FROM sources"); p > 0 {
			sites.Line = fmt.Sprintf("%s here but paused, as sites from Prowlarr arrive. Press Resume on each in Settings › Search sites.", plural(p, "site is", "sites are"))
		}
	}
	out = append(out, sites)
	out = append(out, s.downloaderCheck(ctx))
	// What's new in the old app since the last Import (a warning only).
	if gets(app) {
		// Gap check S1: compared title by title (not by totals), named, and
		// the button waits: a show that isn't in Harbor would stop getting
		// episodes the moment its old app stops. No answer is red too.
		var list []map[string]any
		var missing []string
		var haveErr error
		listErr := errNoOldKey
		if base, key, ok := s.oldApp(ctx, app); ok {
			path := map[string]string{"radarr": "/api/v3/movie", "sonarr": "/api/v3/series", "lidarr": "/api/v1/artist"}[app]
			listErr = s.oldGet(ctx, base, key, path, url.Values{}, &list)
		}
		if listErr == nil {
			missing, haveErr = s.notInHarbor(ctx, map[string]string{"radarr": "movie", "sonarr": "show", "lidarr": "artist"}[app], list)
		}
		out = append(out, everythingIn(app, list, listErr, missing, haveErr))
	}
	if app == "radarr" || app == "sonarr" {
		if app == "sonarr" {
			// Fixer 11: Requests (through Seerr) counts seasons the TMDB way.
			// Harbor's shows follow TMDB unless one was set to another list.
			n := s.count(ctx, "SELECT count(*) FROM titles WHERE kind = 'show' AND state != 'removed' AND metadata_source != 'tmdb'")
			c := SwitchCheck{Name: "Seasons count the same as Requests", OK: n == 0,
				Line: "Every show follows TMDB's seasons, as Requests does, so arcs split into seasons always match."}
			if n > 0 {
				c.Line = fmt.Sprintf("%s another list's seasons, so Requests may count their seasons differently. Switch them to TMDB on each show's page if a season looks missing in Requests.", plural(n, "show follows", "shows follow"))
			}
			out = append(out, c)
		}
		var helpers []string
		if container("recyclarr") != "" {
			helpers = append(helpers, "Recyclarr starts sending your TRaSH quality rules to Angler instead")
		}
		if container("unpackerr") != "" {
			helpers = append(helpers, "Unpackerr stops once Radarr and Sonarr have both moved, because Angler unpacks downloads itself")
		}
		if len(helpers) > 0 {
			out = append(out, SwitchCheck{Name: "Helpers follow", OK: true, Line: strings.Join(helpers, ". ") + "."})
		}
	}
	return out
}

type linkTestApp struct {
	By     string `json:"by"`
	OK     bool   `json:"ok"`
	Note   string `json:"note"`
	Checks []struct {
		Name string `json:"name"`
		OK   bool   `json:"ok"`
	} `json:"checks"`
}

// gets says an old app gets titles itself, so before it stops everything it
// looks after must be in Harbor and its own downloads must be finished.
func gets(app string) bool { return app == "radarr" || app == "sonarr" || app == "lidarr" }

// notInHarbor names the old app's titles Harbor doesn't have, matched by
// TVDB or TMDB id (MusicBrainz for artists), or by name and year when an id
// is missing.
func (s *Service) notInHarbor(ctx context.Context, kind string, list []map[string]any) ([]string, error) {
	if s.Store == nil {
		return nil, fmt.Errorf("no library")
	}
	rows, err := s.Store.Read().QueryContext(ctx, "SELECT name, COALESCE(year, 0), source_ids FROM titles WHERE kind = ? AND state != 'removed'", kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	have := map[string]bool{}
	for rows.Next() {
		var name, ids string
		var year int
		if rows.Scan(&name, &year, &ids) != nil {
			continue
		}
		have[fmt.Sprintf("name:%s:%d", strings.ToLower(strings.TrimSpace(name)), year)] = true
		var m map[string]any
		if json.Unmarshal([]byte(ids), &m) == nil {
			for k, v := range m {
				have[k+":"+strings.TrimSpace(fmt.Sprint(v))] = true
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.foldersHere(ctx, kind, have); err != nil {
		return nil, err
	}
	return missingFrom(have, list), nil
}

// foldersHere adds the folder each title uses. The old app can know a show
// under another id (Sonarr's "The Blacklist (2014)" is The Blacklist from
// 2013): when Harbor looks after that very folder, nothing is left behind.
func (s *Service) foldersHere(ctx context.Context, kind string, have map[string]bool) error {
	rows, err := s.Store.Read().QueryContext(ctx, `SELECT f.path, v.folder_name FROM versions v JOIN titles t ON t.id = v.title_id
  JOIN library_folders f ON f.id = v.library_folder_id WHERE t.kind = ? AND t.state != 'removed'`, kind)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var lib, name string
		if err := rows.Scan(&lib, &name); err != nil {
			return err
		}
		if k := folderKey(lib + "/" + name); name != "" && k != "" {
			have[k] = true
		}
	}
	return rows.Err()
}

// folderKey is a title's folder and the library folder it sits in. The parts
// before that can differ between the two apps.
func folderKey(p string) string {
	parts := strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' })
	if len(parts) < 2 {
		return ""
	}
	return "folder:" + strings.ToLower(strings.Join(parts[len(parts)-2:], "/"))
}

// missingFrom is the pure half of notInHarbor.
func missingFrom(have map[string]bool, list []map[string]any) []string {
	var out []string
	for _, it := range list {
		// Lidarr's artists: two can share a name, so only the MusicBrainz id
		// counts, and Import always keeps it.
		if id := strings.ToLower(strings.TrimSpace(strOf(it["foreignArtistId"]))); id != "" {
			if name := strOf(it["artistName"]); !have["musicbrainz:"+id] {
				out = append(out, name)
			}
			continue
		}
		name, year := strOf(it["title"]), intOf(it["year"])
		found := have[fmt.Sprintf("name:%s:%d", strings.ToLower(strings.TrimSpace(name)), year)]
		for _, k := range []string{"tvdb", "tmdb", "imdb"} {
			v := strings.TrimSpace(fmt.Sprint(it[k+"Id"]))
			if f, ok := it[k+"Id"].(float64); ok {
				v = strconv.FormatInt(int64(f), 10)
			}
			if v != "" && v != "0" && v != "<nil>" && have[k+":"+v] {
				found = true
			}
		}
		if k := folderKey(strOf(it["path"])); k != "" && have[k] {
			found = true
		}
		if !found && name != "" {
			out = append(out, name)
		}
	}
	return out
}

// linkTest asks the helper to test Harbor's addresses (kept 10 minutes).
func (s *Service) linkTest(ctx context.Context, fresh bool) map[string]linkTestApp {
	s.lmu.Lock()
	defer s.lmu.Unlock()
	if !fresh && time.Since(s.linkAt) < 10*time.Minute && s.linkMemo != nil {
		return s.linkMemo
	}
	var out struct {
		Apps map[string]linkTestApp `json:"apps"`
	}
	c, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	if err := s.getJSON(c, "link-test", &out); err != nil {
		return map[string]linkTestApp{}
	}
	s.linkMemo, s.linkAt = out.Apps, time.Now()
	return out.Apps
}

// Apps builds the switch-over list.
func (s *Service) Apps(ctx context.Context) []SwitchApp {
	s.cmu.Lock()
	st := s.loadCharge()
	s.cmu.Unlock()
	cards := s.Cards(ctx)
	scores := s.Scores(time.Now())
	link := s.linkTest(ctx, false)
	out := []SwitchApp{}
	for _, app := range OldApps {
		a := SwitchApp{App: app, Name: appName(app), Job: appJobs[app], State: "old"}
		if e, ok := st.Apps[app]; ok {
			a.State, a.Since, a.CanBack = "harbor", e.Since, true
			a.Line = movedLine(app)
			if _, req := st.Apps["seerr"]; req && (app == "radarr" || app == "sonarr") {
				a.CanBack = false
				if containerState(container(app)) != "running" {
					a.Line = "Angler does this now. Put Seerr back first: Requests go straight to Angler while Seerr is moved."
				}
			}
		}
		if p, ok := st.Pending[app]; ok {
			a.State, a.Since = "moving", p.Since
			a.Line = p.Note
		}
		if a.State == "old" {
			if why, later := laterApps[app]; later {
				a.State, a.Line = "later", why
			} else {
				a.Checks = s.checks(ctx, app, cards, scores, link)
				a.CanMove = true
				for _, c := range a.Checks {
					if c.Must && !c.OK {
						a.CanMove = false
					}
				}
				// One at a time, in order.
				for _, before := range OldApps {
					if before == app {
						break
					}
					if _, done := st.Apps[before]; !done && laterApps[before] == "" {
						a.CanMove = false
						a.Line = appName(before) + " goes first."
						break
					}
				}
				if a.Line == "" {
					a.Line = map[bool]string{true: "Every check is green. Angler can take over.", false: "Angler takes over once every check below is green."}[a.CanMove]
				}
			}
		}
		out = append(out, a)
	}
	return out
}

// tellTower leaves an ask file for benflix-health.sh.
func (s *Service) tellTower(action, name string) error {
	if s.ConfigDir == "" {
		return fmt.Errorf("no config folder")
	}
	dir := filepath.Join(s.ConfigDir, "tower-asks")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	body, _ := json.Marshal(map[string]any{"t": time.Now().Unix(), "name": name, "action": action, "by": "Harbor switch-over"})
	// A start and a stop for the same app cancel out: only the newest counts.
	if other := map[string]string{"start": "stop", "stop": "start"}[action]; other != "" {
		_ = os.Remove(filepath.Join(dir, other+"__"+name+".want"))
	}
	return os.WriteFile(filepath.Join(dir, action+"__"+name+".want"), body, 0o644)
}

// container finds the old app's container on Tower (tower.json).
func container(app string) string {
	dir := tower.HealthDirFromEnv()
	if dir == "" {
		return ""
	}
	b, err := os.ReadFile(filepath.Join(dir, "tower.json"))
	if err != nil {
		return ""
	}
	var tf struct {
		Apps []struct {
			Name string `json:"name"`
		} `json:"apps"`
	}
	if json.Unmarshal(b, &tf) != nil {
		return ""
	}
	best := ""
	for _, a := range tf.Apps {
		n := strings.ToLower(a.Name)
		if strings.Contains(n, app) && (best == "" || len(a.Name) < len(best)) {
			best = a.Name
		}
	}
	return best
}

// containerState is "running", "exited"... from tower.json, or "".
func containerState(name string) string {
	dir := tower.HealthDirFromEnv()
	b, err := os.ReadFile(filepath.Join(dir, "tower.json"))
	if dir == "" || err != nil {
		return ""
	}
	var tf struct {
		Apps []struct {
			Name  string `json:"name"`
			State string `json:"state"`
		} `json:"apps"`
	}
	_ = json.Unmarshal(b, &tf)
	for _, a := range tf.Apps {
		if a.Name == name {
			return a.State
		}
	}
	return ""
}

// ---------------------------------------------------------------- Seerr

// harborHostPort is Harbor as Seerr reaches it (HARBOR_ADDRESS's host).
func harborHostPort() (string, int) {
	u, err := url.Parse(os.Getenv("HARBOR_ADDRESS"))
	if err != nil || u.Hostname() == "" {
		return "", 0
	}
	port := 6262
	if p, err := strconv.Atoi(u.Port()); err == nil && p > 0 {
		port = p
	}
	if ip := net.ParseIP(u.Hostname()); ip == nil && !strings.Contains(u.Hostname(), ".") {
		return "", 0
	}
	return u.Hostname(), port
}

func (s *Service) seerrDo(ctx context.Context, method, path string, in, out any) error {
	base, key, ok := s.oldApp(ctx, "seerr")
	if !ok {
		return fmt.Errorf("Seerr isn't connected (add it once on Settings › Bring in the old apps)")
	}
	var body io.Reader
	if in != nil {
		b, _ := json.Marshal(in)
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(base, "/")+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("X-Api-Key", key)
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := s.client().Do(req)
	if err != nil {
		return fmt.Errorf("Seerr didn't answer")
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if res.StatusCode >= 300 {
		var e struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(b, &e) == nil && e.Message != "" {
			return fmt.Errorf("Seerr answered %d (%s)", res.StatusCode, e.Message)
		}
		return fmt.Errorf("Seerr answered %d", res.StatusCode)
	}
	if out != nil {
		return json.Unmarshal(b, out)
	}
	return nil
}

// seerrPoint points every one of Seerr's servers for app (radarr or sonarr)
// at Harbor, or back at the saved old ones. The old ones are written down
// before the first change.
func (s *Service) seerrPoint(ctx context.Context, app string, back []map[string]any) error {
	var servers []map[string]any
	if err := s.seerrDo(ctx, http.MethodGet, "/api/v1/settings/"+app, nil, &servers); err != nil {
		return err
	}
	if back != nil {
		host, port := harborHostPort()
		for _, old := range back {
			if atHarbor(old, app, host, port, "") {
				continue // kept by an older Harbor after it had already moved
			}
			id := intOf(old["id"])
			if err := s.seerrDo(ctx, http.MethodPut, fmt.Sprintf("/api/v1/settings/%s/%d", app, id), seerrBody(old), nil); err != nil {
				return err
			}
		}
		return nil
	}
	host, port := harborHostPort()
	if host == "" {
		return fmt.Errorf("Angler doesn't know its own address on Tower (HARBOR_ADDRESS)")
	}
	key := ""
	for a, l := range s.Link(ctx) {
		if a == app {
			key = l.Key
		}
	}
	if key == "" {
		return fmt.Errorf("Angler couldn't make a %s key for Seerr", appName(app))
	}
	conn := map[string]any{"hostname": host, "port": port, "apiKey": key, "useSsl": false, "baseUrl": "/" + app}
	var test struct {
		Profiles    []map[string]any `json:"profiles"`
		RootFolders []map[string]any `json:"rootFolders"`
	}
	if err := s.seerrDo(ctx, http.MethodPost, "/api/v1/settings/"+app+"/test", conn, &test); err != nil {
		return fmt.Errorf("Seerr couldn't reach Angler's %s address: %v", appName(app), err)
	}
	// Gap check S5: a quality or folder name that matches nothing used to
	// fall back to the first in Harbor's list without a word, so anime asks
	// could land in the Shows folder or under the wrong rules. Now the move
	// stops at this step and says which name it could not match.
	changed := []map[string]any{}
	for _, sv := range servers {
		nw := map[string]any{}
		for k, v := range sv {
			nw[k] = v
		}
		for k, v := range conn {
			nw[k] = v
		}
		p, err := seerrPick(app, "quality choice", strOf(sv["activeProfileName"]), test.Profiles, "name")
		if err != nil {
			return err
		}
		nw["activeProfileId"], nw["activeProfileName"] = intOf(p["id"]), strOf(p["name"])
		d, err := seerrPick(app, "folder", strOf(sv["activeDirectory"]), test.RootFolders, "path")
		if err != nil {
			return err
		}
		nw["activeDirectory"] = strOf(d["path"])
		if app == "sonarr" {
			ap, err := seerrPick(app, "anime quality choice", strOf(sv["activeAnimeProfileName"]), test.Profiles, "name")
			if err != nil {
				return err
			}
			nw["activeAnimeProfileId"], nw["activeAnimeProfileName"] = intOf(ap["id"]), strOf(ap["name"])
			ad, err := seerrPick(app, "anime folder", strOf(sv["activeAnimeDirectory"]), test.RootFolders, "path")
			if err != nil {
				return err
			}
			nw["activeAnimeDirectory"] = strOf(ad["path"])
		}
		changed = append(changed, nw)
	}
	old := oldSeerr(servers, s.savedSeerr(app), func(sv map[string]any) bool { return atHarbor(sv, app, host, port, key) })
	if err := s.keepSeerr(app, old); err != nil {
		return fmt.Errorf("Angler couldn't write down Seerr's settings first (%v), so it changed nothing", err)
	}
	for _, nw := range changed {
		if err := s.seerrDo(ctx, http.MethodPut, fmt.Sprintf("/api/v1/settings/%s/%d", app, intOf(nw["id"])), seerrBody(nw), nil); err != nil {
			return err
		}
	}
	return nil
}

// seerrPick finds Seerr's saved quality choice or folder in Harbor's list:
// the same name, then the name Import gives a copied choice ("HD (sonarr)"),
// then the same last folder name. With nothing saved, or only one to choose
// from, there is nothing to get wrong. Otherwise it is an error that names
// the choices.
func seerrPick(app, what, want string, list []map[string]any, field string) (map[string]any, error) {
	want = strings.TrimSpace(want)
	if len(list) == 0 {
		return map[string]any{}, nil
	}
	for _, p := range list {
		if strings.EqualFold(strOf(p[field]), want) {
			return p, nil
		}
	}
	if want == "" || len(list) == 1 {
		return list[0], nil
	}
	var same []map[string]any
	for _, p := range list {
		v := strOf(p[field])
		if strings.EqualFold(v, want+" ("+app+")") ||
			field == "path" && strings.EqualFold(filepath.Base(strings.TrimRight(v, "/")), filepath.Base(strings.TrimRight(want, "/"))) {
			same = append(same, p)
		}
	}
	if len(same) == 1 {
		return same[0], nil
	}
	var names []string
	for _, p := range list {
		names = append(names, strOf(p[field]))
	}
	return nil, fmt.Errorf("Seerr's %s %q for %s has no match in Angler (Angler has: %s). Give one of Angler's the same name, or pick one of these in Seerr",
		what, want, appName(app), strings.Join(names, ", "))
}

// seerrBody copies a server as Seerr's GET gave it, without the fields
// Seerr's API marks read-only. Seerr checks every request against its API
// description and answers 400 when a read-only field such as "id" is sent
// back in a PUT.
func seerrBody(sv map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range sv {
		if k == "id" {
			continue
		}
		out[k] = v
	}
	return out
}

func (s *Service) savedSeerr(app string) []map[string]any {
	if s.ConfigDir == "" {
		return nil
	}
	b, err := os.ReadFile(filepath.Join(s.ConfigDir, "harbor-seerr-"+app+".json"))
	if err != nil {
		return nil
	}
	var out []map[string]any
	_ = json.Unmarshal(b, &out)
	return out
}

// ---------------------------------------------------------------- the steps

// advance moves every pressed switch one step on. Run calls it every 10
// minutes, and the page after each press.
func (s *Service) advance(ctx context.Context) {
	s.cmu.Lock()
	st := s.loadCharge()
	s.cmu.Unlock()
	for app, p := range st.Pending {
		s.step(ctx, app, p)
	}
	s.stuckFollow(ctx) // also covers an app moved before this rule existed
	s.clearDoneFollow(ctx)
}

func (s *Service) setPending(app string, p *pendingSwitch) {
	_ = s.chargeSet(func(st *chargeState) {
		if p == nil {
			delete(st.Pending, app)
		} else {
			st.Pending[app] = *p
		}
	})
}

func (s *Service) step(ctx context.Context, app string, p pendingSwitch) {
	name := container(app)
	if p.Back {
		if app == "radarr" || app == "sonarr" {
			if saved := s.savedSeerr(app); saved != nil {
				if err := s.seerrPoint(ctx, app, saved); err != nil {
					p.Note = "Couldn't point Seerr back at " + appName(app) + ": " + err.Error() + ". Angler tries again in 10 minutes."
					s.setPending(app, &p)
					return
				}
			}
		}
		if name != "" {
			_ = s.tellTower("start", name)
		}
		_ = s.chargeSet(func(st *chargeState) {
			delete(st.Pending, app)
			delete(st.Apps, app)
			st.Back[app] = time.Now().UTC().Format(time.RFC3339)
		})
		s.stuckFollow(ctx)
		s.clearDoneFollow(ctx)
		s.helperApps(app, false)
		if app == "seerr" {
			s.requestsFollow(ctx) // Glowfin's Requests go back to Seerr
		}
		return
	}
	if app == "seerr" {
		s.seerrMove(ctx, p) // Glowfin's Requests talk to Harbor (requests_door.go)
		return
	}
	if app == "cleanuparr" {
		p.Step = "stop" // the faster stuck rule follows below (stuckFollow)
	}
	if app == "bazarr" {
		p.Step = "stop" // Harbor's own subtitles part looks for subtitles from now on
	}
	if p.Step == "mode" {
		if watchOnly() {
			if since, _ := time.Parse(time.RFC3339, p.Since); time.Since(since) > 30*time.Minute {
				p.Note = "Tower hasn't set Angler up again yet. It needs Tower's next hourly update first (Angler asks again now)."
			} else {
				p.Note = "Tower is setting Angler up again with its media folder writable. This takes a minute or two, and Angler's page blinks once."
			}
			_ = s.tellTower("mode", "full")
			s.setPending(app, &p)
			return
		}
		p.Step = "seerr"
	}
	if p.Step == "seerr" {
		if app == "radarr" || app == "sonarr" {
			if _, _, ok := s.oldApp(ctx, "seerr"); ok {
				if err := s.seerrPoint(ctx, app, nil); err != nil {
					p.Note = "Couldn't point Seerr at Angler: " + err.Error() + ". Angler tries again in 10 minutes."
					s.setPending(app, &p)
					return
				}
			}
		}
		p.Step = "stop"
	}
	// Harbor takes the job, then the old app stops.
	if p.Step != "drain" {
		_ = s.chargeSet(func(st *chargeState) {
			st.Apps[app] = chargeEntry{Since: time.Now().UTC().Format(time.RFC3339), By: "Ben"}
		})
		s.stuckFollow(ctx)
		s.clearDoneFollow(ctx)
		if gets(app) {
			p.Step, p.Drain = "drain", time.Now().UTC().Format(time.RFC3339)
		}
	}
	// Gap check S2: downloads the old app had already started would be left
	// behind if it stopped now (nobody files them). So it keeps running
	// until its download list is empty, at most drainMax.
	if p.Step == "drain" {
		since, _ := time.Parse(time.RFC3339, p.Drain)
		n, ok := s.oldQueue(ctx, app)
		if note := drainNote(app, n, ok, maybeRunning(name), time.Since(since)); note != "" {
			p.Note = note
			s.setPending(app, &p)
			return
		}
	}
	s.setPending(app, nil)
	if name != "" && containerState(name) == "running" {
		_ = s.tellTower("stop", name)
	}
	s.helperApps(app, true)
}

// drainMax is how long a moved Radarr, Sonarr or Lidarr may keep running to finish
// the downloads it had started.
const drainMax = 3 * time.Hour

// oldQueue counts the downloads still in the old app's list. ok is false
// when the old app can't be asked (drainNote decides what that means).
func (s *Service) oldQueue(ctx context.Context, app string) (int, bool) {
	base, key, ok := s.oldApp(ctx, app)
	if !ok {
		return 0, false
	}
	var q struct {
		TotalRecords int `json:"totalRecords"`
	}
	path := "/api/v3/queue"
	if app == "lidarr" {
		path = "/api/v1/queue"
	}
	if err := s.oldGet(ctx, base, key, path, url.Values{"pageSize": {"1"}}, &q); err != nil {
		return 0, false
	}
	return q.TotalRecords, true
}

// helperApps moves the two small helpers of Radarr and Sonarr with them
// (fixer 6). Recyclarr keeps Ben's TRaSH quality rules in step: it is
// pointed at Harbor's side instead, so the same rules land in Harbor's Pick
// rules every night. Unpackerr unpacks downloads for Radarr and Sonarr;
// Harbor unpacks by itself, so Unpackerr stops once both have moved and
// starts again when either is put back.
func (s *Service) helperApps(app string, moved bool) {
	if app != "radarr" && app != "sonarr" {
		return
	}
	s.deleteRule(context.Background(), moved) // fixer 16
	if c := container("recyclarr"); c != "" {
		to := "old"
		if moved {
			to = "harbor"
		}
		_ = s.tellTower("recyclarr", app+"-"+to)
	}
	c := container("unpackerr")
	if c == "" {
		return
	}
	s.cmu.Lock()
	st := s.loadCharge()
	s.cmu.Unlock()
	_, r := st.Apps["radarr"]
	_, so := st.Apps["sonarr"]
	switch {
	case r && so && containerState(c) == "running":
		_ = s.tellTower("stop", c)
	case !(r && so) && containerState(c) != "running":
		_ = s.tellTower("start", c)
	}
}

func (s *Service) switchApps(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("fresh") == "1" {
		s.linkTest(r.Context(), true)
	}
	s.advance(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"apps": s.Apps(r.Context()), "watch_only": watchOnly()})
}

// switchMove starts moving an app to Harbor; switchBack puts it back.
func (s *Service) switchMove(w http.ResponseWriter, r *http.Request) {
	app := r.PathValue("app")
	for _, a := range s.Apps(r.Context()) {
		if a.App != app {
			continue
		}
		if !a.CanMove {
			writeErr(w, http.StatusConflict, appName(app)+" can't move yet: "+a.Line)
			return
		}
		if app == "radarr" || app == "sonarr" {
			s.resumeDownloaders(r.Context())
		}
		p := pendingSwitch{Since: time.Now().UTC().Format(time.RFC3339), Step: "mode"}
		s.setPending(app, &p)
		s.step(context.WithoutCancel(r.Context()), app, p)
		writeJSON(w, http.StatusAccepted, map[string]string{"words": "Moving " + appJobs[app] + " to Angler. This page shows each step."})
		return
	}
	writeErr(w, http.StatusNotFound, "That isn't one of the old apps.")
}

func (s *Service) switchBack(w http.ResponseWriter, r *http.Request) {
	app := r.PathValue("app")
	s.cmu.Lock()
	_, done := s.loadCharge().Apps[app]
	s.cmu.Unlock()
	if !done {
		writeErr(w, http.StatusConflict, appName(app)+" already does this job.")
		return
	}
	for _, a := range s.Apps(r.Context()) {
		if a.App == app && !a.CanBack && a.State == "harbor" {
			writeErr(w, http.StatusConflict, a.Line)
			return
		}
	}
	p := pendingSwitch{Since: time.Now().UTC().Format(time.RFC3339), Back: true, Note: "Putting " + appName(app) + " back…"}
	s.setPending(app, &p)
	s.step(context.WithoutCancel(r.Context()), app, p)
	writeJSON(w, http.StatusAccepted, map[string]string{"words": appName(app) + " starts again within a minute and does its job as before."})
}
