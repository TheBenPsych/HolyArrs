package health

// Harbor: the Tower line at the top of Home (redesign 3, part 1).
//
// Home shows six Tower tiles (processor, Arc graphics, memory, watching,
// space, power) and, above them, a line per problem, worst first. The same
// problems go to the phone through the Alerts that have "health" ticked
// (Ben uses ntfy): red ones straight away, amber ones wait while it is quiet
// hours (10 PM to 9 AM on Tower's clock).
//
// Where the readings come from:
//   - Tower's own health files (Glowfin's benflix-health.sh writes them every
//     minute into appdata/benflix-health). The installer hands that folder to
//     Harbor read-only at /towerhealth (HARBOR_TOWERHEALTH_DIR). Harbor only
//     reads it. Without the folder the hardware tiles show a dash and the
//     hardware alerts are simply not checked.
//   - /proc/meminfo for memory (the container sees the whole machine).
//   - Harbor's own health checks for search sites, the download app, space,
//     and backups.
//
// Nothing here changes Tower or any app on it.

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

// harborTowerHealthDir is where Tower's health files are, or "".
func harborTowerHealthDir() string {
	if d := os.Getenv("HARBOR_TOWERHEALTH_DIR"); d != "" {
		return d
	}
	if fi, err := os.Stat("/towerhealth"); err == nil && fi.IsDir() {
		return "/towerhealth"
	}
	return ""
}

// towerStatus is the part of status.json Harbor reads.
type towerStatus struct {
	T      int64          `json:"t"`
	Boot   int64          `json:"boot"`
	Array  string         `json:"array"`
	Errors map[string]int `json:"errors"`
}

// towerReading is one black box line (every 10 seconds). Pointers are
// readings that may be missing.
type towerReading struct {
	T   int64    `json:"t"`
	CPU *float64 `json:"cpu"`
	Mem *float64 `json:"mem"`
	CT  *float64 `json:"ct"`
	AT  *float64 `json:"at"`
	AG  *float64 `json:"ag"`
	NT  *float64 `json:"nt"`
	UPS *string  `json:"ups"`
	FF  int      `json:"ff"`
}

// towerBoot is one line of boots.jsonl.
type towerBoot struct {
	Boot  int64 `json:"boot"`
	Clean int   `json:"clean"`
}

// HarborTowerInput is everything the alert rules look at. Pure data, so the
// rules can be tested.
type HarborTowerInput struct {
	Now     time.Time
	Status  *towerStatus
	Reading *towerReading
	Boots   []towerBoot
	MemUsed int64 // bytes, from /proc/meminfo (0 unknown)
	MemAll  int64
	Checks  []harborCheck
}

// harborCheck is the part of a Harbor health check the rules read.
type harborCheck struct {
	Kind, Subject, State, Message string
	Since                         time.Time
}

// HarborAlert is one line on Home and one phone message.
type HarborAlert struct {
	Key    string `json:"key"`
	Level  string `json:"level"` // red or amber
	Kind   string `json:"kind"`  // drive, heat, memory, crash, space, app, vpn, outside, backup, power, update, link
	Title  string `json:"title"`
	Text   string `json:"text"`
	Button string `json:"button,omitempty"`
	Href   string `json:"href,omitempty"`
	// Do is an API path (under /api/v1) the button posts to instead of
	// following Href (Start or Restart on a stopped app).
	Do string `json:"do,omitempty"`
}

// HarborTiles are the hardware numbers for the tiles (nil: unknown).
type HarborTiles struct {
	CPUTemp   *int    `json:"cpu_temp"`
	CPUBusy   *int    `json:"cpu_busy"`
	ArcTemp   *int    `json:"arc_temp"`
	ArcJobs   int     `json:"arc_jobs"`
	MemUsedGB *int    `json:"mem_used_gb"`
	MemAllGB  *int    `json:"mem_all_gb"`
	Power     *string `json:"power"` // "mains", "battery", or nil when there is no UPS reading
}

func ip(v float64) *int {
	n := int(v + 0.5)
	return &n
}

