package tower

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

// towerFile is tower.json, written every minute by benflix-health.sh.
type towerFile struct {
	T       int64       `json:"t"`
	Unraid  string      `json:"unraid"`
	Drives  []driveRow  `json:"drives"`
	Apps    []appRow    `json:"apps"`
	Updates *int        `json:"updates"`
	Parity  *parityInfo `json:"parity"`
	ParCron string      `json:"parity_cron"`
	Mover   string      `json:"mover_cron"`
	Asks    []askDone   `json:"asks_done"`
	// Outside is the internet name Glowfin is reached by away from home
	// ("https://name.duckdns.org"; Glowfin's helper learns it).
	Outside string `json:"outside"`
	// UpdateLog is the end of Tower's hourly update log (autosetup.log).
	UpdateLog []string `json:"update_log"`
	// CopyOff is the last copy off a failing disk (failing.go).
	CopyOff *copyOff `json:"copy_off"`
}

type driveRow struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Device   string `json:"device"`
	SizeKB   int64  `json:"size_kb"`
	FsSizeKB int64  `json:"fs_size_kb"`
	FsFreeKB int64  `json:"fs_free_kb"`
	Temp     *int   `json:"temp"`
	Errors   int    `json:"errors"`
	Status   string `json:"status"`
	Color    string `json:"color"`
	Rotation int    `json:"rotational"`
}

type appRow struct {
	Name   string `json:"name"`
	State  string `json:"state"`
	Status string `json:"status"`
	Image  string `json:"image"`
}

type parityInfo struct {
	Last   int64 `json:"last"`
	Secs   int64 `json:"secs"`
	Errors *int  `json:"errors"`
	Code   *int  `json:"code"`
}

type askDone struct {
	T      int64  `json:"t"`
	Name   string `json:"name"`
	Action string `json:"action"`
	OK     bool   `json:"ok"`
}

func readTowerFile(dir string) (*towerFile, bool) {
	if dir == "" {
		return nil, false
	}
	b, err := os.ReadFile(filepath.Join(dir, "tower.json"))
	if err != nil {
		return nil, false
	}
	var tf towerFile
	if json.Unmarshal(b, &tf) != nil {
		return nil, false
	}
	return &tf, true
}

// DriveView is one drive in plain words.
type DriveView struct {
	Name   string `json:"name"`
	Label  string `json:"label"`
	Kind   string `json:"kind"` // parity, data, cache
	Size   int64  `json:"size"`
	Used   int    `json:"used_pct"` // -1 for parity (no files)
	Free   int64  `json:"free"`
	Temp   *int   `json:"temp"`
	Asleep bool   `json:"asleep"`
	Errors int    `json:"errors"`
	Tone   string `json:"tone"` // ok, amber, red
	Words  string `json:"words"`
	Note   string `json:"note,omitempty"`
}

func driveLabel(d driveRow) (label, kind string) {
	n := strings.ToLower(d.Name)
	switch {
	case strings.HasPrefix(n, "parity"):
		label, kind = "Parity", "parity"
		if n == "parity2" {
			label = "Parity 2"
		}
	case strings.HasPrefix(n, "disk"):
		label, kind = "Disk "+strings.TrimPrefix(n, "disk"), "data"
	default:
		label, kind = strings.ToUpper(n[:1])+n[1:], "cache"
		if strings.EqualFold(d.Type, "Cache") || strings.HasPrefix(n, "cache") {
			label = "Cache"
			if rest := strings.TrimPrefix(n, "cache"); rest != "" {
				label += " " + rest
			}
		}
	}
	return label, kind
}

