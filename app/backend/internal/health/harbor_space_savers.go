package health

// Harbor: the space savers list (redesign 3, picked later). Ben's note: also
// list copies not yet made smaller by Harbor's own shrinker; let Ben push ones
// he keeps to the front of the shrink line, or get a smaller copy when
// shrinking isn't possible.
//
// It reads only: titles whose files are bigger than the shrinker's size goal
// and are not in its shrink log yet. "Shrink these first" writes
// "front /media/…" lines into the shrinker's harbor/actions.txt; Tower's
// helper (tdarr-watch.sh) bumps them to the top of Tdarr's queue. Files the
// shrinker can't make much smaller (already x265 or AV1) say so, and the page
// offers Choose a copy (sorted smallest first) instead. Nothing is removed.

import (
	"bufio"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

// SpaceSaver is one title with copies bigger than the size goal.
type SpaceSaver struct {
	TitleID   int64  `json:"title_id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Files     int    `json:"files"`
	Size      int64  `json:"size"`
	CouldSave int64  `json:"could_save"`
	// CanShrink is false when every big file is already x265 or AV1.
	CanShrink bool `json:"can_shrink"`
	Asked     bool `json:"asked"` // already pushed to the front
	paths     []string
}

// smallCodec says a codec the shrinker can hardly make smaller. Pure.
func smallCodec(c string) bool {
	c = strings.ToLower(c)
	for _, w := range []string{"265", "hevc", "av1", "av01", "vp9"} {
		if strings.Contains(c, w) {
			return true
		}
	}
	return false
}

// tdarrPath is the file as the shrinker sees it: Harbor has the media folder
// at /data, Tdarr at /media.
func tdarrPath(p string) string {
	if rest, ok := strings.CutPrefix(p, "/data/"); ok {
		return "/media/" + rest
	}
	return ""
}

// shrunkPaths are files the shrinker already did or must leave alone, and the
// ones already asked to the front.
func shrunkPaths(d shrinkDirs) (done, asked map[string]bool) {
	done, asked = map[string]bool{}, map[string]bool{}
	for _, f := range parseShrinkLog(filepath.Join(d.backup, "shrink-log.txt")) {
		done[f.Path] = true
	}
	for _, name := range []string{filepath.Join(d.backup, "benflix-keep.txt"), filepath.Join(d.app, "harbor", "actions.txt")} {
		f, err := os.Open(name)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			l := strings.TrimSpace(sc.Text())
			if p, ok := strings.CutPrefix(l, "front "); ok {
				asked[p] = true
			} else if strings.HasPrefix(l, "/media/") {
				done[l] = true
			}
		}
		f.Close()
	}
	return done, asked
}

func (h *Handlers) spaceSavers(r *http.Request) ([]SpaceSaver, bool, error) {
	d := shrinkPaths()
	shrinkMu.Lock()
	v := buildShrink(d, h.shrinkNow())
	done, asked := shrunkPaths(d)
	shrinkMu.Unlock()
	st := ShrinkSettings{}.withDefaults()
	if v.Settings != nil {
		st = v.Settings.withDefaults()
	}
	rows, err := h.Store.Read().QueryContext(r.Context(), `
		SELECT t.id, t.name, t.kind, lf.path, f.relative_path, f.size, COALESCE(json_extract(f.media_info, '$.video_codec'), '')
		FROM files f JOIN versions v ON v.id = f.version_id JOIN titles t ON t.id = v.title_id
		JOIN library_folders lf ON lf.id = v.library_folder_id
		WHERE f.state = 'present' AND f.role = 'main' AND t.kind IN ('movie', 'show') AND t.state != 'removed'
		  AND f.size > CASE t.kind WHEN 'movie' THEN ? ELSE ? END
		ORDER BY f.size DESC LIMIT 3000`, int64(st.MovieMaxMB)<<20, int64(st.EpisodeMaxMB)<<20)
	if err != nil {
		return nil, v.Connected, err
	}
	defer rows.Close()
	by := map[int64]*SpaceSaver{}
	for rows.Next() {
		var s SpaceSaver
		var root, rel, codec string
		var size int64
		if err := rows.Scan(&s.TitleID, &s.Name, &s.Kind, &root, &rel, &size, &codec); err != nil {
			return nil, v.Connected, err
		}
		tp := tdarrPath(filepath.Join(root, filepath.FromSlash(rel)))
		if tp != "" && done[tp] {
			continue
		}
		cur := by[s.TitleID]
		if cur == nil {
			s.Asked = true
			cur = &s
			by[s.TitleID] = cur
		}
		goal := int64(st.EpisodeMaxMB) << 20
		if s.Kind == "movie" {
			goal = int64(st.MovieMaxMB) << 20
		}
		cur.Files++
		cur.Size += size
		cur.CouldSave += size - goal
		if !smallCodec(codec) {
			cur.CanShrink = true
		}
		if tp != "" {
			cur.paths = append(cur.paths, tp)
			cur.Asked = cur.Asked && asked[tp]
		} else {
			cur.Asked = false
		}
	}
	if err := rows.Err(); err != nil {
		return nil, v.Connected, err
	}
	out := make([]SpaceSaver, 0, len(by))
	for _, s := range by {
		out = append(out, *s)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CouldSave > out[j].CouldSave })
	return out, v.Connected, nil
}

func (h *Handlers) harborSpaceSavers(w http.ResponseWriter, r *http.Request) {
	list, connected, err := h.spaceSavers(r)
	if err != nil {
		webserver.Internal(w, "harbor space savers", err)
		return
	}
	if len(list) > 80 {
		list = list[:80]
	}
	webserver.WriteJSON(w, http.StatusOK, map[string]any{"titles": list, "shrinker": connected})
}

// harborShrinkFirst answers POST /api/v1/harbor/space-savers/front: the
// title's big files go to the front of the shrink line.
func (h *Handlers) harborShrinkFirst(w http.ResponseWriter, r *http.Request) {
	var in struct {
		TitleID int64 `json:"title_id"`
	}
	if !webserver.Decode(w, r, &in, `send {"title_id": 12}`) {
		return
	}
	list, connected, err := h.spaceSavers(r)
	if err != nil {
		webserver.Internal(w, "harbor space savers", err)
		return
	}
	if !connected {
		webserver.Fail(w, http.StatusConflict, "Harbor can't reach the shrinker on Tower yet.")
		return
	}
	var lines strings.Builder
	n := 0
	for _, s := range list {
		if s.TitleID != in.TitleID {
			continue
		}
		for _, p := range s.paths {
			if !strings.ContainsAny(p, "\n\r") && !strings.Contains(p, "..") {
				lines.WriteString("front " + p + "\n")
				n++
			}
		}
	}
	if n == 0 {
		webserver.Fail(w, http.StatusNotFound, "Nothing of that title is waiting to be made smaller.")
		return
	}
	shrinkMu.Lock()
	err = writeHarborFile(shrinkPaths(), "actions.txt", lines.String(), true)
	shrinkMu.Unlock()
	if err != nil {
		webserver.Fail(w, http.StatusConflict, err.Error())
		return
	}
	webserver.WriteJSON(w, http.StatusOK, map[string]any{"files": n})
}
