package tower

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

// boxLine is one black box reading (every 10 seconds). Pointers may be missing.
type boxLine struct {
	T    int64    `json:"t"`
	CPU  *float64 `json:"cpu"`
	Mem  *float64 `json:"mem"`
	CT   *float64 `json:"ct"`
	AT   *float64 `json:"at"`
	UPS  *string  `json:"ups"`
	UL   *float64 `json:"ul"`
	FF   int      `json:"ff"`
	MV   int      `json:"mv"`
	Par  int      `json:"par"`
	Apps *string  `json:"apps"`
}

// pulseLine is one line of Harbor's own pulse log (every 5 minutes).
type pulseLine struct {
	T     int64    `json:"t"`
	W     *int     `json:"w,omitempty"`
	Free  *int64   `json:"f,omitempty"`
	Total *int64   `json:"ft,omitempty"`
	CT    *float64 `json:"ct,omitempty"`
	AT    *float64 `json:"at,omitempty"`
	Mem   *float64 `json:"mem,omitempty"`
	UL    *float64 `json:"ul,omitempty"`
	FF    int      `json:"ff,omitempty"`
}

const (
	pulseFile  = "harbor-pulse.jsonl"
	pulseEvery = 5 * time.Minute
	pulseKeep  = 35 * 24 * time.Hour
)

// readBox reads the black box lines between from and to, oldest first.
func readBox(dir string, from, to time.Time) []boxLine {
	if dir == "" {
		return nil
	}
	var out []boxLine
	for d := from.Truncate(24 * time.Hour).Add(-24 * time.Hour); !d.After(to.Add(24 * time.Hour)); d = d.Add(24 * time.Hour) {
		f, err := os.Open(filepath.Join(dir, "blackbox-"+d.In(to.Location()).Format("2006-01-02")+".jsonl"))
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64<<10), 1<<20)
		for sc.Scan() {
			var b boxLine
			if json.Unmarshal(sc.Bytes(), &b) != nil || b.T < from.Unix() || b.T > to.Unix() {
				continue
			}
			out = append(out, b)
		}
		f.Close()
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].T < out[j].T })
	// A day file can be read twice when the clock and the file names disagree.
	uniq := out[:0]
	var last int64 = -1
	for _, b := range out {
		if b.T != last {
			uniq = append(uniq, b)
			last = b.T
		}
	}
	return uniq
}

func (s *Service) readPulse(from, to time.Time) []pulseLine {
	p := s.path(pulseFile)
	if p == "" {
		return nil
	}
	f, err := os.Open(p)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []pulseLine
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var l pulseLine
		if json.Unmarshal(sc.Bytes(), &l) == nil && l.T >= from.Unix() && l.T <= to.Unix() {
			out = append(out, l)
		}
	}
	return out
}

// notePulse adds a line to the pulse log and drops lines older than 35 days
// once a day.
func (s *Service) notePulse(ctx context.Context) {
	p := s.path(pulseFile)
	if p == "" {
		return
	}
	now := s.now()
	l := pulseLine{T: now.Unix()}
	if n, ok := s.watchingNow(ctx); ok {
		l.W = &n
	}
	if free, total, ok := s.spaceNow(ctx); ok {
		l.Free, l.Total = &free, &total
	}
	if bs := readBox(s.HealthDir, now.Add(-2*time.Minute), now); len(bs) > 0 {
		b := bs[len(bs)-1]
		l.CT, l.AT, l.Mem, l.UL, l.FF = b.CT, b.AT, b.Mem, b.UL, b.FF
	}
	line, _ := json.Marshal(l)
	s.pulseMu.Lock()
	defer s.pulseMu.Unlock()
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	_, _ = f.Write(append(line, '\n'))
	f.Close()
	if now.Hour() == 4 && now.Minute() < 5 {
		keep := s.readPulse(now.Add(-pulseKeep), now.Add(time.Hour))
		var b strings.Builder
		for _, k := range keep {
			x, _ := json.Marshal(k)
			b.Write(x)
			b.WriteByte('\n')
		}
		if os.WriteFile(p+".tmp", []byte(b.String()), 0o644) == nil {
			_ = os.Rename(p+".tmp", p)
		}
	}
}

// Tile is one of the six tiles: what it reads and how its chart reads.
type Tile struct {
	Key   string
	Title string
	Unit  string
	Limit float64
	LimW  string
}

