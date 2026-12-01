package tower

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

// App asks: Harbor cannot reach Docker, so a Restart, Start or Stop pressed
// on the Tower page is written as a small file in Harbor's own config folder
// (tower-asks/<action>__<name>.want). benflix-health.sh, which runs on Tower
// every minute, checks the name against Tower's own app list, does it, and
// notes the answer in tower.json. An ask older than 10 minutes is dropped.

const asksDir = "tower-asks"

var askName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,80}$`)

const askTTL = 10 * time.Minute

func (s *Service) askFolder() string { return s.path(asksDir) }

// pending is each app with an ask Tower has not done yet.
func (s *Service) pending(tf *towerFile, now time.Time) map[string]string {
	out := map[string]string{}
	dir := s.askFolder()
	if dir == "" {
		return out
	}
	es, err := os.ReadDir(dir)
	if err != nil {
		return out
	}
	for _, e := range es {
		n := e.Name()
		if !strings.HasSuffix(n, ".want") {
			continue
		}
		action, name, ok := strings.Cut(strings.TrimSuffix(n, ".want"), "__")
		if !ok {
			continue
		}
		fi, err := e.Info()
		if err != nil || now.Sub(fi.ModTime()) > askTTL {
			continue
		}
		out[name] = action
	}
	return out
}

func (s *Service) askApp(w http.ResponseWriter, r *http.Request) {
	name, action := r.PathValue("name"), r.PathValue("action")
	if action != "restart" && action != "start" && action != "stop" {
		webserver.Fail(w, http.StatusBadRequest, "restart, start or stop")
		return
	}
	if !askName.MatchString(name) {
		webserver.Fail(w, http.StatusBadRequest, "that is not an app name")
		return
	}
	tf, ok := readTowerFile(s.HealthDir)
	if !ok {
		webserver.Fail(w, http.StatusServiceUnavailable, "Harbor can't see Tower's apps yet. Run Glowfin's setup command on Tower once, then try again.")
		return
	}
	var app *appRow
	for i := range tf.Apps {
		if tf.Apps[i].Name == name {
			app = &tf.Apps[i]
		}
	}
	if app == nil {
		webserver.Fail(w, http.StatusNotFound, "That app isn't on Tower.")
		return
	}
	if strings.EqualFold(name, "harbor") && action != "restart" {
		webserver.Fail(w, http.StatusBadRequest, "Harbor can only restart itself here. Stop it in Unraid's Docker tab.")
		return
	}
	dir := s.askFolder()
	if dir == "" || os.MkdirAll(dir, 0o755) != nil {
		webserver.Fail(w, http.StatusInternalServerError, "Harbor could not write the ask for Tower.")
		return
	}
	who, _ := webserver.From(r.Context())
	body, _ := json.Marshal(map[string]any{"t": s.now().Unix(), "name": name, "action": action, "by": who.Name})
	file := filepath.Join(dir, action+"__"+name+".want")
	if err := os.WriteFile(file, body, 0o644); err != nil {
		webserver.Internal(w, "harbor tower", err)
		return
	}
	words := map[string]string{"restart": "restarts", "start": "starts", "stop": "stops"}[action]
	webserver.WriteJSON(w, http.StatusOK, map[string]any{"message": niceName(name) + " " + words + " within a minute."})
}
