package discover

// Harbor: the doubles finder (redesign 3, Ben's pick: "copies of the same
// thing, never removed by itself"). It only reads: two or more files holding
// the same movie or episode in one copy of a title, and two titles in the
// Library for the same movie or show. Removing is done by hand on the title
// page, and what is removed waits in the recycle bin for 7 days.

import (
	"fmt"
	"net/http"
	"path/filepath"
	"sort"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

// HarborDouble is one thing Harbor holds twice.
type HarborDouble struct {
	TitleID int64  `json:"title_id"`
	Name    string `json:"name"`
	Kind    string `json:"kind"` // copies (two files, one episode or movie) or titles (the same title twice)
	What    string `json:"what"` // "the movie", "S01E03", "the show"
	// OtherID is the second title for kind titles.
	OtherID int64              `json:"other_id,omitempty"`
	Files   []HarborDoubleFile `json:"files"`
	// Spare is the bytes that would come back by keeping only the biggest file.
	Spare int64 `json:"spare"`
}

// HarborDoubleFile is one of the copies.
type HarborDoubleFile struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

func (h *Handlers) harborDoubles(w http.ResponseWriter, r *http.Request) {
	out := []HarborDouble{}
	if h.KidMax(r).Limited() {
		webserver.WriteJSON(w, http.StatusOK, map[string]any{"doubles": out})
		return
	}
	ctx := r.Context()
	db := h.Store.Read()
	// Two or more present files for the same movie or episode in one copy
	// (version) of a title. Music is left out: albums often hold a song twice.
	rows, err := db.QueryContext(ctx, `
		SELECT t.id, t.name, i.kind, COALESCE(json_extract(i.numbers, '$.season'), -1), COALESCE(json_extract(i.numbers, '$.episode'), -1),
		       f.relative_path, f.size, s.id
		FROM files f JOIN json_each(f.slot_ids) j
		JOIN slots s ON s.id = j.value
		JOIN items i ON i.id = s.item_id
		JOIN titles t ON t.id = i.title_id
		WHERE f.state = 'present' AND f.role = 'main' AND i.kind IN ('movie', 'episode') AND t.state != 'removed'
		  AND s.id IN (
		    SELECT j2.value FROM files f2 JOIN json_each(f2.slot_ids) j2
		    WHERE f2.state = 'present' AND f2.role = 'main' GROUP BY j2.value HAVING count(DISTINCT f2.id) > 1)
		ORDER BY t.sort_name, s.id, f.size DESC LIMIT 600`)
	if err != nil {
		webserver.Internal(w, "harbor doubles", err)
		return
	}
	bySlot := map[int64]*HarborDouble{}
	var order []int64
	for rows.Next() {
		var d HarborDouble
		var kind, rel string
		var season, ep int
		var size, slot int64
		if err := rows.Scan(&d.TitleID, &d.Name, &kind, &season, &ep, &rel, &size, &slot); err != nil {
			rows.Close()
			webserver.Internal(w, "harbor doubles", err)
			return
		}
		cur := bySlot[slot]
		if cur == nil {
			d.Kind, d.What = "copies", "the movie"
			if kind == "episode" {
				d.What = fmt.Sprintf("S%02dE%02d", max(season, 0), max(ep, 0))
			}
			d.Files = []HarborDoubleFile{}
			cur = &d
			bySlot[slot] = cur
			order = append(order, slot)
		}
		cur.Files = append(cur.Files, HarborDoubleFile{Name: filepath.Base(rel), Size: size})
	}
	rows.Close()
	for _, s := range order {
		d := bySlot[s]
		d.Spare = spareOf(d.Files)
		out = append(out, *d)
	}
	// The same movie or show added twice (two titles with one TMDB number).
	trows, err := db.QueryContext(ctx, `
		SELECT a.id, a.name, a.kind, b.id FROM titles a JOIN titles b
		  ON b.kind = a.kind AND b.id > a.id AND json_extract(b.source_ids, '$.tmdb') = json_extract(a.source_ids, '$.tmdb')
		WHERE a.kind IN ('movie', 'show') AND json_extract(a.source_ids, '$.tmdb') IS NOT NULL
		  AND a.state != 'removed' AND b.state != 'removed'
		ORDER BY a.sort_name LIMIT 100`)
	if err == nil {
		for trows.Next() {
			d := HarborDouble{Kind: "titles", Files: []HarborDoubleFile{}}
			var kind string
			if trows.Scan(&d.TitleID, &d.Name, &kind, &d.OtherID) == nil {
				d.What = "the " + kind
				out = append(out, d)
			}
		}
		trows.Close()
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Spare > out[j].Spare })
	webserver.WriteJSON(w, http.StatusOK, map[string]any{"doubles": out})
}

// spareOf is the size of every copy but the biggest. Pure.
func spareOf(fs []HarborDoubleFile) int64 {
	var all, big int64
	for _, f := range fs {
		all += f.Size
		big = max(big, f.Size)
	}
	return all - big
}
