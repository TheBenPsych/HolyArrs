package media

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/secrets"
	"github.com/HolyArrs/holyarrs/app/backend/internal/migrate/secretsfile"
)

// towerSays writes tower.json with these containers ("sonarr" -> "running").
func towerSays(t *testing.T, dir string, apps map[string]string) {
	t.Helper()
	type app struct {
		Name  string `json:"name"`
		State string `json:"state"`
	}
	var list []app
	for n, st := range apps {
		list = append(list, app{n, st})
	}
	b, _ := json.Marshal(map[string]any{"apps": list})
	if err := os.WriteFile(filepath.Join(dir, "tower.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func asked(s *Service, action, name string) bool {
	_, err := os.Stat(filepath.Join(s.ConfigDir, "tower-asks", action+"__"+name+".want"))
	return err == nil
}

// Pick 1: a moved app that runs again is stopped again, and the page says so.
func TestMovedAppStaysStopped(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HARBOR_TOWERHEALTH_DIR", dir)
	s := &Service{ConfigDir: t.TempDir()}
	_ = s.chargeSet(func(st *chargeState) { st.Apps["radarr"] = chargeEntry{By: "Ben"} })

	towerSays(t, dir, map[string]string{"radarr": "exited", "sonarr": "running"})
	s.keepStopped()
	if asked(s, "stop", "radarr") || asked(s, "stop", "sonarr") {
		t.Fatal("a stopped app and an app that has not moved must be left alone")
	}
	if l := movedLine("radarr"); !strings.Contains(l, "is stopped, not deleted") {
		t.Fatal(l)
	}

	towerSays(t, dir, map[string]string{"radarr": "running", "sonarr": "running"})
	s.keepStopped()
	if !asked(s, "stop", "radarr") || asked(s, "stop", "sonarr") {
		t.Fatal("Radarr runs again, so Harbor must stop it, and only it")
	}
	if l := movedLine("radarr"); !strings.Contains(l, "is running, so Harbor is stopping it") {
		t.Fatal(l)
	}

	// While it is being put back, nothing stops it, and the start wins.
	_ = os.RemoveAll(filepath.Join(s.ConfigDir, "tower-asks"))
	_ = s.chargeSet(func(st *chargeState) { st.Pending["radarr"] = pendingSwitch{Back: true} })
	s.keepStopped()
	if asked(s, "stop", "radarr") {
		t.Fatal("an app on its way back must not be stopped")
	}
	_ = s.tellTower("stop", "radarr")
	_ = s.tellTower("start", "radarr")
	if asked(s, "stop", "radarr") || !asked(s, "start", "radarr") {
		t.Fatal("only the newest ask counts")
	}

	if err := os.Remove(filepath.Join(dir, "tower.json")); err != nil {
		t.Fatal(err)
	}
	if l := movedLine("radarr"); !strings.Contains(l, "can't say whether it is stopped") {
		t.Fatal(l)
	}
}

// Pick 2: no answer is a red check that the Move button waits for.
func TestEverythingInNeedsAnAnswer(t *testing.T) {
	no := errors.New("no answer")
	list := []map[string]any{{"title": "Ghosts"}}
	for name, c := range map[string]SwitchCheck{
		"the old app is silent": everythingIn("sonarr", nil, no, nil, nil),
		"Harbor's list failed":  everythingIn("sonarr", list, nil, nil, no),
		"one is missing":        everythingIn("sonarr", list, nil, []string{"Ghosts"}, nil),
	} {
		if c.OK || !c.Must || c.Line == "" {
			t.Errorf("%s: got %+v", name, c)
		}
	}
	if c := everythingIn("sonarr", list, nil, nil, nil); !c.OK {
		t.Errorf("all there: got %+v", c)
	}
}

func TestDrainNote(t *testing.T) {
	for _, c := range []struct {
		name              string
		left              int
		answered, running bool
		waited            time.Duration
		wait              bool
	}{
		{"still downloading", 2, true, true, time.Minute, true},
		{"nothing left", 0, true, true, time.Minute, false},
		{"one missed answer", 0, false, true, time.Minute, true},
		{"already stopped", 0, false, false, time.Minute, false},
		{"waited long enough", 2, true, true, drainMax, false},
		{"silent for too long", 0, false, true, drainMax, false},
	} {
		if got := drainNote("sonarr", c.left, c.answered, c.running, c.waited) != ""; got != c.wait {
			t.Errorf("%s: waits %v, want %v", c.name, got, c.wait)
		}
	}
}

// Pick 3: Seerr stops answering half way. The try after that must still
// keep both of Sonarr's own addresses, never Harbor's.
func TestSeerrOldSettingsSurviveARetry(t *testing.T) {
	servers := map[string]map[string]any{
		"0": {"id": 0.0, "hostname": "10.0.0.9", "port": 8989.0, "apiKey": "old-a", "baseUrl": "", "activeProfileName": "HD", "activeDirectory": "/media/Shows"},
		"1": {"id": 1.0, "hostname": "10.0.0.9", "port": 8990.0, "apiKey": "old-b", "baseUrl": "", "activeProfileName": "HD", "activeDirectory": "/media/Shows"},
	}
	broken := true
	seerr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := filepath.Base(r.URL.Path)
		switch {
		case r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode([]map[string]any{servers["0"], servers["1"]})
		case r.Method == http.MethodPost:
			_, _ = w.Write([]byte(`{"profiles":[{"id":4,"name":"HD"}],"rootFolders":[{"path":"/media/Shows"}]}`))
		case id == "1" && broken:
			w.WriteHeader(http.StatusInternalServerError)
		default:
			var in map[string]any
			b, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(b, &in)
			in["id"] = servers[id]["id"]
			servers[id] = in
		}
	}))
	defer seerr.Close()
	t.Setenv("HARBOR_ADDRESS", "http://10.0.0.9:6262")

	ctx := context.Background()
	st, err := database.Open(t.TempDir(), database.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	v, err := secrets.Open(ctx, st, make([]byte, secrets.KeySize))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO users(id, created_at, created_by, updated_at, updated_by, name, role, password_hash) VALUES
			(1, '2026-01-01T00:00:00Z', '{}', '2026-01-01T00:00:00Z', '{}', 'owner', 'owner', 'x')`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := secretsfile.SaveMoveCredential(ctx, st, v, "seerr", secretsfile.MoveCredential{Address: seerr.URL, APIKey: "k", AllowLocalNetwork: true}, domain.System); err != nil {
		t.Fatal(err)
	}
	s := &Service{ConfigDir: t.TempDir(), Store: st, Vault: v}

	if err := s.seerrPoint(ctx, "sonarr", nil); err == nil {
		t.Fatal("the second server refused, so this try must fail")
	}
	broken = false
	if err := s.seerrPoint(ctx, "sonarr", nil); err != nil {
		t.Fatal(err)
	}
	if strOf(servers["0"]["baseUrl"]) != "/sonarr" || strOf(servers["1"]["baseUrl"]) != "/sonarr" {
		t.Fatalf("both should point at Harbor: %v", servers)
	}
	kept := s.savedSeerr("sonarr")
	if len(kept) != 2 || strOf(kept[0]["apiKey"]) != "old-a" || strOf(kept[1]["apiKey"]) != "old-b" {
		t.Fatalf("kept %v", kept)
	}
	if err := s.seerrPoint(ctx, "sonarr", kept); err != nil {
		t.Fatal(err)
	}
	if strOf(servers["0"]["apiKey"]) != "old-a" || strOf(servers["1"]["apiKey"]) != "old-b" {
		t.Fatalf("put back: %v", servers)
	}
}
