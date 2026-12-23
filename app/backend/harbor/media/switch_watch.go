package media

// After a switch (issue check 2026-12-23, picks 1 to 3).
//
//  1. An old app that has moved must stay stopped. One stop ask can get lost
//     (Tower drops asks older than 10 minutes), and Unraid starts an app
//     again after a restart when its Autostart is on. Two apps would then
//     fetch the same shows. So Harbor looks every few minutes and stops it
//     again, and the page says what is true right now.
//  2. No answer is never a yes: a check that couldn't be read is red.
//  3. Seerr's own settings are written down before Harbor changes them, and
//     Harbor's address is never kept as "the old one".

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/harbor/tower"
)

// keepStoppedEvery is how often Harbor looks for a moved app that runs again.
const keepStoppedEvery = 3 * time.Minute

// keepStoppedLoop runs until ctx ends.
func (s *Service) keepStoppedLoop(ctx context.Context) {
	t := time.NewTicker(keepStoppedEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.keepStopped()
		}
	}
}

// keepStopped asks Tower to stop every moved app that is running, and
// Unpackerr once both Radarr and Sonarr have moved.
func (s *Service) keepStopped() {
	s.cmu.Lock()
	defer s.cmu.Unlock() // held so "Put it back" can't start one in between
	st := s.loadCharge()
	names := []string{}
	for _, app := range OldApps {
		_, moved := st.Apps[app]
		if _, busy := st.Pending[app]; moved && !busy {
			names = append(names, container(app))
		}
	}
	_, r := st.Apps["radarr"]
	_, so := st.Apps["sonarr"]
	if r && so && len(st.Pending) == 0 {
		names = append(names, container("unpackerr"))
	}
	for _, name := range names {
		if name == "" || containerState(name) != "running" {
			continue
		}
		slog.Info("harbor: a moved app is running, asking Tower to stop it", "app", name)
		if err := s.tellTower("stop", name); err != nil {
			slog.Warn("harbor: couldn't ask Tower to stop a moved app", "app", name, "error", err)
		}
	}
}

// movedLine says what is true about an old app Harbor stands in for.
func movedLine(app string) string {
	name := container(app)
	switch state := containerState(name); {
	case name != "" && state == "running":
		return "Angler does this now, but " + appName(app) + " is running, so Angler is stopping it. That takes a few minutes. If it comes back each time Tower restarts, turn off Autostart for it on Unraid's Docker page."
	case name == "" || state == "":
		return "Angler does this now. Angler can't see " + appName(app) + " on Tower right now, so it can't say whether it is stopped."
	}
	return "Angler does this now. " + appName(app) + " is stopped, not deleted: Put it back starts it again."
}

// everythingIn is the check that every title of the old app is in Harbor.
func everythingIn(app string, list []map[string]any, listErr error, missing []string, haveErr error) SwitchCheck {
	c := SwitchCheck{Name: "Everything from " + appName(app) + " is in Angler", Must: true, Link: "/settings/move"}
	switch {
	case listErr != nil:
		c.Line = appName(app) + " didn't answer, so Angler can't tell yet. Check that it is running, then open this page again."
	case haveErr != nil:
		c.Line = "Angler couldn't read its own list just now. Open this page again in a minute."
	case len(missing) > 0:
		show, more := missing, ""
		if len(show) > 8 {
			show, more = show[:8], fmt.Sprintf(" and %d more", len(missing)-8)
		}
		c.Line = fmt.Sprintf("%s in %s but not in Angler yet: %s%s. On Settings › Import from other apps, press Edit on %s to read it again, then go to Choose and Import to bring them over.",
			plural(len(missing), "is", "are"), appName(app), strings.Join(show, ", "), more, appName(app))
	default:
		c.OK = true
		c.Line = fmt.Sprintf("Every one of %s's %d is in Angler.", appName(app), len(list))
	}
	return c
}

// maybeRunning is false only when Tower says the app is stopped or gone.
func maybeRunning(name string) bool {
	dir := tower.HealthDirFromEnv()
	if dir == "" {
		return false
	}
	if _, err := os.Stat(filepath.Join(dir, "tower.json")); err != nil {
		return true
	}
	return name != "" && containerState(name) == "running"
}

// drainNote is what a moved app still waits for before it stops, or "" when
// it can stop now. An app that runs but doesn't answer is asked again: its
// downloads would be left behind otherwise.
func drainNote(app string, left int, answered, running bool, waited time.Duration) string {
	if waited >= drainMax || answered && left == 0 || !answered && !running {
		return ""
	}
	if !answered {
		return fmt.Sprintf("Angler does this now. %s isn't saying whether it still has downloads on the way, so Angler asks again in a few minutes before stopping it (it waits up to %d hours).",
			appName(app), int(drainMax.Hours()))
	}
	return fmt.Sprintf("Angler does this now. %s is finishing %s it had already started, then it stops (Angler waits up to %d hours).",
		appName(app), plural(left, "download", "downloads"), int(drainMax.Hours()))
}

// atHarbor says one of Seerr's servers already points at Harbor.
func atHarbor(sv map[string]any, app, host string, port int, key string) bool {
	if key != "" && strOf(sv["apiKey"]) == key {
		return true
	}
	return host != "" && strings.EqualFold(strOf(sv["hostname"]), host) && intOf(sv["port"]) == port &&
		strings.EqualFold(strings.Trim(strOf(sv["baseUrl"]), "/"), app)
}

// oldSeerr is what to keep of Seerr's servers: each one as it is now, or as
// it was kept before when it points at Harbor already.
func oldSeerr(now, kept []map[string]any, harbor func(map[string]any) bool) []map[string]any {
	was := map[int]map[string]any{}
	for _, k := range kept {
		if !harbor(k) {
			was[intOf(k["id"])] = k
		}
	}
	out := []map[string]any{}
	for _, sv := range now {
		if !harbor(sv) {
			out = append(out, sv)
		} else if k, ok := was[intOf(sv["id"])]; ok {
			out = append(out, k)
		}
	}
	return out
}

func (s *Service) keepSeerr(app string, servers []map[string]any) error {
	if s.ConfigDir == "" {
		return fmt.Errorf("no config folder")
	}
	b, err := json.MarshalIndent(servers, "", "  ")
	if err != nil {
		return err
	}
	p := filepath.Join(s.ConfigDir, "harbor-seerr-"+app+".json")
	if err := os.WriteFile(p+".part", b, 0o600); err != nil {
		return err
	}
	return os.Rename(p+".part", p)
}