var tiles = map[string]Tile{
	"cpu":      {Key: "cpu", Title: "Processor", Unit: "°C", Limit: 95, LimW: "95°C: eases off by itself"},
	"arc":      {Key: "arc", Title: "Arc graphics", Unit: "°C", Limit: 90, LimW: "90°C: eases off by itself"},
	"memory":   {Key: "memory", Title: "Memory", Unit: "%", Limit: 95, LimW: "95%: Unraid stops the biggest app"},
	"watching": {Key: "watching", Title: "Watching", Unit: "people"},
	"space":    {Key: "space", Title: "Space", Unit: "bytes"},
	"power":    {Key: "power", Title: "Power", Unit: "%"},
}

// Point is one bucket of a chart. V is nil where nothing was read.
type Point struct {
	T int64    `json:"t"`
	V *float64 `json:"v"`
}

type sample struct {
	t int64
	v float64
}

// samples reads the raw values of one tile between from and to.
func (s *Service) samples(key string, from, to time.Time, box []boxLine, pulse []pulseLine) []sample {
	var out []sample
	add := func(t int64, v *float64) {
		if v != nil {
			out = append(out, sample{t, *v})
		}
	}
	switch key {
	case "cpu", "arc", "memory", "power":
		if len(box) > 0 {
			for _, b := range box {
				switch key {
				case "cpu":
					add(b.T, b.CT)
				case "arc":
					add(b.T, b.AT)
				case "memory":
					add(b.T, b.Mem)
				case "power":
					add(b.T, b.UL)
				}
			}
		}
		if len(out) == 0 || out[0].t > from.Add(time.Hour).Unix() {
			// Older than the black box keeps: Harbor's own pulse log.
			var older []sample
			for _, p := range pulse {
				if len(out) > 0 && p.T >= out[0].t {
					break
				}
				var v *float64
				switch key {
				case "cpu":
					v = p.CT
				case "arc":
					v = p.AT
				case "memory":
					v = p.Mem
				case "power":
					v = p.UL
				}
				if v != nil {
					older = append(older, sample{p.T, *v})
				}
			}
			out = append(older, out...)
		}
	case "watching":
		for _, p := range pulse {
			if p.W != nil {
				out = append(out, sample{p.T, float64(*p.W)})
			}
		}
	case "space":
		for _, p := range pulse {
			if p.Free != nil {
				out = append(out, sample{p.T, float64(*p.Free)})
			}
		}
	}
	return out
}

// buckets puts samples into n even buckets: the highest value for
// temperatures and watching, the average otherwise, the last for space.
func buckets(key string, ss []sample, from, to time.Time, n int) []Point {
	out := make([]Point, n)
	width := to.Sub(from).Seconds() / float64(n)
	sum := make([]float64, n)
	cnt := make([]int, n)
	hi := make([]float64, n)
	last := make([]float64, n)
	for i := range hi {
		hi[i] = math.Inf(-1)
	}
	for _, x := range ss {
		i := int(float64(x.t-from.Unix()) / width)
		if i < 0 || i >= n {
			continue
		}
		sum[i] += x.v
		cnt[i]++
		hi[i] = max(hi[i], x.v)
		last[i] = x.v
	}
	for i := range out {
		out[i].T = from.Add(time.Duration(float64(i+1) * width * float64(time.Second))).Unix()
		if cnt[i] == 0 {
			continue
		}
		v := sum[i] / float64(cnt[i])
		switch key {
		case "cpu", "arc", "watching":
			v = hi[i]
		case "space":
			v = last[i]
		}
		v = math.Round(v*10) / 10
		out[i].V = &v
	}
	return out
}

func spanOf(span string) (time.Duration, int) {
	switch span {
	case "week":
		return 7 * 24 * time.Hour, 84
	case "month":
		return 30 * 24 * time.Hour, 60
	default:
		return 24 * time.Hour, 96
	}
}

// sparks are the tiles' little lines: the last 24 hours, by hour.
func (s *Service) sparks(ctx context.Context, now time.Time) map[string][]Point {
	s.mu.Lock()
	if s.sparkVal != nil && now.Sub(s.sparkAt) < time.Minute {
		v := s.sparkVal
		s.mu.Unlock()
		return v
	}
	s.mu.Unlock()
	from := now.Add(-24 * time.Hour)
	box := readBox(s.HealthDir, from, now)
	pulse := s.readPulse(from, now)
	out := map[string][]Point{}
	for key := range tiles {
		out[key] = buckets(key, s.samples(key, from, now, box, pulse), from, now, 24)
	}
	s.mu.Lock()
	s.sparkVal, s.sparkAt = out, now
	s.mu.Unlock()
	return out
}

