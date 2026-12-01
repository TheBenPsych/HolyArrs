package discover

// Harbor: "Who asks for what" on the Requests page (redesign 3, part 3;
// picked by Ben 2026-11-30). One row per person who ever asked: how many
// requests, how many arrived, the space those take, what they mostly ask
// for, and how many of the arrived ones they watched on Glowfin (from the
// watch history HolyArrs already reads; matched by the person's name).
// It only reads; nothing here changes anything.

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

// HarborAsker is one person's line in the table.
type HarborAsker struct {
	UserID  int64  `json:"user_id"`
	Name    string `json:"name"`
	Asked   int    `json:"asked"`
	Arrived int    `json:"arrived"`
	Waiting int    `json:"waiting"`
	Bytes   int64  `json:"bytes"`
	// Mostly is the kind they ask for most: movie, show, anime or music.
	Mostly string `json:"mostly"`
	// Watched is how many of their arrived requests they played at least
	// once. WatchKnown is false while watch history is off.
	Watched    int  `json:"watched"`
	WatchKnown bool `json:"watch_known"`
}

type harborAskRow struct {
	user    int64
	name    string
	kind    string
	state   string
	titleID int64
}

// harborAskerTable adds the rows up. anime: title ids that are anime;
// sizes: bytes on disk per title; watched: "<title id>|<lower name>" pairs.
func harborAskerTable(rows []harborAskRow, anime map[int64]bool, sizes map[int64]int64, watched map[string]bool, watchKnown bool) []HarborAsker {
	by := map[int64]*HarborAsker{}
	kinds := map[int64]map[string]int{}
	seen := map[int64]map[int64]bool{}
	for _, r := range rows {
		a := by[r.user]
		if a == nil {
			a = &HarborAsker{UserID: r.user, Name: r.name, WatchKnown: watchKnown}
			by[r.user] = a
			kinds[r.user] = map[string]int{}
			seen[r.user] = map[int64]bool{}
		}
		a.Asked++
		k := r.kind
		if k == "artist" {
			k = "music"
		} else if r.titleID > 0 && anime[r.titleID] {
			k = "anime"
		}
		kinds[r.user][k]++
		switch r.state {
		case "asked":
			a.Waiting++
		case "available":
			a.Arrived++
			if r.titleID > 0 && watched[harborWatchKey(r.titleID, r.name)] {
				a.Watched++
			}
		}
		if r.titleID > 0 && r.state != "turned_down" && !seen[r.user][r.titleID] {
			seen[r.user][r.titleID] = true
			a.Bytes += sizes[r.titleID]
		}
	}
	out := make([]HarborAsker, 0, len(by))
	for id, a := range by {
		best, n := "", 0
		for _, k := range []string{"movie", "show", "anime", "music"} {
			if kinds[id][k] > n {
				best, n = k, kinds[id][k]
			}
		}
		a.Mostly = best
		out = append(out, *a)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Asked != out[j].Asked {
			return out[i].Asked > out[j].Asked
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func harborWatchKey(titleID int64, name string) string {
	return strconv.FormatInt(titleID, 10) + "|" + strings.ToLower(strings.TrimSpace(name))
}

// harborAskers answers GET /api/v1/harbor/askers.
func (h *Handlers) harborAskers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rows, err := h.harborAskRows(ctx)
	if err != nil {
		webserver.Internal(w, "discover", err)
		return
	}
	anime := map[int64]bool{}
	sizes := map[int64]int64{}
	watched := map[string]bool{}
	db := h.Store.Read()
	if q, err := db.QueryContext(ctx, `SELECT id FROM titles WHERE original_language = 'ja' AND lower(genres) LIKE '%anim%'`); err == nil {
		for q.Next() {
			var id int64
			if q.Scan(&id) == nil {
				anime[id] = true
			}
		}
		q.Close()
	}
	if q, err := db.QueryContext(ctx, `SELECT v.title_id, COALESCE(SUM(f.size), 0) FROM files f JOIN versions v ON v.id = f.version_id WHERE f.state = 'present' GROUP BY v.title_id`); err == nil {
		for q.Next() {
			var id, n int64
			if q.Scan(&id, &n) == nil {
				sizes[id] = n
			}
		}
		q.Close()
	}
	known := false
	if q, err := db.QueryContext(ctx, `SELECT DISTINCT title_id, account_name FROM watch_state WHERE plays > 0`); err == nil {
		known = true
		for q.Next() {
			var id int64
			var name string
			if q.Scan(&id, &name) == nil {
				watched[harborWatchKey(id, name)] = true
			}
		}
		q.Close()
	}
	webserver.WriteJSON(w, http.StatusOK, map[string]any{"people": harborAskerTable(rows, anime, sizes, watched, known)})
}

func (h *Handlers) harborAskRows(ctx context.Context) ([]harborAskRow, error) {
	q, err := h.Store.Read().QueryContext(ctx, `SELECT ap.user_id, u.name, a.kind, a.state, COALESCE(a.title_id, 0)
		FROM ask_people ap JOIN asks a ON a.id = ap.ask_id JOIN users u ON u.id = ap.user_id
		WHERE u.removed_at = ''`)
	if err != nil {
		return nil, err
	}
	defer q.Close()
	var out []harborAskRow
	for q.Next() {
		var r harborAskRow
		if err := q.Scan(&r.user, &r.name, &r.kind, &r.state, &r.titleID); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, q.Err()
}
