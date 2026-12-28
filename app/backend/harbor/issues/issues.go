package issues

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"
)

// Issue is one card on the Issues tab (and, while open, one line on Home).
type Issue struct {
	Key   string `json:"key"`
	Level string `json:"level"` // red, amber, green
	// Group is harbor (its own log and jobs), site or page.
	Group string `json:"group"`
	// State is open, stopped (quiet for a day), fixed (stopped after an
	// update) or hidden (Hide for a week).
	State     string     `json:"state"`
	Title     string     `json:"title"`
	Text      string     `json:"text"`
	Did       string     `json:"did"`
	Tags      []string   `json:"tags"`
	Count     int64      `json:"count"`
	CountWord string     `json:"count_word"`
	Hours     []int64    `json:"hours"` // the last 24 hours, oldest first
	First     time.Time  `json:"first"`
	Last      time.Time  `json:"last"`
	Href      string     `json:"href,omitempty"`
	Button    string     `json:"button,omitempty"`
	HiddenTo  *time.Time `json:"hidden_until,omitempty"`
	// Lines go on the copied fix list (log lines, numbers, the browser).
	Lines []string `json:"lines,omitempty"`
}

// Answer is the Issues tab.
type Answer struct {
	Issues  []Issue   `json:"issues"`
	Open    int       `json:"open"`
	Version string    `json:"version"`
	At      time.Time `json:"at"`
}

// days is how many 24-hour blocks back an issue can be found (7: a week).
const days = 7

// window is the unix hours [from, to] of the day d back (0 = the last 24 hours).
func window(now int64, d int) (int64, int64) {
	to := now - int64(24*d)
	return to - 23, to
}

// dayRule says whether the series had a problem worth a card in [from, to].
func dayRule(v *series, from, to int64) bool {
	switch v.Group {
	case "log":
		// A search site's failed call is counted on the site's own card, and
		// one that only asks Angler to slow down needs nobody.
		return !strings.HasPrefix(v.Sample, "sources: ") && v.sum("n", from, to) >= 10
	case "site":
		bad := v.sum("refused", from, to) + v.sum("noanswer", from, to)
		tries := v.sum("tries", from, to)
		return bad >= 5 && v.sum("worked", from, to)*2 < tries
	case "page":
		return v.sum("freezes", from, to) > 0 || v.sum("loops", from, to) > 0
	case "job":
		return v.sum("failed", from, to) >= 3
	case "check":
		return v.sum("over", from, to) >= 3
	}
	return false
}

// problemField is the per-hour count the card's strip and number show.
func problemField(v *series) string {
	switch v.Group {
	case "log":
		return "n"
	case "site":
		return "bad"
	case "page":
		if v.Hours != nil {
			for _, m := range v.Hours {
				if m["loops"] > 0 {
					return "freezes+loops"
				}
			}
		}
		return "freezes"
	case "job":
		return "failed"
	}
	return "over"
}

// strip is the problem count for each of the last 24 hours.
func strip(v *series, now int64) []int64 {
	switch f := problemField(v); f {
	case "bad":
		a, b := v.perHour("refused", now, 24), v.perHour("noanswer", now, 24)
		for i := range a {
			a[i] += b[i]
		}
		return a
	case "freezes+loops":
		a, b := v.perHour("freezes", now, 24), v.perHour("loops", now, 24)
		for i := range a {
			a[i] += b[i]
		}
		return a
	default:
		return v.perHour(f, now, 24)
	}
}