// harborTiles reads the tiles from the input.
func harborTiles(in HarborTowerInput) HarborTiles {
	var t HarborTiles
	r := in.Reading
	if r != nil {
		if r.CT != nil {
			t.CPUTemp = ip(*r.CT)
		}
		if r.CPU != nil {
			t.CPUBusy = ip(*r.CPU)
		}
		if r.AT != nil {
			t.ArcTemp = ip(*r.AT)
		}
		t.ArcJobs = r.FF
		if r.UPS != nil && *r.UPS != "" {
			p := "battery"
			if onMains(*r.UPS) {
				p = "mains"
			}
			t.Power = &p
		}
	}
	if t.CPUBusy == nil {
		if n := cpuNow(); n >= 0 {
			t.CPUBusy = &n
		}
	}
	if in.MemAll > 0 {
		t.MemUsedGB = ip(float64(in.MemUsed) / (1 << 30))
		t.MemAllGB = ip(float64(in.MemAll) / (1 << 30))
	}
	return t
}

func onMains(ups string) bool { return strings.HasPrefix(strings.ToUpper(ups), "ONLINE") }

// The levels at which Home and the phone speak up.
const (
	cpuHot, cpuWarm    = 85, 80 // °C; Tower's processor is safe up to 82
	arcHot, arcWarm    = 90, 85
	nvmeWarm           = 75
	memFull, memAlmost = 95, 90 // % used
	staleAfter         = 5 * time.Minute
)