// Note is one line under the chart: what was going on.
type Note struct {
	Tone string `json:"tone"`
	Text string `json:"text"`
}

func fmtV(key string, v float64) string {
	switch key {
	case "cpu", "arc":
		return fmt.Sprintf("%d°C", int(v+0.5))
	case "memory", "power":
		return fmt.Sprintf("%d%%", int(v+0.5))
	case "watching":
		n := int(v + 0.5)
		return fmt.Sprintf("%d %s", n, plural(n, "person", "people"))
	case "space":
		return bytesWords(v)
	}
	return fmt.Sprint(v)
}

func bytesWords(b float64) string {
	switch {
	case b >= 1<<40:
		return fmt.Sprintf("%.1f TB", b/(1<<40))
	case b >= 1<<30:
		return fmt.Sprintf("%d GB", int(b/(1<<30)+0.5))
	default:
		return fmt.Sprintf("%d MB", int(b/(1<<20)+0.5))
	}
}

func whenAt(t int64, now time.Time, span string) string {
	at := time.Unix(t, 0).In(now.Location())
	if span == "day" {
		return clock(at)
	}
	return at.Format("Mon") + " " + clock(at)
}

// periods finds the runs of readings where on is true, at least min long.
func periods(box []boxLine, on func(boxLine) bool, min time.Duration) [][2]int {
	var out [][2]int
	start := -1
	for i, b := range box {
		if on(b) {
			if start < 0 {
				start = i
			}
			continue
		}
		if start >= 0 {
			if time.Duration(box[i-1].T-box[start].T)*time.Second >= min {
				out = append(out, [2]int{start, i - 1})
			}
			start = -1
		}
	}
	if start >= 0 && time.Duration(box[len(box)-1].T-box[start].T)*time.Second >= min {
		out = append(out, [2]int{start, len(box) - 1})
	}
	return out
}

// busiest is the app the black box saw most often at the top between two
// readings ("Tdarr 380%, jellyfin 20%" lists them busiest first).
func busiest(box []boxLine) string {
	count := map[string]int{}
	for _, b := range box {
		if b.Apps == nil || *b.Apps == "" {
			continue
		}
		first, _, _ := strings.Cut(*b.Apps, ",")
		name := strings.Fields(first)
		if len(name) > 0 {
			count[name[0]]++
		}
	}
	best, n := "", 0
	for k, v := range count {
		if v > n || (v == n && k < best) {
			best, n = k, v
		}
	}
	if best == "" {
		return ""
	}
	return niceName(best)
}