// driveViews turns tower.json's drives into rows, parity first.
func driveViews(ds []driveRow) []DriveView {
	out := []DriveView{}
	for _, d := range ds {
		if d.Device == "" || strings.EqualFold(d.Type, "Flash") || strings.EqualFold(d.Name, "flash") {
			continue
		}
		label, kind := driveLabel(d)
		v := DriveView{Name: d.Name, Label: label, Kind: kind, Size: d.SizeKB * 1024, Used: -1, Temp: d.Temp, Errors: d.Errors, Tone: "ok", Words: "Healthy"}
		if kind != "parity" && d.FsSizeKB > 0 {
			v.Used = int(float64(d.FsSizeKB-d.FsFreeKB) / float64(d.FsSizeKB) * 100)
			v.Free = d.FsFreeKB * 1024
			if v.Size == 0 {
				v.Size = d.FsSizeKB * 1024
			}
		}
		if kind == "parity" {
			v.Note = "Keeps the others safe"
		}
		v.Asleep = d.Temp == nil && d.Rotation == 1 && strings.HasSuffix(d.Color, "-blink")
		st := strings.ToUpper(d.Status)
		switch {
		case st != "" && st != "DISK_OK":
			v.Tone, v.Words = "red", "Needs a look"
			if strings.Contains(st, "DSBL") || strings.Contains(st, "INVALID") {
				v.Words = "Not in use"
			}
			if strings.Contains(st, "NP") {
				v.Words = "Missing"
			}
		case d.Errors > 0:
			v.Tone, v.Words = "red", "Errors"
			v.Note = fmt.Sprintf("%d read %s. Files on it still play.", d.Errors, plural(d.Errors, "error", "errors"))
		case d.Temp != nil && *d.Temp >= hotTemp(kind, d.Rotation):
			v.Tone, v.Words = "amber", "Warm"
		case v.Used >= 95:
			v.Tone, v.Words = "amber", "Almost full"
		}
		out = append(out, v)
	}
	rank := map[string]int{"parity": 0, "data": 1, "cache": 2}
	sort.SliceStable(out, func(i, j int) bool {
		if rank[out[i].Kind] != rank[out[j].Kind] {
			return rank[out[i].Kind] < rank[out[j].Kind]
		}
		return natural(out[i].Name) < natural(out[j].Name)
	})
	return out
}

func natural(s string) string {
	i := len(s)
	for i > 0 && s[i-1] >= '0' && s[i-1] <= '9' {
		i--
	}
	if i == len(s) {
		return s
	}
	n, _ := strconv.Atoi(s[i:])
	return fmt.Sprintf("%s%06d", s[:i], n)
}