// HarborTowerAlerts is every problem right now, worst first. Pure.
func HarborTowerAlerts(in HarborTowerInput) []HarborAlert {
	var out []HarborAlert
	add := func(a HarborAlert) { out = append(out, a) }
	r, st := in.Reading, in.Status
	fresh := r != nil && in.Now.Sub(time.Unix(r.T, 0)) < staleAfter

	if fresh {
		// Power cut: the battery box is holding Tower up.
		if r.UPS != nil && *r.UPS != "" && !onMains(*r.UPS) {
			add(HarborAlert{Key: "power", Level: "red", Kind: "power", Title: "Power cut.", Text: "Tower is running on the battery box. It shuts down safely by itself before the battery runs out.", Button: "See power", Href: "/tower"})
		}
		// Too hot.
		if r.CT != nil && *r.CT >= cpuWarm {
			lvl := "amber"
			if *r.CT >= cpuHot {
				lvl = "red"
			}
			add(HarborAlert{Key: "heat:cpu:" + lvl, Level: lvl, Kind: "heat", Title: fmt.Sprintf("Processor at %d°C.", *ip(*r.CT)), Text: busyWords(r) + "It is safe up to 82°C.", Button: "Open Tower", Href: "/tower"})
		}
		if r.AT != nil && *r.AT >= arcWarm {
			lvl := "amber"
			if *r.AT >= arcHot {
				lvl = "red"
			}
			add(HarborAlert{Key: "heat:arc:" + lvl, Level: lvl, Kind: "heat", Title: fmt.Sprintf("Arc graphics at %d°C.", *ip(*r.AT)), Text: busyWords(r) + "It eases off by itself when the video jobs finish.", Button: "Open Tower", Href: "/tower"})
		}
		if r.NT != nil && *r.NT >= nvmeWarm {
			add(HarborAlert{Key: "heat:nvme", Level: "amber", Kind: "heat", Title: fmt.Sprintf("Cache drive at %d°C.", *ip(*r.NT)), Text: "Fast drives slow themselves down when they get this warm.", Button: "Open Tower", Href: "/tower"})
		}
	}
	// Memory: the black box's reading, else /proc/meminfo.
	memPct := -1.0
	if fresh && r.Mem != nil {
		memPct = *r.Mem
	} else if in.MemAll > 0 {
		memPct = float64(in.MemUsed) / float64(in.MemAll) * 100
	}
	if memPct >= memAlmost {
		lvl := "amber"
		if memPct >= memFull {
			lvl = "red"
		}
		add(HarborAlert{Key: "memory:" + lvl, Level: lvl, Kind: "memory", Title: fmt.Sprintf("Memory %d%% full.", *ip(memPct)), Text: "When it runs out, Unraid stops the biggest app to make room.", Button: "Open Tower", Href: "/tower"})
	}
	if st != nil {
		if n := st.Errors["oom"]; n > 0 {
			add(HarborAlert{Key: "memory:ran-out", Level: "amber", Kind: "memory", Title: "Tower ran out of memory since it started.", Text: fmt.Sprintf("Unraid had to stop an app %d %s to make room.", n, times(n)), Button: "Open Tower", Href: "/tower"})
		}
		// Drive trouble.
		if st.Array != "" && !strings.EqualFold(st.Array, "STARTED") {
			add(HarborAlert{Key: "drive:stopped", Level: "red", Kind: "drive", Title: "The drives are stopped.", Text: "Nothing can play or download until they are started in Unraid (Main > Start).", Button: "Open Tower", Href: "/tower"})
		}
		if n := st.Errors["disk"]; n > 0 {
			add(HarborAlert{Key: "drive:errors", Level: "amber", Kind: "drive", Title: fmt.Sprintf("%d drive %s in Tower's log since it started.", n, hPlural(n, "error", "errors")), Text: "Files still play. If this number keeps growing, a drive may be failing.", Button: "See drives", Href: "/tower"})
		}
		// Readings stopped.
		if !fresh && in.Now.Sub(time.Unix(st.T, 0)) > staleAfter {
			add(HarborAlert{Key: "readings", Level: "amber", Kind: "update", Title: "Tower's health readings stopped.", Text: "The tiles may be out of date. Running Glowfin's setup command again starts them.", Button: "Open Tower", Href: "/tower"})
		}
	}
	// Restarted without shutting down, in the last day.
	if n := len(in.Boots); n > 0 {
		b := in.Boots[n-1]
		if b.Clean == 0 && in.Now.Sub(time.Unix(b.Boot, 0)) < 24*time.Hour {
			add(HarborAlert{Key: fmt.Sprintf("crash:%d", b.Boot), Level: "amber", Kind: "crash", Title: "Tower restarted without shutting down.", Text: "At " + time.Unix(b.Boot, 0).In(in.Now.Location()).Format("3:04 PM") + ". Everything came back by itself.", Button: "Open Tower", Href: "/tower"})
		}
	}
	// Harbor's own checks. Search sites that do not answer share one line.
	var quiet []harborCheck
	for _, c := range in.Checks {
		if c.State != Error && c.State != Warning {
			continue
		}
		lvl := "amber"
		if c.State == Error {
			lvl = "red"
		}
		who := c.Subject
		switch c.Kind {
		case "downloader":
			if who == "" {
				who = "The download app"
			}
			add(HarborAlert{Key: "vpn:" + who, Level: "red", Kind: "vpn", Title: who + " is not answering.", Text: "Downloads are paused until it is back. Its VPN may be off.", Button: "Open Downloads", Href: "/downloads"})
		case "source":
			quiet = append(quiet, c)
		case "disk_space", "library_folder":
			if c.Kind == "library_folder" && !strings.Contains(strings.ToLower(c.Message), "free") {
				add(HarborAlert{Key: "app:" + c.Kind + ":" + who, Level: lvl, Kind: "app", Title: nonEmpty(who, "A media folder") + " needs a look.", Text: c.Message, Button: "Open Settings", Href: "/settings"})
				continue
			}
			add(HarborAlert{Key: "space:" + who, Level: lvl, Kind: "space", Title: "Space is low" + forWho(who) + ".", Text: c.Message, Button: "Open Tower", Href: "/tower"})
		case "backups":
			if c.Message == KeyKitWarning {
				add(HarborAlert{Key: "backup", Level: "amber", Kind: "backup", Title: "Save Angler's key kit once.", Text: "It is one small file. Without it, a backup can't open your saved passwords and keys on a new server.", Button: "Open Backups", Href: "/settings/backups"})
				continue
			}
			add(HarborAlert{Key: "backup", Level: "amber", Kind: "backup", Title: "Angler's backup needs a look.", Text: c.Message, Button: "Open Settings", Href: "/settings"})
		}
	}
	if len(quiet) > 0 {
		add(quietSites(quiet, in.Now))
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Level == "red" && out[j].Level != "red" })
	return out
}

