package tower

// The last three of the twelve Tower alerts (Ben's pick, redesign 3 part 1),
// left for the leftovers round because they had nothing to read yet:
//
//   - an app stopped: an app in tower.json that stopped by itself or keeps
//     restarting, with a Start or Restart button right on the alert;
//   - an update went wrong: Tower's hourly update log (autosetup.log, copied
//     into tower.json by benflix-health.sh) says the last try of Harbor's own
//     update, the Glowfin helper's update or the Recyclarr sync failed;
//   - Tower can't be reached from outside: once an hour Harbor checks the
//     internet name Glowfin is reached by from outside the house (Glowfin's
//     helper learns it and benflix-health.sh copies it into tower.json):
//     does the name still point at the house's internet address, and does it
//     answer?
//
// Nothing here changes Tower. The Start or Restart button leaves the same ask
// file the Tower page's buttons leave.

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Alert is one Tower line for Home (converted to health.HarborAlert by the
// caller, so this package does not need the health package).
type Alert struct {
	Key, Level, Kind, Title, Text, Button, Href string
	// Do is an API path (under /api/v1) the alert's button posts to, instead
	// of following Href.
	Do string
}

// Alerts is every Tower line this package adds right now.
func (s *Service) Alerts() []Alert {
	tf, ok := readTowerFile(s.HealthDir)
	now := s.now()
	var out []Alert
	if ok && now.Sub(time.Unix(tf.T, 0)) < 10*time.Minute {
		out = append(out, stoppedApps(tf.Apps, s.pending(tf, now))...)
	}
	if ok {
		out = append(out, updateTrouble(tf.UpdateLog, now)...)
	}
	if ok && now.Sub(time.Unix(tf.T, 0)) < 10*time.Minute {
		out = append(out, s.failingAlerts(tf)...)
	}
	if a := s.outsideAlert(); a != nil {
		out = append(out, *a)
	}
	return out
}

// stoppedApps turns red apps (stopped by themselves, or restarting over and
// over) into alerts. The everyday apps are red; the rest amber.
func stoppedApps(apps []appRow, pending map[string]string) []Alert {
	var out []Alert
	for _, v := range appViews(apps, pending) {
		if v.Self || (v.Tone != "red" && v.Words != "Restarting over and over") {
			continue
		}
		lvl := "amber"
		if rankOf(v.Name) < len(appRank) {
			lvl = "red"
		}
		a := Alert{Key: "app:stopped:" + v.Name, Level: lvl, Kind: "app", Href: "/tower"}
		if v.Words == "Restarting over and over" {
			a.Title = v.Nice + " keeps restarting."
			a.Text = "It starts, falls over and starts again. A restart sometimes settles it; if not, its log in Unraid says why."
			a.Button, a.Do = "Restart", "/harbor/tower/apps/"+url.PathEscape(v.Name)+"/restart"
		} else {
			a.Title = v.Nice + " stopped by itself."
			a.Text = v.Words + ". Anything that needs it waits until it runs again."
			a.Button, a.Do = "Start it", "/harbor/tower/apps/"+url.PathEscape(v.Name)+"/start"
		}
		if p := v.Asked; p != "" {
			a.Text = "Tower was asked to " + p + " it a moment ago."
			a.Button, a.Do = "", ""
		}
		out = append(out, a)
	}
	return out
}

// updateKinds are the jobs in Tower's hourly update log, with the words its
// lines start with when they went well and when they did not.
var updateKinds = []struct {
	key, name, ok, bad, help string
}{
	{"harbor", "Harbor's own update", "ok  Harbor updated itself", "PROBLEM  Harbor's update", "Harbor keeps running the copy it had. Tower tries again within the hour; the details are in harbor-update-last.txt in appdata/benflix-games."},
	{"helper", "The Glowfin helper's update", "ok  done", "PROBLEM  the setup command", "The helper keeps running the copy it had. Tower tries again within the hour; the details are in autosetup-last.txt in appdata/benflix-games."},
	{"recyclarr", "The quality settings sync (Recyclarr)", "Recyclarr: new settings", "Recyclarr: PROBLEM", "Sonarr and Radarr keep their old quality settings until the next sync works."},
}

// updateTrouble reads the update log lines ("2026-12-01 14:00 text") and
// returns an alert for each job whose newest line in the last 3 days is a
// failure.
func updateTrouble(lines []string, now time.Time) []Alert {
	var out []Alert
	for _, k := range updateKinds {
		var last string
		var at time.Time
		for _, l := range lines {
			if len(l) < 17 {
				continue
			}
			t, err := time.ParseInLocation("2006-01-02 15:04", l[:16], now.Location())
			if err != nil {
				continue
			}
			text := strings.TrimSpace(l[16:])
			if strings.HasPrefix(text, k.ok) || strings.HasPrefix(text, k.bad) {
				last, at = text, t
			}
		}
		if last == "" || !strings.HasPrefix(last, k.bad) || now.Sub(at) > 72*time.Hour {
			continue
		}
		out = append(out, Alert{Key: "update:" + k.key + ":" + at.Format("200601021504"), Level: "amber", Kind: "update",
			Title: k.name + " didn't finish.", Text: "At " + at.Format("3:04 PM Mon") + ". " + k.help, Button: "Open Tower", Href: "/tower"})
	}
	return out
}

// ----- reached from outside -----

// outsideState is the last outside check.
type outsideState struct {
	at       time.Time
	name     string
	moved    string // the name points somewhere else: "1.2.3.4 instead of 5.6.7.8"
	failures int    // hourly checks in a row the name did not answer
	err      string
}

const outsideEvery = time.Hour

var outsideClient = &http.Client{
	Timeout: 15 * time.Second,
	// Any answer counts, so redirects are not followed.
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// outsideName is the internet name Glowfin is reached by from outside, from
// tower.json ("https://name.duckdns.org"), or "".
func (s *Service) outsideName() string {
	tf, ok := readTowerFile(s.HealthDir)
	if !ok {
		return ""
	}
	return tf.Outside
}

// outsideLoop checks the outside name once an hour until ctx ends.
func (s *Service) outsideLoop(ctx context.Context) {
	first := time.NewTimer(3 * time.Minute)
	defer first.Stop()
	t := time.NewTicker(outsideEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-first.C:
		case <-t.C:
		}
		s.checkOutside(ctx)
	}
}

func (s *Service) checkOutside(ctx context.Context) {
	addr := s.outsideName()
	st := outsideState{at: s.now(), name: addr}
	s.outMu.Lock()
	prev := s.outside
	s.outMu.Unlock()
	if addr == "" {
		s.outMu.Lock()
		s.outside = st
		s.outMu.Unlock()
		return
	}
	u, err := url.Parse(addr)
	if err != nil || u.Hostname() == "" {
		return
	}
	host := u.Hostname()
	cctx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	home := publicIP(cctx)
	ips, lerr := net.DefaultResolver.LookupHost(cctx, host)
	switch {
	case lerr != nil:
		st.err = "The name " + host + " could not be looked up."
	case home != "" && !contains(ips, home):
		st.moved = fmt.Sprintf("%s points to %s, but the house is at %s now.", host, strings.Join(ips, ", "), home)
	default:
		if err := knock(cctx, addr); err != nil {
			st.err = err.Error()
		}
	}
	if st.err != "" {
		st.failures = 1
		if prev.name == addr {
			st.failures = prev.failures + 1
		}
	}
	s.outMu.Lock()
	s.outside = st
	s.outMu.Unlock()
}

// knock asks the outside name for any answer. A certificate problem still
// means the house answered, so it counts as reached.
func knock(ctx context.Context, addr string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, addr, nil)
	if err != nil {
		return err
	}
	resp, err := outsideClient.Do(req)
	if err == nil {
		resp.Body.Close()
		return nil
	}
	var cert *tls.CertificateVerificationError
	if errors.As(err, &cert) || strings.Contains(err.Error(), "x509") || strings.Contains(err.Error(), "certificate") {
		return nil
	}
	return errors.New("Nothing answered at " + addr + ".")
}