// List builds the Issues tab: open problems first (worst first), then the
// ones that stopped in the last week, then the hidden ones.
func (s *Service) List() Answer {
	s.mu.Lock()
	s.load()
	now := s.now()
	h := hourOf(now)
	var out []Issue
	var sitesDown []Issue
	for key, v := range s.d.Series {
		state := ""
		for d := range days {
			from, to := window(h, d)
			if dayRule(v, from, to) {
				if d == 0 {
					state = "open"
				} else {
					state = "stopped"
				}
				break
			}
		}
		if state == "" {
			continue
		}
		// A problem that came back in the last hour after a quiet day is open again.
		if state == "stopped" && !v.Last.IsZero() && now.Sub(v.Last) < time.Hour {
			state = "open"
		}
		if state == "stopped" && v.LastVer != "" && s.Version != "" && v.LastVer != s.Version {
			state = "fixed"
		}
		is := s.card(key, v, now, h)
		is.State = state
		if state != "open" {
			is.Level = "green"
		}
		if until, ok := s.d.Hidden[key]; ok && now.Before(until) && state == "open" {
			u := until
			is.State, is.HiddenTo = "hidden", &u
		}
		if v.Group == "site" && v.Kind == "source" && is.State == "open" {
			sitesDown = append(sitesDown, is)
			continue
		}
		out = append(out, is)
	}
	rested := []string{}
	if s.Rested != nil {
		s.mu.Unlock()
		rested = s.Rested()
		s.mu.Lock()
	}
	out = append(out, s.sourcesCard(sitesDown, rested, now)...)
	open := 0
	for _, is := range out {
		if is.State == "open" {
			open++
		}
	}
	s.mu.Unlock()
	rank := map[string]int{"open": 0, "hidden": 2, "stopped": 1, "fixed": 1}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if rank[a.State] != rank[b.State] {
			return rank[a.State] < rank[b.State]
		}
		if (a.Level == "red") != (b.Level == "red") {
			return a.Level == "red"
		}
		return a.Last.After(b.Last)
	})
	if out == nil {
		out = []Issue{}
	}
	return Answer{Issues: out, Open: open, Version: s.Version, At: now}
}

// sourcesCard folds search sites that fail (three or more) and the ones
// Harbor rested into one card, so 15 dead copies are one line, not 15.
func (s *Service) sourcesCard(down []Issue, rested []string, now time.Time) []Issue {
	if len(down) < 3 && len(rested) < 3 {
		// A rested site has the rested card; its own failures go on there.
		var other, same []Issue
		for _, d := range down {
			if slices.ContainsFunc(rested, func(n string) bool { return strings.EqualFold(n, siteName(d)) }) {
				same = append(same, d)
			} else {
				other = append(other, d)
			}
		}
		return append(other, s.restedCard(rested, same, now)...)
	}
	names := map[string]bool{}
	var list []string
	add := func(n string) {
		if n != "" && !names[strings.ToLower(n)] {
			names[strings.ToLower(n)] = true
			list = append(list, n)
		}
	}
	var hours []int64
	var count int64
	first, last := now, time.Time{}
	for _, d := range down {
		add(siteName(d))
		if hours == nil {
			hours = make([]int64, len(d.Hours))
		}
		for i, x := range d.Hours {
			hours[i] += x
		}
		count += d.Count
		if d.First.Before(first) {
			first = d.First
		}
		if d.Last.After(last) {
			last = d.Last
		}
	}
	failing := len(list)
	for _, n := range rested {
		add(n)
	}
	if hours == nil {
		hours = make([]int64, 24)
	}
	key := "sites|source"
	text := "Angler could not reach them in the last day."
	did := "The other search sites still work."
	if len(rested) > 0 {
		did = fmt.Sprintf("Angler rested %d of them after they kept failing, so searches aren't slowed.", len(rested))
	}
	if failing == 0 {
		text = "They kept failing, so Angler stopped asking them for now."
	}
	show := list
	if len(show) > 6 {
		show = append(append([]string{}, show[:6]...), fmt.Sprintf("and %d more", len(list)-6))
	}
	is := Issue{Key: key, Level: "amber", Group: "site", State: "open",
		Title: fmt.Sprintf("%d search sites Angler can't reach", len(list)), Text: text + " " + strings.Join(show, ", ") + ".", Did: did,
		Tags: []string{"Outside site", "Search sites"}, Count: int64(len(list)), CountWord: plural(int64(len(list)), "site", "sites"),
		Hours: hours, First: first, Last: last, Href: "/settings/sources", Button: "Open search sites",
		Lines: []string{"Sites: " + strings.Join(list, ", ")}}
	if until, ok := s.d.Hidden[key]; ok && now.Before(until) {
		u := until
		is.State, is.HiddenTo = "hidden", &u
	}
	return []Issue{is}
}