// quietSites is the one line for every search site that does not answer. The
// time is the newest one's, so it is true for all of them.
func quietSites(cs []harborCheck, now time.Time) HarborAlert {
	var names []string
	var since time.Time
	for _, c := range cs {
		names = append(names, nonEmpty(strings.TrimSuffix(c.Subject, " (Prowlarr)"), "A search site"))
		if c.Since.After(since) {
			since = c.Since
		}
	}
	sort.Strings(names)
	key := "link:" + strings.Join(names, ",")
	who := names[0]
	if n := len(names); n > 3 {
		who = fmt.Sprintf("%d search sites", n)
	} else if n > 1 {
		who = strings.Join(names[:n-1], ", ") + " and " + names[n-1]
	}
	return HarborAlert{Key: key, Level: "amber", Kind: "link", Title: who + " " + hPlural(len(names), "has", "have") + " not answered" + sinceWords(since, now) + ".",
		Text: "The other search sites still work.", Button: "Open search sites", Href: "/settings/sources"}
}

func busyWords(r *towerReading) string {
	if r.FF > 0 {
		return "A video is being converted. "
	}
	return ""
}

func hPlural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func times(n int) string { return hPlural(n, "time", "times") }

func nonEmpty(s, or string) string {
	if s == "" {
		return or
	}
	return s
}

func forWho(who string) string {
	if who == "" {
		return ""
	}
	return " on " + who
}

func sinceWords(since, now time.Time) string {
	if since.IsZero() {
		return ""
	}
	d := now.Sub(since)
	switch {
	case d < time.Hour:
		return ""
	case d < 2*time.Hour:
		return " for an hour"
	case d < 48*time.Hour:
		return fmt.Sprintf(" for %d hours", int(d.Hours()))
	default:
		return fmt.Sprintf(" for %d days", int(d.Hours()/24))
	}
}

// ----- reading the files -----

func readJSON(path string, v any) bool {
	b, err := os.ReadFile(path)
	return err == nil && json.Unmarshal(b, v) == nil
}

// lastLine is the last whole JSON line of a file (read from its tail).
func lastLine(path string) []byte {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil
	}
	const tail = 8 << 10
	off := max(fi.Size()-tail, 0)
	buf := make([]byte, fi.Size()-off)
	if _, err := f.ReadAt(buf, off); err != nil && len(buf) == 0 {
		return nil
	}
	lines := strings.Split(strings.TrimSpace(string(buf)), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if l := strings.TrimSpace(lines[i]); strings.HasPrefix(l, "{") && strings.HasSuffix(l, "}") {
			return []byte(l)
		}
	}
	return nil
}

func readTowerFiles(dir string, now time.Time) (*towerStatus, *towerReading, []towerBoot) {
	if dir == "" {
		return nil, nil, nil
	}
	var st towerStatus
	stp := &st
	if !readJSON(filepath.Join(dir, "status.json"), &st) {
		stp = nil
	}
	var rd *towerReading
	for _, day := range []time.Time{now, now.Add(-24 * time.Hour)} {
		if l := lastLine(filepath.Join(dir, "blackbox-"+day.Format("2006-01-02")+".jsonl")); l != nil {
			var r towerReading
			if json.Unmarshal(l, &r) == nil {
				rd = &r
				break
			}
		}
	}
	var boots []towerBoot
	if f, err := os.Open(filepath.Join(dir, "boots.jsonl")); err == nil {
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			var b towerBoot
			if json.Unmarshal(sc.Bytes(), &b) == nil && b.Boot > 0 {
				boots = append(boots, b)
			}
		}
		f.Close()
	}
	return stp, rd, boots
}

// readMem reads used and total bytes from /proc/meminfo.
func readMem() (used, all int64) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0, 0
	}
	defer f.Close()
	var avail int64
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) < 2 {
			continue
		}
		n, _ := strconv.ParseInt(fs[1], 10, 64)
		switch fs[0] {
		case "MemTotal:":
			all = n * 1024
		case "MemAvailable:":
			avail = n * 1024
		}
	}
	if all == 0 {
		return 0, 0
	}
	return all - avail, all
}

// harborTowerInput gathers the input now.
func (e *Engine) harborTowerInput(ctx context.Context) HarborTowerInput {
	now := e.now()
	in := HarborTowerInput{Now: now}
	in.Status, in.Reading, in.Boots = readTowerFiles(harborTowerHealthDir(), now)
	in.MemUsed, in.MemAll = readMem()
	if cs, err := List(ctx, e.Store); err == nil {
		for _, c := range cs {
			in.Checks = append(in.Checks, harborCheck{Kind: c.Kind, Subject: c.Subject, State: c.State, Message: c.Message, Since: c.Since})
		}
	}
	return in
}

