package issues

import (
	"regexp"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/jobs"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/outbound"
)

// ----- outside sites -----

// refusedCode is an answer that means "you may not": a key, a sign-in or a block.
func refusedCode(code int) bool {
	return code == 401 || code == 403 || code == 407 || code == 451
}

// strictKind: for these an answer we could not read counts as a refusal even
// without a status (search and subtitle sites always tell Harbor the status).
func strictKind(kind string) bool { return kind == "source" || kind == "subtitle_site" }

// Site counts one call to an outside service.
func (s *Service) Site(r outbound.HarborResult) {
	if r.Outcome == outbound.Canceled && !r.Rested {
		return
	}
	name := r.Name
	if name == "" {
		name = kindWord(r.Kind)
	}
	key := "site|" + r.Kind + "|" + strings.ToLower(name)
	mk := func() *series { return &series{Group: "site", Kind: r.Kind, Name: name} }
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case r.Rested:
		s.bump(key, mk, "rested", 1, false)
	case r.Outcome == outbound.Success:
		s.bump(key, mk, "tries", 1, false)
		s.bump(key, mk, "worked", 1, false)
	case r.Outcome == outbound.TransientFailure:
		s.bump(key, mk, "tries", 1, false)
		s.bump(key, mk, "noanswer", 1, true)
	case r.Outcome == outbound.TerminalFailure && (refusedCode(r.Status) || r.Status == 0 && strictKind(r.Kind)):
		s.bump(key, mk, "tries", 1, false)
		v := s.bump(key, mk, "refused", 1, true)
		if r.Status != 0 {
			if v.Extra == nil {
				v.Extra = map[string]string{}
			}
			v.Extra["code"] = itoa(int64(r.Status))
		}
	default:
		// "Not found" and other plain answers: the site works.
		s.bump(key, mk, "tries", 1, false)
		s.bump(key, mk, "worked", 1, false)
	}
}

// ----- the log -----

var (
	logStamp  = regexp.MustCompile(`^\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2} `)
	logNumber = regexp.MustCompile(`\d+([.:]\d+)*`)
	logQuoted = regexp.MustCompile(`"[^"]{0,200}"`)
	logHex    = regexp.MustCompile(`\b[0-9a-f]{8,}\b`)
)

// logKey is a log line with its changing parts (numbers, ids, quoted names)
// taken out, so the same message groups together.
func logKey(text string) string {
	t := logStamp.ReplaceAllString(text, "")
	t = logQuoted.ReplaceAllString(t, `"…"`)
	t = logHex.ReplaceAllString(t, "#")
	t = logNumber.ReplaceAllString(t, "#")
	return clip(t, 160)
}

// Log counts one warning or error line.
func (s *Service) Log(level, text string) {
	text = logStamp.ReplaceAllString(text, "")
	key := "log|" + logKey(text)
	mk := func() *series { return &series{Group: "log", Kind: level} }
	s.mu.Lock()
	defer s.mu.Unlock()
	v := s.bump(key, mk, "n", 1, true)
	v.Sample = clip(text, 400)
	if level == "error" {
		v.Kind = level
	}
}

// ----- jobs and schedule checks -----

// Job counts one finished Job or one schedule check.
func (s *Service) Job(j jobs.HarborJob) {
	label := j.Kind
	if s.JobLabel != nil {
		if l := s.JobLabel(j.Kind); l != "" {
			label = l
		}
	}
	ms := j.Took.Milliseconds()
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if j.Check {
		key := "check|" + j.Kind
		mk := func() *series { return &series{Group: "check", Kind: j.Kind, Name: label} }
		v := s.bump(key, mk, "runs", 1, false)
		if j.Limit > 0 && j.Took >= j.Limit {
			v = s.bump(key, mk, "over", 1, true)
		}
		v.top(now, "maxms", ms)
		v.top(now, "limitms", j.Limit.Milliseconds())
		return
	}
	key := "job|" + j.Kind
	mk := func() *series { return &series{Group: "job", Kind: j.Kind, Name: label} }
	v := s.bump(key, mk, "runs", 1, false)
	s.bump(key, mk, "summs", ms, false)
	if j.Error != "" {
		v = s.bump(key, mk, "failed", 1, true)
		v.Sample = clip(j.Error, 300)
	}
	v.top(now, "maxms", ms)
}

// ----- pages in the browser -----

// PageReport is what a Harbor page in a browser sends about itself, at most
// once a minute and at once when it freezes or asks in a loop.
type PageReport struct {
	Page    string `json:"page"`    // path, like /explore or /tower?tab=issues
	Name    string `json:"name"`    // plain name, like Explore
	Opens   int64  `json:"opens"`   // visits that finished showing
	LoadMS  int64  `json:"load_ms"` // their time to show, added up
	Asks    int64  `json:"asks"`    // reads and changes asked of Tower
	Freezes int64  `json:"freezes"` // times the page stopped for more than 2 s
	// FreezeMS is the longest freeze.
	FreezeMS int64 `json:"freeze_ms"`
	// LoopRoute and LoopCount: the same thing asked over and over in one minute.
	LoopRoute string `json:"loop_route"`
	LoopCount int64  `json:"loop_count"`
	Browser   string `json:"browser"`
}

// LoopAt is how many times one page may ask for the same thing in one minute
// before it counts as a loop.
const LoopAt = 30

var pageOK = regexp.MustCompile(`^/[A-Za-z0-9/_\-?=&.%]*$`)

// Page counts one report. It reports false for one it could not use.
func (s *Service) Page(p PageReport) bool {
	p.Page = clip(p.Page, 120)
	if !pageOK.MatchString(p.Page) {
		return false
	}
	p.Name = clip(p.Name, 40)
	if p.Name == "" {
		p.Name = p.Page
	}
	clamp := func(x, hi int64) int64 { return max(0, min(x, hi)) }
	p.Opens, p.LoadMS, p.Asks = clamp(p.Opens, 1000), clamp(p.LoadMS, 1000*60_000), clamp(p.Asks, 1_000_000)
	p.Freezes, p.FreezeMS, p.LoopCount = clamp(p.Freezes, 1000), clamp(p.FreezeMS, 600_000), clamp(p.LoopCount, 1_000_000)
	key := "page|" + strings.SplitN(p.Page, "&", 2)[0]
	mk := func() *series { return &series{Group: "page", Kind: "page", Name: p.Name} }
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	v := s.bump(key, mk, "opens", p.Opens, false)
	v.Name = p.Name
	s.bump(key, mk, "loadms", p.LoadMS, false)
	s.bump(key, mk, "asks", p.Asks, false)
	if v.Extra == nil {
		v.Extra = map[string]string{}
	}
	if b := clip(p.Browser, 40); b != "" {
		v.Extra["browser"] = b
	}
	if p.Freezes > 0 {
		s.bump(key, mk, "freezes", p.Freezes, true)
		v.top(now, "freezems", p.FreezeMS)
	}
	if p.LoopCount >= LoopAt && p.LoopRoute != "" {
		s.bump(key, mk, "loops", 1, true)
		v.top(now, "loopcount", p.LoopCount)
		v.Sample = clip(p.LoopRoute, 160)
	}
	return true
}

// reportGate limits page reports to 120 a minute, so a broken page can't
// flood Tower with reports about itself.
type reportGate struct {
	min int64
	n   int
}

func (g *reportGate) allow(now time.Time) bool {
	m := now.Unix() / 60
	if m != g.min {
		g.min, g.n = m, 0
	}
	g.n++
	return g.n <= 120
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