// siteName is the site a card made by card() is about.
func siteName(is Issue) string {
	name, _, refused := strings.Cut(is.Title, " refuses Angler")
	if !refused {
		name = strings.TrimSuffix(name, " isn't answering")
	}
	return name
}

// restedCard is the card for one or two rested search sites (fewer than
// three are named one by one; none: no card).
func (s *Service) restedCard(rested []string, down []Issue, now time.Time) []Issue {
	if len(rested) == 0 {
		return nil
	}
	key := "sites|rested"
	is := Issue{Key: key, Level: "amber", Group: "site", State: "open",
		Title: fmt.Sprintf("%s %s resting", strings.Join(rested, " and "), plural(int64(len(rested)), "is", "are")),
		Text:  "Angler stopped asking after it kept failing.", Did: "The other search sites still work.",
		Tags: []string{"Outside site", "Search sites"}, Count: int64(len(rested)), CountWord: plural(int64(len(rested)), "site", "sites"),
		Hours: make([]int64, 24), First: now, Last: now, Href: "/settings/sources", Button: "Open search sites"}
	for _, d := range down {
		for i, x := range d.Hours {
			is.Hours[i] += x
		}
		if d.First.Before(is.First) {
			is.First = d.First
		}
		is.Lines = append(is.Lines, d.Lines...)
	}
	if until, ok := s.d.Hidden[key]; ok && now.Before(until) {
		u := until
		is.State, is.HiddenTo = "hidden", &u
	}
	return []Issue{is}
}