// HarborExtraAlerts adds Harbor's own Tower lines that are not about the
// hardware (the nightly internet speed check, harbor/tower). Set once at start.
var HarborExtraAlerts func() []HarborAlert

// harborAlertsNow is every Tower line right now, worst first.
func harborAlertsNow(in HarborTowerInput) []HarborAlert {
	out := HarborTowerAlerts(in)
	if f := HarborExtraAlerts; f != nil {
		more := f()
		// The Issues card for three or more failing search sites already names these.
		if slices.ContainsFunc(more, func(a HarborAlert) bool { return a.Key == "harbor:sites|source" }) {
			out = slices.DeleteFunc(out, func(a HarborAlert) bool { return a.Kind == "link" })
		}
		out = append(out, more...)
		sort.SliceStable(out, func(i, j int) bool { return out[i].Level == "red" && out[j].Level != "red" })
	}
	return oncePerKey(out)
}

// oncePerKey keeps one line for each key, the worst. A full drive is told by
// the drive's check and by its media folder's, and Home can't draw one key twice.
func oncePerKey(as []HarborAlert) []HarborAlert {
	seen := map[string]bool{}
	return slices.DeleteFunc(as, func(a HarborAlert) bool {
		had := seen[a.Key]
		seen[a.Key] = true
		return had
	})
}

// ----- the phone -----

// Quiet hours: amber phone messages wait from 10 PM to 9 AM (Ben's pick).
const quietFrom, quietTo = 22, 9

func quietHour(t time.Time) bool { h := t.Hour(); return h >= quietFrom || h < quietTo }

// An alert that is still there is told again after a day (red) or a week
// (amber); Home shows it all that time anyway. One that goes away has to stay
// away for phoneCalm before its return counts as new, so a drive hovering
// around its limit is told once.
const (
	phoneRedAgain   = 24 * time.Hour
	phoneAmberAgain = 7 * 24 * time.Hour
	phoneCalm       = 6 * time.Hour
	phoneToldFile   = "harbor-phone-told.json"
)

// phoneNote is one alert the phone was told about, and when it was last
// there.
type phoneNote struct {
	At   time.Time `json:"at"`
	Seen time.Time `json:"seen"`
}

// phoneDue picks the alerts to send now and remembers them in told.
func phoneDue(as []HarborAlert, now time.Time, told map[string]phoneNote) []HarborAlert {
	var due []HarborAlert
	for _, a := range as {
		n, ok := told[a.Key]
		if ok {
			n.Seen = now
			told[a.Key] = n
		}
		again := phoneRedAgain
		if a.Level != "red" {
			if quietHour(now) {
				continue
			}
			again = phoneAmberAgain
		}
		if ok && now.Sub(n.At) < again {
			continue
		}
		told[a.Key] = phoneNote{At: now, Seen: now}
		due = append(due, a)
	}
	for k, n := range told {
		if now.Sub(n.Seen) >= phoneCalm {
			delete(told, k)
		}
	}
	return due
}

// readPhoneTold reads what the phone was told before the last restart, so an
// update does not send everything again.
func readPhoneTold(dir string) map[string]phoneNote {
	told := map[string]phoneNote{}
	if dir == "" {
		return told
	}
	if b, err := os.ReadFile(filepath.Join(dir, phoneToldFile)); err == nil {
		if json.Unmarshal(b, &told) != nil || told == nil {
			return map[string]phoneNote{}
		}
	}
	return told
}

func savePhoneTold(dir string, told map[string]phoneNote) {
	if dir == "" {
		return
	}
	path := filepath.Join(dir, phoneToldFile)
	if b, err := json.Marshal(told); err == nil && os.WriteFile(path+".tmp", b, 0o600) == nil {
		_ = os.Rename(path+".tmp", path)
	}
}

