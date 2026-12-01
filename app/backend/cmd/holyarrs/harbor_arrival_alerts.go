package main

// Harbor: the Home line for "Check every file before it arrives" (redesign 3).
// When the check turned a file down in the last day (way off in length, or a
// broken picture at the start, middle or end), Home says so once per title;
// Harbor is already looking for another copy by itself.

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/health"
	"github.com/HolyArrs/holyarrs/app/backend/internal/importer"
)

func arrivalAlerts(store *database.Store) []health.HarborAlert {
	if store == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	since := database.FormatTime(time.Now().Add(-24 * time.Hour))
	rows, err := store.ReadEvents().QueryContext(ctx, `SELECT COALESCE(title_id, 0), summary FROM events
		WHERE kind = 'import_rejected' AND at >= ? AND summary LIKE ? ORDER BY at DESC LIMIT 50`, since, "%"+importer.ArrivalMark+"%")
	if err != nil {
		return nil
	}
	type hit struct {
		id  int64
		why string
	}
	var hits []hit
	seen := map[int64]bool{}
	for rows.Next() {
		var h hit
		if rows.Scan(&h.id, &h.why) == nil && h.id > 0 && !seen[h.id] {
			seen[h.id] = true
			hits = append(hits, h)
		}
	}
	rows.Close()
	var out []health.HarborAlert
	for _, h := range hits {
		if len(out) >= 3 {
			break
		}
		var name string
		if store.Read().QueryRowContext(ctx, `SELECT name FROM titles WHERE id = ?`, h.id).Scan(&name) != nil {
			continue
		}
		why := strings.TrimPrefix(h.why, "Import rejected: ")
		why = strings.TrimSpace(strings.TrimSuffix(why, importer.ArrivalMark))
		out = append(out, health.HarborAlert{Key: fmt.Sprintf("arrival:%d", h.id), Level: "amber", Kind: "download",
			Title:  "Harbor turned down a bad copy of " + name + ".",
			Text:   "It was checked before it arrived: " + why + " Harbor is already finding another copy by itself.",
			Button: "Open it", Href: fmt.Sprintf("/library/%d", h.id)})
	}
	return out
}
