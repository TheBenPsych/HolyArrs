package media

// Connect Glowfin to Harbor (fixer pick 2, Ben said yes 2026-11-30).
//
// Glowfin's helper on Tower talks to Radarr, Sonarr and Lidarr for its
// fixers (Can't find, missing episodes, arrivals, specials and more).
// Harbor already answers in those apps' own language at /radarr, /sonarr
// and /lidarr, so the helper keeps its code and only changes the address
// and key it uses, one app at a time.
//
// The link answer says, for each old app, who does its job today: "old"
// (the old app) or "harbor" (switched over, fixer pick 3). The helper reads
// it every few minutes and follows it. Before any switch the helper can test
// every call it makes against Harbor (the "Glowfin connection" card on the
// switch-over page), so nothing is switched blind.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/accounts"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
)

const chargeFile = "harbor-in-charge.json"

// OldApps are the old apps in switch-over order (the fixers page: Radarr,
// then Sonarr, then Prowlarr, Seerr, Cleanuparr, Bazarr, Lidarr last).
var OldApps = []string{"radarr", "sonarr", "prowlarr", "seerr", "cleanuparr", "bazarr", "lidarr"}

// chargeEntry is one switched-over app.
type chargeEntry struct {
	Since string `json:"since"`
	By    string `json:"by"` // who pressed it
}

type chargeState struct {
	Apps map[string]chargeEntry `json:"apps"`
	// Pending are switches Ben pressed that are still on their way.
	Pending map[string]pendingSwitch `json:"pending,omitempty"`
	// Back keeps the last "put it back" per app, for the page.
	Back map[string]string `json:"back,omitempty"`
}

func (s *Service) loadCharge() chargeState {
	st := chargeState{Apps: map[string]chargeEntry{}, Back: map[string]string{}, Pending: map[string]pendingSwitch{}}
	if s.ConfigDir == "" {
		return st
	}
	if b, err := os.ReadFile(filepath.Join(s.ConfigDir, chargeFile)); err == nil {
		_ = json.Unmarshal(b, &st)
	}
	if st.Apps == nil {
		st.Apps = map[string]chargeEntry{}
	}
	if st.Back == nil {
		st.Back = map[string]string{}
	}
	if st.Pending == nil {
		st.Pending = map[string]pendingSwitch{}
	}
	return st
}

func (s *Service) saveCharge(st chargeState) error {
	if s.ConfigDir == "" {
		return errors.New("no config folder")
	}
	b, _ := json.MarshalIndent(st, "", "  ")
	p := filepath.Join(s.ConfigDir, chargeFile)
	if err := os.WriteFile(p+".part", b, 0o600); err != nil {
		return err
	}
	return os.Rename(p+".part", p)
}

// inCharge says Harbor has taken over an old app's job.
func (s *Service) inCharge(app string) bool {
	s.cmu.Lock()
	defer s.cmu.Unlock()
	if s.chargeAt.IsZero() || time.Since(s.chargeAt) > 10*time.Second {
		s.chargeMemo, s.chargeAt = s.loadCharge(), time.Now()
	}
	_, ok := s.chargeMemo.Apps[app]
	return ok
}

// InChargeOfKind says Harbor does a kind of title itself now: movies after
// Radarr's switch, shows after Sonarr's, artists after Lidarr's. Other code
// (the search gate) asks this; a nil Service says no.
//
// The gate only works while Harbor runs beside the old apps: in watch mode,
// or once a switch-over has started (the in-charge file exists). A Harbor
// on its own (and the tests) gets everything, as HolyArrs does.
func (s *Service) InChargeOfKind(kind string) bool {
	if s == nil {
		return true
	}
	if !watchOnly() && !s.chargeFileThere() {
		return true
	}
	switch kind {
	case "movie":
		return s.inCharge("radarr")
	case "show":
		return s.inCharge("sonarr")
	case "artist":
		return s.inCharge("lidarr")
	}
	return false
}

// SinceOfKind is when Harbor took a kind of title over from its old app;
// zero when it hasn't, or always had it.
func (s *Service) SinceOfKind(kind string) time.Time {
	app := map[string]string{"movie": "radarr", "show": "sonarr", "artist": "lidarr"}[kind]
	if s == nil || !s.inCharge(app) {
		return time.Time{}
	}
	s.cmu.Lock()
	defer s.cmu.Unlock()
	t, _ := time.Parse(time.RFC3339, s.chargeMemo.Apps[app].Since)
	return t
}

func (s *Service) chargeFileThere() bool {
	if s.ConfigDir == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(s.ConfigDir, chargeFile))
	return err == nil
}

// linkSides are the old apps Harbor stands in for at an address of its own.
var linkSides = []string{"radarr", "sonarr", "lidarr"}

// LinkApp is one old app in the link answer.
type LinkApp struct {
	By    string `json:"by"`             // old or harbor
	Path  string `json:"path,omitempty"` // Harbor's look-alike address, after Harbor's own
	Key   string `json:"key,omitempty"`
	Note  string `json:"note,omitempty"`
	Since string `json:"since,omitempty"`
}

// turnArrOn switches Harbor's Radarr/Sonarr/Lidarr look-alike on.
func (s *Service) turnArrOn(ctx context.Context) error {
	if s.Store == nil {
		return errors.New("no store")
	}
	v, _ := database.Setting(ctx, s.Store.Read(), "this_app", "old_app_api")
	if v == "on" {
		return nil
	}
	return s.Store.Write(ctx, func(tx *sql.Tx) error {
		return database.PutSetting(tx, "this_app", "old_app_api", "on", domain.System, time.Now())
	})
}

// Link is what the helper reads.
func (s *Service) Link(ctx context.Context) map[string]LinkApp {
	s.cmu.Lock()
	st := s.loadCharge()
	s.cmu.Unlock()
	out := map[string]LinkApp{}
	arrErr := s.turnArrOn(ctx)
	for _, app := range OldApps {
		a := LinkApp{By: "old"}
		if e, ok := st.Apps[app]; ok {
			a.By, a.Since = "harbor", e.Since
		}
		for _, side := range linkSides {
			if side != app {
				continue
			}
			a.Path = "/" + side
			if arrErr != nil {
				a.Note = "Angler couldn't switch its " + appName(side) + " address on"
				break
			}
			k, err := accounts.HarborArrKey(ctx, s.Store, s.ConfigDir, side)
			switch {
			case errors.Is(err, accounts.ErrArrKeyTaken):
				a.Note = "Someone made a " + appName(side) + " key in Angler's Settings by hand, so Angler can't hand one to Glowfin. Remove it there and the link fixes itself."
			case err != nil:
				a.Note = "Angler couldn't make a key yet: " + err.Error()
			default:
				a.Key = k
			}
		}
		if app == "seerr" {
			// Harbor's Requests door (requests_door.go): Glowfin's Requests
			// talk to it once Seerr is moved.
			a.Path, a.Key = "/seerr", s.doorKey()
		}
		out[app] = a
	}
	return out
}

func (s *Service) link(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"apps": s.Link(r.Context()), "watch_only": watchOnly(), "order": OldApps})
}