// notes says in plain words what was going on.
func notes(key, span string, ss []sample, box []boxLine, boots []bootRow, from, now time.Time) []Note {
	var out []Note
	if len(ss) == 0 {
		return out
	}
	t := tiles[key]
	peak := ss[0]
	low := ss[0]
	for _, x := range ss {
		if x.v > peak.v {
			peak = x
		}
		if x.v < low.v {
			low = x
		}
	}
	at := func(i int) string { return whenAt(box[i].T, now, span) }
	switch key {
	case "cpu", "arc":
		for _, p := range periods(box, func(b boxLine) bool { return b.FF > 0 }, 20*time.Minute) {
			who := busiest(box[p[0] : p[1]+1])
			line := at(p[0]) + " to " + at(p[1]) + ": videos were being converted"
			if who != "" {
				line += " (" + who + " was busiest)"
			}
			out = append(out, Note{Tone: "amber", Text: line + "."})
			if len(out) >= 3 {
				break
			}
		}
		for _, p := range periods(box, func(b boxLine) bool { return b.Par > 0 }, 30*time.Minute) {
			out = append(out, Note{Tone: "amber", Text: at(p[0]) + " to " + at(p[1]) + ": the parity check was reading every drive."})
			break
		}
		hot := "amber"
		if peak.v < t.Limit-15 {
			hot = "ok"
		}
		out = append(out, Note{Tone: hot, Text: "Hottest was " + fmtV(key, peak.v) + " at " + whenAt(peak.t, now, span) + "."})
		last := ss[len(ss)-1]
		if peak.v >= t.Limit-15 && last.v < t.Limit-25 && last.t > peak.t {
			// When did it settle?
			for _, x := range ss {
				if x.t > peak.t && x.v < t.Limit-25 {
					out = append(out, Note{Tone: "ok", Text: "Back to normal by " + whenAt(x.t, now, span) + "."})
					break
				}
			}
		}
	case "memory":
		out = append(out, Note{Tone: map[bool]string{true: "amber", false: "ok"}[peak.v >= 90], Text: "Fullest was " + fmtV(key, peak.v) + " at " + whenAt(peak.t, now, span) + "."})
		if who := busiest(box); who != "" {
			out = append(out, Note{Tone: "ok", Text: who + " was the busiest app most of the time."})
		}
	case "watching":
		if peak.v == 0 {
			out = append(out, Note{Tone: "ok", Text: "Nobody watched in this time."})
		} else {
			out = append(out, Note{Tone: "ok", Text: "Most at once: " + fmtV(key, peak.v) + " at " + whenAt(peak.t, now, span) + "."})
		}
	case "space":
		first, last := ss[0], ss[len(ss)-1]
		diff := first.v - last.v
		switch {
		case diff > 1<<30:
			out = append(out, Note{Tone: "ok", Text: "Went from " + bytesWords(first.v) + " to " + bytesWords(last.v) + " free: " + bytesWords(diff) + " of new things arrived."})
		case diff < -(1 << 30):
			out = append(out, Note{Tone: "ok", Text: "Went from " + bytesWords(first.v) + " to " + bytesWords(last.v) + " free: " + bytesWords(-diff) + " was freed up."})
		default:
			out = append(out, Note{Tone: "ok", Text: "About the same all the time: " + bytesWords(last.v) + " free."})
		}
	case "power":
		cut := false
		for _, b := range box {
			if b.UPS != nil && *b.UPS != "" && !strings.HasPrefix(strings.ToUpper(*b.UPS), "ONLINE") {
				out = append(out, Note{Tone: "red", Text: "The power went off at " + whenAt(b.T, now, span) + " and the battery box held Tower up."})
				cut = true
				break
			}
		}
		if !cut {
			out = append(out, Note{Tone: "ok", Text: "On mains power the whole time."})
		}
		out = append(out, Note{Tone: "ok", Text: "Busiest was " + fmtV(key, peak.v) + " of what the battery box can hold up, at " + whenAt(peak.t, now, span) + "."})
	}
	for _, b := range boots {
		if b.Boot >= from.Unix() && b.Boot <= now.Unix() {
			if b.Clean == 1 {
				out = append(out, Note{Tone: "ok", Text: "Tower was restarted at " + whenAt(b.Boot, now, span) + "."})
			} else {
				out = append(out, Note{Tone: "red", Text: "Tower restarted without shutting down at " + whenAt(b.Boot, now, span) + "."})
			}
		}
	}
	return out
}

// day answers GET /api/v1/harbor/tower/day?what=cpu&span=day.
func (s *Service) day(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("what")
	t, ok := tiles[key]
	if !ok {
		webserver.Fail(w, http.StatusBadRequest, "what is cpu, arc, memory, watching, space or power")
		return
	}
	span := r.URL.Query().Get("span")
	if span != "week" && span != "month" {
		span = "day"
	}
	now := s.now()
	d, n := spanOf(span)
	from := now.Add(-d)
	box := readBox(s.HealthDir, from, now)
	pulse := s.readPulse(from, now)
	ss := s.samples(key, from, now, box, pulse)
	out := map[string]any{"what": key, "span": span, "title": t.Title, "unit": t.Unit, "from": from.UTC().Format(time.RFC3339), "to": now.UTC().Format(time.RFC3339),
		"points": buckets(key, ss, from, now, n), "notes": []Note{}}
	if t.Limit > 0 {
		out["limit"] = map[string]any{"v": t.Limit, "words": t.LimW}
	}
	if len(ss) > 0 {
		peak := ss[0]
		for _, x := range ss {
			if x.v > peak.v {
				peak = x
			}
		}
		out["now"] = fmtV(key, ss[len(ss)-1].v)
		out["peak"] = fmtV(key, peak.v)
		out["peak_at"] = whenAt(peak.t, now, span)
		var boots []bootRow
		if s.HealthDir != "" {
			boots = readBoots(s.HealthDir)
		}
		out["notes"] = notes(key, span, ss, box, boots, from, now)
	}
	webserver.WriteJSON(w, http.StatusOK, out)
}
