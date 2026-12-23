package media

// Stuck and dead downloads (fixer pick 4, replaces Cleanuparr). Harbor's
// own stall rule is always on (a download stuck 6 hours is noticed, and
// after 24 it fails and Harbor searches again). Its faster rule for dead or
// crawling torrents is off by default; moving Cleanuparr over switches it on:
// a torrent stuck finding its files for 30 minutes, or slower than 20 KB/s
// over 6 hours, fails and Harbor looks for another copy. Fake files and
// programs are already refused before anything is sent.

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/downloads"
)

// StuckDefaults are the dead-or-crawling rule's numbers when Cleanuparr moves over.
var StuckDefaults = map[string]string{downloads.SettingDeadMetadata: "30", downloads.SettingCrawlKBps: "20", downloads.SettingCrawlHours: "6"}

const stuckBackFile = "harbor-stuck-before.json"

// stuckRules switches the dead-or-crawling rule on (keeping numbers a person
// set) or back to what it was before.
func (s *Service) stuckRules(ctx context.Context, on bool) {
	if s.Store == nil {
		return
	}
	back := filepath.Join(s.ConfigDir, stuckBackFile)
	want := map[string]string{}
	if on {
		// Already switched on by an earlier move: numbers a person changed
		// since (even to 0) are left alone.
		if _, err := os.Stat(back); err == nil && s.ConfigDir != "" {
			return
		}
		before := map[string]string{}
		for k, def := range StuckDefaults {
			v, _ := database.Setting(ctx, s.Store.Read(), "links", k)
			before[k] = v
			if n, err := strconv.ParseFloat(v, 64); err != nil || n <= 0 {
				want[k] = def
			}
		}
		if s.ConfigDir != "" {
			if _, err := os.Stat(back); err != nil {
				b, _ := json.Marshal(before)
				_ = os.WriteFile(back, b, 0o600)
			}
		}
	} else {
		b, err := os.ReadFile(back)
		if err != nil || json.Unmarshal(b, &want) != nil {
			return
		}
		for k, v := range want {
			if v == "" {
				want[k] = "0"
			}
		}
		defer os.Remove(back)
	}
	if len(want) == 0 {
		return
	}
	_ = s.Store.Write(ctx, func(tx *sql.Tx) error {
		for k, v := range want {
			if err := database.PutSetting(tx, "links", k, v, domain.System, time.Now()); err != nil {
				return err
			}
		}
		return nil
	})
}

// stuckFollow keeps the dead-or-crawling rule in step with the switch-over
// (gap check N3): it is on as soon as Harbor sends any downloads itself
// (Radarr or Sonarr moved) or Cleanuparr moved, and back to what it was once
// none of them is Harbor's job. Before, it only came on with Cleanuparr, so
// after Radarr moved (and stopped) nothing cleared dead movie downloads fast.
func (s *Service) stuckFollow(ctx context.Context) {
	s.cmu.Lock()
	st := s.loadCharge()
	s.cmu.Unlock()
	on := false
	for _, app := range []string{"radarr", "sonarr", "cleanuparr"} {
		if _, ok := st.Apps[app]; ok {
			on = true
		}
	}
	s.stuckRules(ctx, on)
}

func (s *Service) cleanupChecks(ctx context.Context) []SwitchCheck {
	s.cmu.Lock()
	st := s.loadCharge()
	s.cmu.Unlock()
	out := []SwitchCheck{}
	for _, app := range []string{"radarr", "sonarr"} {
		_, done := st.Apps[app]
		out = append(out, SwitchCheck{Name: appName(app) + " moved to Angler", OK: done, Must: true,
			Line: map[bool]string{true: "Angler sends its downloads now, so Angler clears its own stuck ones.", false: "Cleanuparr still clears " + appName(app) + "'s stuck downloads until it moves."}[done]})
	}
	v, _ := database.Setting(ctx, s.Store.Read(), "links", downloads.SettingDeadMetadata)
	n, _ := strconv.ParseFloat(v, 64)
	out = append(out, SwitchCheck{Name: "Angler's stuck-download rules", OK: true,
		Line: map[bool]string{true: "The stall rule and the dead-or-crawling rule are on.", false: "The stall rule is on. The faster rule for dead or crawling torrents (30 minutes stuck, or under 20 KB/s for 6 hours) comes on as soon as Angler sends downloads itself."}[n > 0]})
	return out
}