// card words one series. The caller holds mu.
func (s *Service) card(key string, v *series, now time.Time, h int64) Issue {
	from, to := window(h, 0)
	wfrom, _ := window(h, days-1)
	hours := strip(v, h)
	var count int64
	for _, x := range hours {
		count += x
	}
	countWord := "today"
	if count == 0 {
		// Stopped: say how many it had in the week.
		count = sumField(v, problemField(v), wfrom, to)
		countWord = "this week"
	}
	is := Issue{Key: key, Level: "amber", First: v.First, Last: v.Last, Hours: hours, Count: count}
	tag := sinceTag(v.First, now)
	switch v.Group {
	case "log":
		is.Group = "harbor"
		is.Title, is.Did = logTitle(v.Sample, v.Kind)
		is.Text = `"` + v.Sample + `"`
		is.Tags = []string{"Angler itself", "Log, " + v.Kind, tag}
		is.CountWord = plural(count, "time ", "times ") + countWord
		is.Href, is.Button = "/settings/logs", "See log lines"
		is.Lines = []string{"Log line: " + v.Sample}
	case "site":
		is.Group = "site"
		tries, worked := v.sum("tries", from, to), v.sum("worked", from, to)
		refused, noanswer := v.sum("refused", from, to), v.sum("noanswer", from, to)
		if tries == 0 {
			tries, worked = v.sum("tries", wfrom, to), v.sum("worked", wfrom, to)
			refused, noanswer = v.sum("refused", wfrom, to), v.sum("noanswer", wfrom, to)
		}
		code := ""
		if v.Extra != nil && v.Extra["code"] != "" {
			code = " (" + v.Extra["code"] + ")"
		}
		if refused >= noanswer {
			is.Title = v.Name + " refuses Angler" + code
			is.Text = fmt.Sprintf("%s of %s tries were refused.", commas(refused), commas(tries))
			if code == " (401)" || code == " (403)" {
				is.Text += " It likely needs a new key or sign-in."
			}
		} else {
			is.Title = v.Name + " isn't answering"
			is.Text = fmt.Sprintf("%s of %s tries got no answer.", commas(noanswer), commas(tries))
		}
		is.Did = siteDid(v.Kind)
		if v.Kind == "subtitle_site" && (code == " (401)" || code == " (403)") {
			is.Did = "It likely needs a new key: put one in under Settings, Subtitle sites, then press Test."
		}
		is.Tags = []string{"Outside site", kindWord(v.Kind), tag}
		is.Count, is.CountWord = tries, fmt.Sprintf("tries, %s worked", commas(worked))
		is.Href, is.Button = siteLink(v.Kind)
		is.Lines = []string{fmt.Sprintf("%s (%s): %d tries, %d worked, %d refused%s, %d no answer.", v.Name, kindWord(v.Kind), tries, worked, refused, code, noanswer)}
	case "page":
		is.Group = "page"
		page := strings.TrimPrefix(key, "page|")
		freezes, loops := v.sum("freezes", from, to), v.sum("loops", from, to)
		longest, loopTop := v.most("freezems", from, to), v.most("loopcount", from, to)
		if freezes+loops == 0 {
			freezes, loops = v.sum("freezes", wfrom, to), v.sum("loops", wfrom, to)
			longest, loopTop = v.most("freezems", wfrom, to), v.most("loopcount", wfrom, to)
		}
		browser := ""
		if v.Extra != nil {
			browser = v.Extra["browser"]
		}
		var bits []string
		if loops > 0 {
			is.Level = "red"
			is.Title = v.Name + " keeps asking Tower in a loop"
			bits = append(bits, fmt.Sprintf("It asked Tower for %q %s times in one minute.", v.Sample, commas(loopTop)))
		} else {
			is.Title = v.Name + " froze your browser"
		}
		if freezes > 0 {
			bits = append(bits, fmt.Sprintf("It froze %d %s, the longest for %s.", freezes, plural(freezes, "time", "times"), seconds(longest)))
		}
		is.Text = strings.Join(bits, " ")
		is.Did = "This card turns green by itself when it stops, for example after an Angler update."
		is.Tags = []string{"Page in your browser", v.Name}
		if browser != "" {
			is.Tags = append(is.Tags, browser)
		}
		is.Count = freezes + loops
		is.CountWord = plural(freezes+loops, "time ", "times ") + countWord
		is.Href, is.Button = strings.ReplaceAll(page, "/id", ""), "Open "+v.Name
		is.Lines = []string{is.Text, "Page: " + page + ", browser: " + browser}
	case "job":
		is.Group = "harbor"
		is.Title = v.Name + " keeps failing"
		is.Text = `"` + v.Sample + `"`
		is.Did = "Angler runs it again on its own schedule."
		is.Tags = []string{"Angler itself", "Background job", tag}
		is.CountWord = plural(count, "fail ", "fails ") + countWord
		is.Href, is.Button = "/tower?tab=jobs", "Open Jobs"
		is.Lines = []string{"Job " + v.Kind + ", last error: " + v.Sample}
	case "check":
		is.Group = "harbor"
		is.Title = v.Name + " check keeps running out of time"
		is.Text = fmt.Sprintf("It took up to %s; the limit is %s.", seconds(v.most("maxms", wfrom, to)), seconds(v.most("limitms", wfrom, to)))
		is.Did = "Angler queues the job anyway, so nothing is skipped."
		is.Tags = []string{"Angler itself", "Schedule check", tag}
		is.CountWord = plural(count, "time ", "times ") + countWord
		is.Href, is.Button = "/tower?tab=stats", "See Stats"
		is.Lines = []string{"Schedule check " + v.Kind + ": " + is.Text}
	}
	return is
}

func sumField(v *series, f string, from, to int64) int64 {
	switch f {
	case "bad":
		return v.sum("refused", from, to) + v.sum("noanswer", from, to)
	case "freezes+loops":
		return v.sum("freezes", from, to) + v.sum("loops", from, to)
	}
	return v.sum(f, from, to)
}

// Hide hides an open issue for days (0 shows it again).
func (s *Service) Hide(key string, days int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.load()
	if days <= 0 {
		delete(s.d.Hidden, key)
	} else {
		s.d.Hidden[key] = s.now().Add(time.Duration(min(days, 30)) * 24 * time.Hour)
	}
	s.dirty = true
}

// HomeLine is one open issue as a line on Home (and a phone message, which
// waits through quiet hours like every amber line).
type HomeLine struct {
	Key, Title, Text string
}

// HomeLines are the open, not hidden issues.
func (s *Service) HomeLines() []HomeLine {
	var out []HomeLine
	for _, is := range s.List().Issues {
		// Rested search sites already have their own line from the health checks.
		if is.State != "open" || is.Key == "sites|rested" {
			continue
		}
		text := commas(is.Count) + " " + is.CountWord + ". " + is.Did
		out = append(out, HomeLine{Key: is.Key, Title: is.Title + ".", Text: text})
	}
	return out
}