// HarborPhone checks Tower every minute and sends new problems through
// send (the Alerts with "health" ticked). It returns when ctx ends.
func (e *Engine) HarborPhone(ctx context.Context, send func(ctx context.Context, subject, text string) error) {
	if send == nil {
		return
	}
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	// Give the first health checks a moment after a start.
	first := time.NewTimer(2 * time.Minute)
	defer first.Stop()
	told := readPhoneTold(e.ConfigDir)
	var saved time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-first.C:
		case <-t.C:
		}
		as := phoneKinds(harborAlertsNow(e.harborTowerInput(ctx)))
		now := e.now()
		had := len(told)
		due := phoneDue(as, now, told)
		// Once an hour is enough to keep the "last there" times fresh.
		if len(due) > 0 || len(told) != had || (had > 0 && now.Sub(saved) >= time.Hour) {
			savePhoneTold(e.ConfigDir, told)
			saved = now
		}
		for _, a := range due {
			word := "Tower needs you"
			if a.Level != "red" {
				word = "Tower can wait"
			}
			_ = send(ctx, word+": "+strings.TrimSuffix(a.Title, "."), a.Text)
		}
	}
}

// phoneKinds keeps Tower's own hardware alerts. Harbor's health checks
// (search sites, the download app, space, backups) already reach the phone
// through HolyArrs's own "health" Alerts, so they are not sent twice.
func phoneKinds(as []HarborAlert) []HarborAlert {
	var out []HarborAlert
	for _, a := range as {
		switch a.Kind {
		case "power", "heat", "memory", "drive", "crash", "update", "outside", "harbor":
			out = append(out, a)
		case "app":
			// A Tower app that stopped by itself (harbor/tower); folder checks stay off the phone.
			if strings.HasPrefix(a.Key, "app:stopped:") {
				out = append(out, a)
			}
		}
	}
	return out
}

// ----- route -----

func (h *Handlers) harborHomeTower(w http.ResponseWriter, r *http.Request) {
	in := h.Engine.harborTowerInput(r.Context())
	var up any
	if in.Status != nil && in.Status.Boot > 0 {
		up = time.Unix(in.Status.Boot, 0).UTC().Format(time.RFC3339)
	}
	alerts := harborAlertsNow(in)
	if alerts == nil {
		alerts = []HarborAlert{}
	}
	webserver.WriteJSON(w, http.StatusOK, map[string]any{
		"linked":   in.Status != nil || in.Reading != nil,
		"up_since": up,
		"tiles":    harborTiles(in),
		"alerts":   alerts,
		"quiet":    map[string]int{"from": quietFrom, "to": quietTo},
	})
}

// ----- the Monday report -----

// harborWeekReport sums up the last 7 days for Home's Monday card: what
// arrived, the hottest the processor got, and the restarts.
func (h *Handlers) harborWeekReport(w http.ResponseWriter, r *http.Request) {
	now := h.Engine.now()
	since := now.Add(-7 * 24 * time.Hour)
	var arrived int
	_ = h.Store.Read().QueryRowContext(r.Context(), `SELECT COUNT(*) FROM files WHERE origin = 'imported' AND added_at >= ?`, since.UTC().Format(time.RFC3339)).Scan(&arrived)
	out := map[string]any{"arrived": arrived, "hottest": nil, "restarts": 0, "crashes": 0}
	dir := harborTowerHealthDir()
	if dir == "" {
		webserver.WriteJSON(w, http.StatusOK, out)
		return
	}
	hottest := -1.0
	for d := 0; d < 7; d++ {
		f, err := os.Open(filepath.Join(dir, "blackbox-"+now.Add(-time.Duration(d)*24*time.Hour).Format("2006-01-02")+".jsonl"))
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			var rd towerReading
			if json.Unmarshal(sc.Bytes(), &rd) == nil && rd.CT != nil && *rd.CT > hottest {
				hottest = *rd.CT
			}
		}
		f.Close()
	}
	if hottest >= 0 {
		out["hottest"] = int(hottest + 0.5)
	}
	_, _, boots := readTowerFiles(dir, now)
	restarts, crashes := 0, 0
	for _, b := range boots {
		if time.Unix(b.Boot, 0).After(since) {
			restarts++
			if b.Clean == 0 {
				crashes++
			}
		}
	}
	out["restarts"], out["crashes"] = restarts, crashes
	webserver.WriteJSON(w, http.StatusOK, out)
}