func hotTemp(kind string, rot int) int {
	if kind == "cache" && rot == 0 {
		return 70
	}
	return 50
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// AppView is one app (Docker container) on Tower.
type AppView struct {
	Name    string `json:"name"`
	Nice    string `json:"nice"`
	Running bool   `json:"running"`
	Tone    string `json:"tone"` // ok, grey, red, amber
	Words   string `json:"words"`
	Game    bool   `json:"game"`
	Self    bool   `json:"self"`
	Asked   string `json:"asked,omitempty"` // restart/start/stop waiting for Tower
}

var niceNames = map[string]string{
	"jellyfin": "Jellyfin", "qbittorrent": "qBittorrent", "binhex-qbittorrentvpn": "qBittorrent", "benflix-games": "Glowfin helper",
	"harbor": "Harbor", "tdarr": "Tdarr", "binhex-sonarr": "Sonarr", "binhex-radarr": "Radarr", "sonarr": "Sonarr", "radarr": "Radarr",
	"prowlarr": "Prowlarr", "bazarr": "Bazarr", "lidarr": "Lidarr", "seerr": "Seerr", "jellyseerr": "Seerr", "romm": "Games library (RomM)",
	"mariadb": "Games database", "slskd": "slskd (Soulseek)", "flaresolverr": "Bot-check helper (FlareSolverr)", "scrutiny": "Scrutiny (drive health)",
	"nginx-proxy-manager": "Remote access (NGINX)", "nginxproxymanager": "Remote access (NGINX)", "tailscale": "Tailscale", "trailarr": "Trailarr",
	"cleanuparr": "Cleanuparr", "ampinstancemanager": "AMP (game servers)", "amp": "AMP (game servers)", "recyclarr": "Recyclarr", "suwayomi": "Manga engine",
}

var gameWords = []string{"minecraft", "palworld", "valheim", "crafty", "pterodactyl", "wings", "pelican", "amp", "gameserver", "steamcmd", "terraria", "satisfactory", "enshrouded"}

func niceName(name string) string {
	l := strings.ToLower(name)
	if n, ok := niceNames[l]; ok {
		return n
	}
	if l == "" {
		return name
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

func isGame(name string) bool {
	l := strings.ToLower(name)
	for _, w := range gameWords {
		if strings.Contains(l, w) {
			return true
		}
	}
	return false
}

// appRank puts the everyday apps first.
var appRank = []string{"jellyfin", "qbittorrent", "harbor", "benflix-games", "tdarr", "slskd"}

func rankOf(name string) int {
	l := strings.ToLower(name)
	for i, w := range appRank {
		if strings.Contains(l, w) {
			return i
		}
	}
	return len(appRank)
}

func appViews(as []appRow, pending map[string]string) []AppView {
	out := []AppView{}
	for _, a := range as {
		v := AppView{Name: a.Name, Nice: niceName(a.Name), Running: a.State == "running", Game: isGame(a.Name), Self: strings.EqualFold(a.Name, "harbor")}
		st := strings.ToLower(a.Status)
		switch {
		case a.State == "running" && strings.Contains(st, "unhealthy"):
			v.Tone, v.Words = "amber", "Running, but says it is unwell"
		case a.State == "running" && strings.Contains(st, "starting"):
			v.Tone, v.Words = "ok", "Starting"
		case a.State == "running":
			v.Tone, v.Words = "ok", "Running"
		case a.State == "restarting":
			v.Tone, v.Words = "amber", "Restarting over and over"
		case a.State == "exited" && (strings.Contains(st, "(0)") || strings.Contains(st, "(143)")):
			v.Tone, v.Words = "grey", "Stopped"
		case a.State == "exited":
			v.Tone, v.Words = "red", "Stopped by itself"
			if strings.Contains(st, "(137)") {
				v.Words = "Stopped: ran out of memory or was killed"
			}
		case a.State == "paused":
			v.Tone, v.Words = "grey", "Paused"
		default:
			v.Tone, v.Words = "grey", "Not running"
		}
		v.Asked = pending[a.Name]
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := rankOf(out[i].Name), rankOf(out[j].Name)
		if (out[i].Tone == "red") != (out[j].Tone == "red") {
			return out[i].Tone == "red"
		}
		if ri != rj {
			return ri < rj
		}
		return strings.ToLower(out[i].Nice) < strings.ToLower(out[j].Nice)
	})
	return out
}

// JobView is one of Tower's own jobs in plain words.
type JobView struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Line  string `json:"line"`
	Next  string `json:"next"`
	Tone  string `json:"tone"`
	NextT string `json:"next_at,omitempty"`
}

func clock(t time.Time) string {
	if t.Minute() == 0 {
		return t.Format("3 PM")
	}
	return t.Format("3:04 PM")
}

// dayWords says when a time is, from now: "Tonight 3 AM", "Tomorrow 2 AM",
// "Sunday 4 AM", "Dec 1".
func dayWords(t, now time.Time) string {
	y1, m1, d1 := now.Date()
	y2, m2, d2 := t.Date()
	days := int(time.Date(y2, m2, d2, 0, 0, 0, 0, t.Location()).Sub(time.Date(y1, m1, d1, 0, 0, 0, 0, now.Location())).Hours() / 24)
	switch {
	case days == 0 && t.Hour() >= 18:
		return "Tonight " + clock(t)
	case days == 0:
		return "Today " + clock(t)
	case days == 1 && t.Hour() < 6:
		return "Tonight " + clock(t)
	case days == 1:
		return "Tomorrow " + clock(t)
	case days < 7:
		return t.Format("Monday") + " " + clock(t)
	default:
		return t.Format("Jan 2")
	}
}

func pastWords(t, now time.Time) string {
	y1, m1, d1 := now.Date()
	y2, m2, d2 := t.Date()
	days := int(time.Date(y1, m1, d1, 0, 0, 0, 0, now.Location()).Sub(time.Date(y2, m2, d2, 0, 0, 0, 0, t.Location())).Hours() / 24)
	switch {
	case days == 0:
		return "Today " + clock(t)
	case days == 1 && t.Hour() >= 18:
		return "Last night " + clock(t)
	case days == 1 && t.Hour() < 6:
		return "Last night " + clock(t)
	case days == 1:
		return "Yesterday " + clock(t)
	case days < 7:
		return t.Format("Monday")
	default:
		return t.Format("Jan 2")
	}
}

func towerJobs(tf *towerFile, now time.Time) []JobView {
	var out []JobView
	if tf == nil {
		return out
	}
	// Parity check.
	pj := JobView{Key: "parity", Name: "Parity check", Tone: "ok", Line: "Checks every drive can be rebuilt"}
	if p := tf.Parity; p != nil && p.Last > 0 {
		when := time.Unix(p.Last, 0).In(now.Location())
		errs := 0
		if p.Errors != nil {
			errs = *p.Errors
		}
		pj.Line = fmt.Sprintf("%s · %d %s", when.Format("Jan 2"), errs, plural(errs, "error", "errors"))
		if errs > 0 || (p.Code != nil && *p.Code != 0) {
			pj.Tone = "amber"
			if p.Code != nil && *p.Code != 0 && errs == 0 {
				pj.Line = when.Format("Jan 2") + " · stopped before it finished"
			}
		}
	}
	if next, ok := nextCron(tf.ParCron, now); ok {
		pj.Next, pj.NextT = "Next "+dayWords(next, now), next.UTC().Format(time.RFC3339)
	} else {
		pj.Next = "Not on a schedule"
	}
	out = append(out, pj)
	// Mover.
	mj := JobView{Key: "mover", Name: "Mover", Tone: "ok", Line: "Moves downloads off the cache"}
	if next, ok := nextCron(tf.Mover, now); ok {
		mj.Next, mj.NextT = dayWords(next, now), next.UTC().Format(time.RFC3339)
	} else {
		mj.Next = "When the cache fills"
	}
	out = append(out, mj)
	// App updates: Ben presses Update in Unraid himself. Harbor never updates anything.
	uj := JobView{Key: "updates", Name: "App updates", Tone: "ok", Next: "You decide"}
	switch {
	case tf.Updates == nil:
		uj.Line = "Only when you press Update in Unraid"
	case *tf.Updates == 0:
		uj.Line = "None waiting · only when you press Update in Unraid"
	default:
		uj.Line = fmt.Sprintf("%d waiting in Unraid · only when you press Update", *tf.Updates)
	}
	out = append(out, uj)
	return out
}

// BoxLine is one line of the black box card.
type BoxLine struct {
	Tone  string `json:"tone"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

type bootRow struct {
	Boot  int64 `json:"boot"`
	Clean int   `json:"clean"`
	Bert  int   `json:"bert"`
}

type statusRow struct {
	T      int64          `json:"t"`
	Boot   int64          `json:"boot"`
	Errors map[string]int `json:"errors"`
	CPUW   string         `json:"cpuw"`
}

func readBoots(dir string) []bootRow {
	var out []bootRow
	f, err := os.Open(filepath.Join(dir, "boots.jsonl"))
	if err != nil {
		return out
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var b bootRow
		if json.Unmarshal(sc.Bytes(), &b) == nil && b.Boot > 0 {
			out = append(out, b)
		}
	}
	return out
}

func readStatus(dir string) *statusRow {
	b, err := os.ReadFile(filepath.Join(dir, "status.json"))
	if err != nil {
		return nil
	}
	var s statusRow
	if json.Unmarshal(b, &s) != nil {
		return nil
	}
	return &s
}

func spanWords(d time.Duration) string {
	days := int(d.Hours() / 24)
	switch {
	case days >= 2:
		return fmt.Sprintf("%d days", days)
	case days == 1:
		return "1 day"
	case d >= 2*time.Hour:
		return fmt.Sprintf("%d hours", int(d.Hours()))
	default:
		return "less than 2 hours"
	}
}

// blackBox writes the black box card: the last crashes in plain words and
// how long it has been fine.
func blackBox(boots []bootRow, st *statusRow, now time.Time) []BoxLine {
	var out []BoxLine
	var lastCrash int64
	for i := len(boots) - 1; i >= 0 && len(out) < 3; i-- {
		b := boots[i]
		if b.Clean == 1 {
			continue
		}
		if lastCrash == 0 {
			lastCrash = b.Boot
		}
		at := time.Unix(b.Boot, 0).In(now.Location())
		if now.Sub(at) > 30*24*time.Hour {
			break
		}
		text := at.Format("Jan 2, 3:04 PM") + " · everything came back by itself."
		if b.Bert == 1 {
			text = at.Format("Jan 2, 3:04 PM") + " · the board noted a hardware error first."
		}
		out = append(out, BoxLine{Tone: "amber", Title: "Restarted without shutting down", Text: text})
	}
	if st != nil && st.Errors != nil {
		if n := st.Errors["oom"]; n > 0 {
			out = append(out, BoxLine{Tone: "amber", Title: "Ran out of memory since it started", Text: fmt.Sprintf("Unraid stopped an app %d %s to make room.", n, plural(n, "time", "times"))})
		}
		if n := st.Errors["gpu"]; n > 0 {
			out = append(out, BoxLine{Tone: "amber", Title: "The Arc graphics card reset itself", Text: fmt.Sprintf("%d %s since Tower started. Videos carry on after a moment.", n, plural(n, "time", "times"))})
		}
	}
	up := ""
	if st != nil && st.Boot > 0 {
		up = "on for " + spanWords(now.Sub(time.Unix(st.Boot, 0)))
	}
	if lastCrash > 0 {
		t := "No crashes since"
		text := spanWords(now.Sub(time.Unix(lastCrash, 0)))
		if up != "" {
			text += " · " + up
		}
		out = append(out, BoxLine{Tone: "ok", Title: t, Text: text})
	} else {
		text := "Every restart was a clean one."
		if up != "" {
			text = "Every restart was a clean one · " + up + "."
		}
		out = append(out, BoxLine{Tone: "ok", Title: "No crashes on record", Text: text})
	}
	return out
}

// page answers GET /api/v1/harbor/tower/page.
func (s *Service) page(w http.ResponseWriter, r *http.Request) {
	now := s.now()
	dir := s.HealthDir
	tf, ok := readTowerFile(dir)
	out := map[string]any{"linked": dir != "", "tower_file": ok, "unraid": "", "up_since": nil, "drives": []DriveView{}, "apps": []AppView{}, "jobs": []JobView{}, "box": []BoxLine{}}
	if ok {
		out["unraid"] = tf.Unraid
		out["read_at"] = time.Unix(tf.T, 0).UTC().Format(time.RFC3339)
		out["stale"] = now.Sub(time.Unix(tf.T, 0)) > 5*time.Minute
		out["drives"] = driveViews(tf.Drives)
		out["apps"] = appViews(tf.Apps, s.pending(tf, now))
		out["jobs"] = towerJobs(tf, now)
		out["asks_done"] = recentAsks(tf.Asks, now)
	}
	if dir != "" {
		st := readStatus(dir)
		if st != nil && st.Boot > 0 {
			out["up_since"] = time.Unix(st.Boot, 0).UTC().Format(time.RFC3339)
		}
		out["box"] = blackBox(readBoots(dir), st, now)
	}
	out["spark"] = s.sparks(r.Context(), now)
	if sp := s.lastSpeed(); sp != nil {
		out["speed"] = sp
	}
	webserver.WriteJSON(w, http.StatusOK, out)
}

func recentAsks(as []askDone, now time.Time) []askDone {
	out := []askDone{}
	for _, a := range as {
		if now.Sub(time.Unix(a.T, 0)) < 30*time.Minute {
			out = append(out, a)
		}
	}
	return out
}
