package media

// Tidy-up removes and subtitles through Harbor (fixer pick 16, Ben said yes
// 2026-11-30).
//
//   - Removes: Glowfin's tidy-up and Remove buttons delete through Radarr
//     and Sonarr's addresses, which are Harbor's after the switch-over.
//     Harbor only lets those addresses take files when its "may delete
//     files" switch is on, so moving Radarr or Sonarr turns it on. Harbor
//     never deletes outright: files go to its holding folder for 7 days
//     (Recently deleted), so a remove can be undone. Putting both back
//     restores the switch.
//   - Better subtitles: Glowfin's "Get different subtitles" asked Bazarr.
//     Once Bazarr is moved, it asks Harbor: the subtitle on screen is turned
//     down (never fetched again, kept 7 days in the holding folder) and
//     Harbor searches for another. Lining subtitles up with the voices
//     stays in Glowfin's helper, as before.

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
)

// SubtitleDeps are Harbor's subtitle calls the helper's button needs.
type SubtitleDeps struct {
	TurnDown func(ctx context.Context, id int64, reason string, by domain.Actor) error
	Search   func(ctx context.Context, fileID int64) error
}

const deleteBeforeFile = "harbor-delete-before.json"

// deleteRule turns the arr addresses' "may delete files" switch on when
// Radarr or Sonarr moves, and puts the old value back when both are back.
func (s *Service) deleteRule(ctx context.Context, moved bool) {
	if s.Store == nil || s.ConfigDir == "" {
		return
	}
	p := filepath.Join(s.ConfigDir, deleteBeforeFile)
	cur, _ := database.Setting(ctx, s.Store.Read(), "this_app", "old_app_api_delete_files")
	put := func(v string) {
		_ = s.Store.Write(ctx, func(tx *sql.Tx) error {
			return database.PutSetting(tx, "this_app", "old_app_api_delete_files", v, domain.System, time.Now())
		})
	}
	if moved {
		if _, err := os.Stat(p); err != nil {
			b, _ := json.Marshal(map[string]string{"was": cur})
			_ = os.WriteFile(p, b, 0o600)
		}
		if cur != "on" {
			put("on")
		}
		return
	}
	s.cmu.Lock()
	st := s.loadCharge()
	s.cmu.Unlock()
	_, r := st.Apps["radarr"]
	_, so := st.Apps["sonarr"]
	if r || so {
		return
	}
	var before struct {
		Was string `json:"was"`
	}
	b, err := os.ReadFile(p)
	if err != nil || json.Unmarshal(b, &before) != nil {
		return
	}
	if before.Was != cur {
		put(before.Was)
	}
	_ = os.Remove(p)
}

// fileOfPath finds Harbor's File for a path as the helper sees it
// (/media/...) or as Harbor does (/data/...).
func (s *Service) fileOfPath(ctx context.Context, p string) (int64, string, error) {
	p = filepath.Clean(p)
	if rest, ok := strings.CutPrefix(p, "/media/"); ok {
		p = "/data/" + rest
	}
	var id int64
	var root string
	err := s.Store.Read().QueryRowContext(ctx, `SELECT f.id, lf.path FROM files f JOIN versions v ON v.id = f.version_id
		JOIN library_folders lf ON lf.id = v.library_folder_id
		WHERE lf.path || '/' || f.relative_path = ? AND f.state = 'present' LIMIT 1`, p).Scan(&id, &root)
	return id, root, err
}

// betterSubtitles answers the helper's "Get different subtitles".
func (s *Service) betterSubtitles(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Video    string `json:"video"`
		Subtitle string `json:"subtitle"` // the file on screen, "" for a built-in one
		Language string `json:"language"`
	}
	if err := readBody(r, &in); err != nil || in.Video == "" {
		writeErr(w, http.StatusBadRequest, `send {"video": path, "subtitle": path, "language": "en"}`)
		return
	}
	if s.Subtitles.Search == nil || s.Subtitles.TurnDown == nil {
		writeErr(w, http.StatusServiceUnavailable, "Angler's subtitles aren't ready")
		return
	}
	ctx := r.Context()
	fileID, _, err := s.fileOfPath(ctx, in.Video)
	if err != nil {
		writeErr(w, http.StatusNotFound, "Angler doesn't know this video")
		return
	}
	how := "searched"
	if base := filepath.Base(in.Subtitle); in.Subtitle != "" {
		var id int64
		err := s.Store.Read().QueryRowContext(ctx, `SELECT id FROM subtitles WHERE file_id = ? AND place = 'beside' AND state != 'replaced'
			AND site_name IS NOT NULL AND relative_path LIKE ? ESCAPE '\' LIMIT 1`, fileID, "%/"+likeEscape(base)).Scan(&id)
		if err == nil && s.Subtitles.TurnDown(ctx, id, "Get different subtitles in Glowfin", domain.System) == nil {
			how = "blocked" // turning down searches again by itself
		}
	}
	if how == "searched" {
		if err := s.Subtitles.Search(ctx, fileID); err != nil {
			writeErr(w, http.StatusConflict, err.Error())
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"how": how})
}

func likeEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// bazarrChecks: Bazarr moves once Radarr and Sonarr have and Harbor has a
// subtitle site switched on.
func (s *Service) bazarrChecks(ctx context.Context) []SwitchCheck {
	s.cmu.Lock()
	st := s.loadCharge()
	s.cmu.Unlock()
	out := []SwitchCheck{}
	for _, app := range []string{"radarr", "sonarr"} {
		_, done := st.Apps[app]
		out = append(out, SwitchCheck{Name: appName(app) + " moved to Angler", OK: done, Must: true,
			Line: map[bool]string{true: "Angler brings these files in now, so it can look after their subtitles.", false: "Bazarr follows " + appName(app) + "'s files until it moves."}[done]})
	}
	n := s.count(ctx, "SELECT count(*) FROM subtitle_sites WHERE state = 'enabled'")
	out = append(out, SwitchCheck{Name: "Subtitle sites on in Angler", OK: n > 0, Must: true, Link: "/settings/subtitle-sites",
		Line: map[bool]string{true: plural(n, "subtitle site is", "subtitle sites are") + " switched on.", false: "Switch on at least one subtitle site in Settings › Subtitle sites (the move from Bazarr brings them over)."}[n > 0]})
	out = append(out, SwitchCheck{Name: "Glowfin's subtitle buttons", OK: true,
		Line: "Get different subtitles asks Angler from then on. Lining subtitles up with the voices stays in Glowfin."})
	return out
}
