package requestsdoor

import (
	"context"
	"strconv"
	"strings"
	"time"
)

// Seerr's media states.
const (
	mediaUnknown    = 1
	mediaPending    = 2
	mediaProcessing = 3
	mediaPartly     = 4
	mediaAvailable  = 5
)

// mkey is a title as TMDB names it: kind "movie" or "tv".
type mkey struct {
	kind string
	tmdb string
}

type seasonCount struct{ have, miss int }

type mediaRow struct {
	titleID int64
	have    int
	miss    int
	seasons map[int]*seasonCount
	tvdb    string
	show    bool
	// specialHave and specialMiss count season 0, apart from the real seasons.
	specialHave, specialMiss int
	ask                      string // the newest open ask's state: asked, approved, available, turned_down
	askAt                    string
}

func harborKind(k string) string {
	if k == "tv" {
		return "show"
	}
	return k
}

func placeholders(n int) string {
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

// lookup reads what Harbor has for each title: its Library title and
// episode counts, and the newest ask.
func (d *Door) lookup(ctx context.Context, keys []mkey) map[mkey]*mediaRow {
	out := map[mkey]*mediaRow{}
	if d.Store == nil || len(keys) == 0 {
		return out
	}
	db := d.Store.Read()
	byKind := map[string][]any{}
	seen := map[mkey]bool{}
	for _, k := range keys {
		if k.tmdb == "" || seen[k] || (k.kind != "movie" && k.kind != "tv") {
			continue
		}
		seen[k] = true
		byKind[k.kind] = append(byKind[k.kind], k.tmdb)
	}
	byTitle := map[int64]*mediaRow{}
	for kind, ids := range byKind {
		args := append([]any{harborKind(kind)}, ids...)
		rows, err := db.QueryContext(ctx, `SELECT id, CAST(json_extract(source_ids, '$.tmdb') AS TEXT), COALESCE(CAST(json_extract(source_ids, '$.tvdb') AS TEXT), '')
			FROM titles WHERE kind = ? AND state != 'removed' AND CAST(json_extract(source_ids, '$.tmdb') AS TEXT) IN (`+placeholders(len(ids))+`)`, args...)
		if err == nil {
			for rows.Next() {
				var id int64
				var tmdb, tvdb string
				if rows.Scan(&id, &tmdb, &tvdb) == nil {
					m := &mediaRow{titleID: id, tvdb: tvdb, show: kind == "tv", seasons: map[int]*seasonCount{}}
					out[mkey{kind, tmdb}] = m
					byTitle[id] = m
				}
			}
			rows.Close()
		}
		rows, err = db.QueryContext(ctx, `SELECT tmdb_id, state, asked_at FROM asks WHERE kind = ? AND four_k = 0 AND tmdb_id IN (`+placeholders(len(ids))+`)
			ORDER BY asked_at`, args...)
		if err == nil {
			for rows.Next() {
				var tmdb, state, at string
				if rows.Scan(&tmdb, &state, &at) != nil {
					continue
				}
				k := mkey{kind, tmdb}
				m := out[k]
				if m == nil {
					m = &mediaRow{seasons: map[int]*seasonCount{}}
					out[k] = m
				}
				// A newer ask wins, but a turned-down one never hides an open one.
				if m.ask == "" || state != "turned_down" || m.ask == "turned_down" {
					m.ask, m.askAt = state, at
				}
			}
			rows.Close()
		}
	}
	if len(byTitle) > 0 {
		ids := make([]any, 0, len(byTitle))
		for id := range byTitle {
			ids = append(ids, id)
		}
		rows, err := db.QueryContext(ctx, `SELECT v.title_id, COALESCE(json_extract(i.numbers, '$.season'), 0),
			sum(CASE WHEN s.state IN ('in_library', 'better_wanted') THEN 1 ELSE 0 END),
			sum(CASE WHEN s.state IN ('wanted', 'searching', 'held', 'chosen', 'downloading', 'stalled', 'failed', 'importing', 'needs_a_decision') THEN 1 ELSE 0 END)
			FROM slots s JOIN versions v ON v.id = s.version_id JOIN items i ON i.id = s.item_id
			WHERE v.is_main = 1 AND v.title_id IN (`+placeholders(len(ids))+`) GROUP BY 1, 2`, ids...)
		if err == nil {
			for rows.Next() {
				var id int64
				var season, have, miss int
				if rows.Scan(&id, &season, &have, &miss) != nil {
					continue
				}
				m := byTitle[id]
				if m == nil {
					continue
				}
				// Specials (season 0) never decide whether a show is all here.
				// A show that is only specials still goes by them (status).
				if season > 0 || !m.show {
					m.have += have
					m.miss += miss
				} else {
					m.specialHave += have
					m.specialMiss += miss
				}
				if season > 0 {
					m.seasons[season] = &seasonCount{have, miss}
				}
			}
			rows.Close()
		}
	}
	return out
}

func countStatus(have, miss int) int {
	switch {
	case have > 0 && miss == 0:
		return mediaAvailable
	case have > 0:
		return mediaPartly
	default:
		return mediaProcessing
	}
}

// status is Seerr's media state for one title.
func (m *mediaRow) status() int {
	if m == nil {
		return mediaUnknown
	}
	if m.titleID != 0 {
		if m.have+m.miss == 0 {
			return countStatus(m.specialHave, m.specialMiss)
		}
		return countStatus(m.have, m.miss)
	}
	switch m.ask {
	case "asked":
		return mediaPending
	case "approved":
		return mediaProcessing
	case "available":
		return mediaAvailable
	}
	return mediaUnknown
}

// info is Seerr's mediaInfo for one title, or nil when Harbor knows
// nothing of it.
func (m *mediaRow) info(k mkey) map[string]any {
	if m == nil {
		return nil
	}
	tmdb, _ := strconv.ParseInt(k.tmdb, 10, 64)
	now := time.Now().UTC().Format(time.RFC3339)
	mi := map[string]any{
		"id": m.titleID, "tmdbId": tmdb, "mediaType": k.kind, "status": m.status(), "status4k": mediaUnknown,
		"requests": []any{}, "seasons": []any{}, "createdAt": now, "updatedAt": now,
	}
	if tv, err := strconv.ParseInt(m.tvdb, 10, 64); err == nil && tv > 0 {
		mi["tvdbId"] = tv
	}
	if k.kind == "tv" {
		seasons := []any{}
		for n, c := range m.seasons {
			if c.have == 0 && c.miss == 0 {
				continue
			}
			seasons = append(seasons, map[string]any{"id": n, "seasonNumber": n, "status": countStatus(c.have, c.miss), "status4k": mediaUnknown})
		}
		mi["seasons"] = seasons
	}
	return mi
}

// mark puts mediaInfo on each list item (camel-cased TMDB items with
// mediaType set) that Harbor knows.
func (d *Door) mark(ctx context.Context, items []any) {
	keys := []mkey{}
	for _, it := range items {
		if m, ok := it.(map[string]any); ok {
			if k, ok := itemKey(m); ok {
				keys = append(keys, k)
			}
		}
	}
	found := d.lookup(ctx, keys)
	for _, it := range items {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		if k, ok := itemKey(m); ok {
			if mi := found[k].info(k); mi != nil {
				m["mediaInfo"] = mi
			}
		}
	}
}

func itemKey(m map[string]any) (mkey, bool) {
	kind, _ := m["mediaType"].(string)
	if kind != "movie" && kind != "tv" {
		return mkey{}, false
	}
	id := numString(m["id"])
	return mkey{kind, id}, id != ""
}

func numString(v any) string {
	switch n := v.(type) {
	case float64:
		return strconv.FormatInt(int64(n), 10)
	case int64:
		return strconv.FormatInt(n, 10)
	case int:
		return strconv.Itoa(n)
	case string:
		return strings.TrimSpace(n)
	}
	return ""
}
