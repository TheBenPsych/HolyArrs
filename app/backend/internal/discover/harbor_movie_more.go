package discover

// Harbor: the movie page's "The file" and "Extras" cards (redesign 3, part 2;
// Ben approved the picture on 2026-11-30): where the file is, which group
// made it, whether Harbor still looks for a better copy, and the extras in
// the movie's folder with where each came from. It only reads.

import (
	"io/fs"
	"net/http"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
	"github.com/HolyArrs/holyarrs/app/backend/internal/library"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// HarborMovieMore is the answer of GET /api/v1/harbor/title-more.
type HarborMovieMore struct {
	Path    string `json:"path,omitempty"`
	Group   string `json:"group,omitempty"`
	Release string `json:"release,omitempty"`
	// Origin: imported (Harbor got it), adopted (it was already there), found.
	Origin string `json:"origin,omitempty"`
	// Looking: better (still looks for a better copy), done (stopped: the
	// copy is as good as the rule wants), wanted (no copy yet), off (not
	// followed), or "".
	Looking string        `json:"looking"`
	Extras  []HarborExtra `json:"extras"`
}

// HarborExtra is one extra video in the movie's folder.
type HarborExtra struct {
	Name string `json:"name"`
	Kind string `json:"kind"` // trailer, behind, deleted, interview, featurette, other
	Size int64  `json:"size"`
	From string `json:"from"` // "came with the movie", "from Trailarr", "added later"
}

var videoExt = map[string]bool{".mkv": true, ".mp4": true, ".m4v": true, ".avi": true, ".mov": true, ".webm": true, ".ts": true, ".wmv": true}

func (h *Handlers) harborTitleMore(w http.ResponseWriter, r *http.Request) {
	out := HarborMovieMore{Extras: []HarborExtra{}}
	id, err := strconv.ParseInt(r.URL.Query().Get("title"), 10, 64)
	if err != nil || id <= 0 {
		webserver.Fail(w, http.StatusBadRequest, "title is needed")
		return
	}
	if h.KidMax(r).Limited() {
		webserver.WriteJSON(w, http.StatusOK, out)
		return
	}
	ctx := r.Context()
	db := h.Store.Read()
	var keep bool
	if err := db.QueryRowContext(ctx, `SELECT keep_up_to_date FROM titles WHERE id = ?`, id).Scan(&keep); err != nil {
		webserver.Fail(w, http.StatusNotFound, "no such title")
		return
	}
	var fid int64
	var group, release *string
	var added string
	_ = db.QueryRowContext(ctx, `SELECT f.id, f.release_group, f.release_name, f.origin, f.added_at FROM files f
		WHERE f.state = 'present' AND f.role = 'main' AND f.version_id IN (SELECT id FROM versions WHERE title_id = ? AND is_main = 1)
		ORDER BY f.size DESC LIMIT 1`, id).Scan(&fid, &group, &release, &out.Origin, &added)
	if group != nil {
		out.Group = *group
	}
	if release != nil {
		out.Release = *release
	}
	states := map[string]bool{}
	if rows, err := db.QueryContext(ctx, `SELECT s.state FROM slots s JOIN items i ON i.id = s.item_id WHERE i.title_id = ?`, id); err == nil {
		for rows.Next() {
			var st string
			if rows.Scan(&st) == nil {
				states[st] = true
			}
		}
		rows.Close()
	}
	out.Looking = lookingWord(keep, fid > 0, states)
	if fid > 0 {
		if p, err := mediafiles.FilePath(ctx, db, fid); err == nil && p != "" {
			out.Path = p
			at, _ := time.Parse("2006-01-02T15:04:05.000000000Z", added)
			out.Extras = extrasIn(filepath.Dir(p), filepath.Base(p), at)
		}
	}
	webserver.WriteJSON(w, http.StatusOK, out)
}

// lookingWord says whether Harbor still looks for this title. Pure.
func lookingWord(keep, have bool, states map[string]bool) string {
	switch {
	case !keep:
		return "off"
	case states[string(mediafiles.SlotBetterWanted)]:
		return "better"
	case !have:
		return "wanted"
	case states[string(mediafiles.SlotInLibrary)]:
		return "done"
	}
	return ""
}

// extrasIn lists the extra videos in a movie folder (two levels deep), the
// movie's own file left out. Pure apart from reading the folder.
func extrasIn(dir, main string, mainAt time.Time) []HarborExtra {
	out := []HarborExtra{}
	if dir == "" || dir == "." || dir == "/" {
		return out
	}
	root := filepath.Clean(dir)
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		if d.IsDir() {
			if rel != "." && strings.Count(rel, string(filepath.Separator)) >= 1 {
				return filepath.SkipDir
			}
			return nil
		}
		if rel == main || !videoExt[strings.ToLower(filepath.Ext(p))] || len(out) >= 40 {
			return nil
		}
		slash := filepath.ToSlash(rel)
		if !library.MovieExtra(slash) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		e := HarborExtra{Name: extraTitle(slash), Kind: extraKind(slash), Size: info.Size()}
		switch {
		case e.Kind == "trailer":
			e.From = "from Trailarr"
		case !mainAt.IsZero() && absDur(info.ModTime().Sub(mainAt)) < 48*time.Hour:
			e.From = "came with the movie"
		default:
			e.From = "added later"
		}
		out = append(out, e)
		return nil
	})
	sort.SliceStable(out, func(i, j int) bool {
		if (out[i].Kind == "trailer") != (out[j].Kind == "trailer") {
			return out[i].Kind == "trailer"
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func absDur(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}

// extraKind reads what an extra is from its folder or name.
func extraKind(rel string) string {
	l := strings.ToLower(rel)
	switch {
	case strings.Contains(l, "trailer"):
		return "trailer"
	case strings.Contains(l, "behind"):
		return "behind"
	case strings.Contains(l, "deleted"):
		return "deleted"
	case strings.Contains(l, "interview"):
		return "interview"
	case strings.Contains(l, "featurette"):
		return "featurette"
	}
	return "other"
}

var extraKindName = map[string]string{"trailer": "Trailer", "behind": "Behind the scenes", "deleted": "Deleted scenes", "interview": "Interview", "featurette": "Featurette"}

// extraTitle is a readable name: the file name without the extension and
// the "-trailer" style ending, or the kind when nothing is left.
func extraTitle(rel string) string {
	base := filepath.Base(rel)
	base = strings.TrimSuffix(base, filepath.Ext(base))
	low := strings.ToLower(base)
	for _, w := range []string{"-trailer", "-featurette", "-behindthescenes", "-deleted", "-interview", "-scene", "-short", "-other", "-clip", "-extra"} {
		if strings.HasSuffix(low, w) {
			base = base[:len(base)-len(w)]
			break
		}
	}
	base = strings.TrimSpace(strings.NewReplacer(".", " ", "_", " ").Replace(base))
	if base == "" || strings.EqualFold(base, "trailer") {
		if n := extraKindName[extraKind(rel)]; n != "" {
			return n
		}
		return "Extra"
	}
	return base
}