// publicIP is the house's internet address as Cloudflare sees it, or "".
func publicIP(ctx context.Context) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, speedBase+"/cdn-cgi/trace", nil)
	if err != nil {
		return ""
	}
	resp, err := outsideClient.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	sc := bufio.NewScanner(io.LimitReader(resp.Body, 8<<10))
	for sc.Scan() {
		if v, ok := strings.CutPrefix(sc.Text(), "ip="); ok {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

// outsideAlert is the Home line for the last outside check, or nil.
func (s *Service) outsideAlert() *Alert {
	s.outMu.Lock()
	st := s.outside
	s.outMu.Unlock()
	if st.name == "" || s.now().Sub(st.at) > 3*outsideEvery {
		return nil
	}
	if st.moved != "" {
		return &Alert{Key: "outside:moved", Level: "red", Kind: "outside", Title: "Glowfin can't be reached away from home.",
			Text: st.moved + " The DuckDNS updater may have stopped; open duckdns.org or the DuckDNS app in Unraid to update it.", Button: "Open Tower", Href: "/tower"}
	}
	// Three hourly misses in a row, so a short blip never shows.
	if st.failures >= 3 {
		return &Alert{Key: "outside:silent", Level: "amber", Kind: "outside", Title: "Glowfin may not be reachable away from home.",
			Text: st.err + " Check the router's port forwarding (443) and the remote access app (NGINX) in Unraid.", Button: "Open Tower", Href: "/tower"}
	}
	return nil
}
