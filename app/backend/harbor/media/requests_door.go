package media

// Moving Seerr (checklist line 17, Ben's pick 2026-12-01: Glowfin talks to
// Harbor directly). Harbor's Requests door (harbor/requestsdoor) answers in
// Seerr's language, so moving Seerr:
//  1. marks Requests as Harbor's job: the link answer then hands Glowfin's
//     helper the door's address and key,
//  2. asks the helper to follow now: it points Jellyfin Enhanced (which
//     carries Glowfin's Requests pages on the TV, phone and browser) at the
//     door, keeping Seerr's own address and key for Put it back, and brings
//     every Glowfin profile into Harbor,
//  3. once the helper says it is done, asks Tower to stop Seerr.
// Put it back starts Seerr, and the helper points Jellyfin Enhanced back.

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/harbor/requestsdoor"
)

// DoorCheck says whether the Requests door can look titles up (set by the
// program; nil counts as a no).
var DoorCheck func(ctx context.Context) error

// doorKey is the Requests door's key, once the door has made it.
func (s *Service) doorKey() string {
	if s.ConfigDir == "" {
		return ""
	}
	b, err := os.ReadFile(filepath.Join(s.ConfigDir, requestsdoor.KeyFile))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func (s *Service) seerrChecks(ctx context.Context, link map[string]linkTestApp) []SwitchCheck {
	s.cmu.Lock()
	st := s.loadCharge()
	s.cmu.Unlock()
	out := []SwitchCheck{}
	for _, app := range []string{"radarr", "sonarr"} {
		_, done := st.Apps[app]
		out = append(out, SwitchCheck{Name: appName(app) + " moved to Harbor", OK: done, Must: true,
			Line: map[bool]string{true: "Harbor gets these itself, so requests can go straight to it.", false: "Requests keep going through Seerr until " + appName(app) + " has moved."}[done]})
	}
	c := SwitchCheck{Name: "Harbor can look titles up for Requests", Must: true}
	switch {
	case DoorCheck == nil:
		c.Line = "Harbor's Requests door isn't running."
	case s.doorKey() == "":
		c.Line = "Harbor hasn't made the Requests door's key yet. It does when it starts."
	default:
		if err := DoorCheck(ctx); err != nil {
			c.Line = "Harbor couldn't reach TMDB just now: " + err.Error()
		} else {
			c.OK, c.Line = true, "Browsing, search and title pages in Glowfin's Requests will come from Harbor."
		}
	}
	out = append(out, c)
	g := SwitchCheck{Name: "Glowfin is ready", Must: true, Line: "Glowfin's helper hasn't answered the test yet."}
	if a, ok := link["seerr"]; ok {
		g.OK, g.Line = a.OK, a.Note
		if g.Line == "" {
			g.Line = map[bool]string{true: "Glowfin's helper reached Harbor's Requests door and found everyone's profile.", false: "Glowfin's helper couldn't use Harbor's Requests door yet."}[a.OK]
		}
	}
	out = append(out, g)
	// Requests still open in Seerr that Harbor doesn't have (a warning).
	if base, key, ok := s.oldApp(ctx, "seerr"); ok {
		var n struct {
			Pending    int `json:"pending"`
			Processing int `json:"processing"`
		}
		if s.oldGet(ctx, base, key, "/api/v1/request/count", url.Values{}, &n) == nil {
			have := s.count(ctx, "SELECT count(*) FROM asks WHERE kind IN ('movie', 'show') AND state IN ('asked', 'approved')")
			open := n.Pending + n.Processing
			c := SwitchCheck{Name: "Open requests are in Harbor", OK: have >= open, Link: "/settings/move",
				Line: "Seerr has " + plural(open, "open request", "open requests") + ", Harbor has " + strconv.Itoa(have) + "."}
			if have < open {
				c.Line += " On Settings › Import from other apps, press Edit on Seerr to read it again, then go to Choose and Import, so nobody's request is left behind."
			}
			out = append(out, c)
		}
	}
	out = append(out, SwitchCheck{Name: "What changes", OK: true,
		Line: "Requests on the TV, phone and browser ask Harbor. You still approve every request. Seerr stops but isn't deleted: Put it back starts it again and points Glowfin back."})
	return out
}

// seerrMove takes Requests over, one step per call (Run calls advance every
// 10 minutes until the helper has followed).
func (s *Service) seerrMove(ctx context.Context, p pendingSwitch) {
	_ = s.chargeSet(func(st *chargeState) {
		if _, ok := st.Apps["seerr"]; !ok {
			st.Apps["seerr"] = chargeEntry{Since: time.Now().UTC().Format(time.RFC3339), By: "Ben"}
		}
	})
	if err := s.requestsFollow(ctx); err != nil {
		p.Step = "glowfin"
		p.Note = "Waiting for Glowfin to point its Requests at Harbor: " + err.Error() + ". Harbor asks again in 10 minutes; Seerr keeps running until then."
		s.setPending("seerr", &p)
		return
	}
	_ = s.chargeSet(func(st *chargeState) { delete(st.Pending, "seerr") })
	if name := container("seerr"); name != "" && containerState(name) == "running" {
		_ = s.tellTower("stop", name)
	}
}

// requestsFollow asks the helper to follow the link for Requests now.
func (s *Service) requestsFollow(ctx context.Context) error {
	var out struct {
		OK   bool   `json:"ok"`
		Note string `json:"note"`
	}
	c, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	res, err := s.call(c, "POST", "requests-follow", strings.NewReader("{}"))
	if err != nil {
		return err
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode != 200 {
		return helperError(res.StatusCode, b)
	}
	if json.Unmarshal(b, &out) != nil || !out.OK {
		if out.Note != "" {
			return errors.New(out.Note)
		}
		return errors.New("Glowfin's helper didn't finish")
	}
	return nil
}
