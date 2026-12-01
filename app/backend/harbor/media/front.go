package media

// Next episodes first (fixer pick 14, Ben said yes 2026-11-30).
//
// Glowfin's helper sees who is watching what in Jellyfin. Before the
// switch-over it moved those shows' downloads to the front of
// qBittorrent's line by matching torrent names. Once Harbor does Sonarr's
// job, the helper tells Harbor the shows instead, and Harbor moves the
// downloads it knows belong to them (by title, not by name guessing).
// Every 10 minutes Harbor also moves up what someone asked for and is
// waiting on in Requests.

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

// FrontDeps moves downloads of one download app to the front.
type FrontDeps func(ctx context.Context, downloaderID int64, hashes []string) error

var plainRx = regexp.MustCompile(`\(\d{4}\)|\[[^\]]*\]`)
var notWordRx = regexp.MustCompile(`[^a-z0-9]+`)

// plainName is the helper's _plain_name: lower case, no year, letters and
// digits only.
func plainName(s string) string {
	s = plainRx.ReplaceAllString(strings.ToLower(s), " ")
	return notWordRx.ReplaceAllString(strings.ReplaceAll(s, "&", "and"), "")
}

var (
	frontMu   sync.Mutex
	frontedAt = map[string]time.Time{} // download -> when it was moved up
)

// activeDownloads lists the unfinished downloads of titles (by downloader).
func (s *Service) activeDownloads(ctx context.Context, where string, args ...any) map[int64][]string {
	rows, err := s.Store.Read().QueryContext(ctx, `SELECT DISTINCT d.downloader_id, d.external_id FROM downloads d
		JOIN json_each(d.slot_ids) j JOIN slots sl ON sl.id = j.value JOIN items i ON i.id = sl.item_id
		JOIN titles t ON t.id = i.title_id
		WHERE d.state IN ('sent', 'queued', 'downloading', 'stalled') AND (`+where+`)`, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := map[int64][]string{}
	frontMu.Lock()
	defer frontMu.Unlock()
	for rows.Next() {
		var id int64
		var h string
		if rows.Scan(&id, &h) != nil || h == "" {
			continue
		}
		h = strings.ToLower(h)
		if at, ok := frontedAt[h]; ok && time.Since(at) < time.Hour {
			continue
		}
		out[id] = append(out[id], h)
	}
	return out
}

func (s *Service) moveUp(ctx context.Context, by map[int64][]string) int {
	if s.Front == nil {
		return 0
	}
	n := 0
	for id, hs := range by {
		if s.Front(ctx, id, hs) != nil {
			continue
		}
		frontMu.Lock()
		for _, h := range hs {
			frontedAt[h] = time.Now()
		}
		frontMu.Unlock()
		n += len(hs)
	}
	frontMu.Lock()
	for h, at := range frontedAt {
		if time.Since(at) > 6*time.Hour {
			delete(frontedAt, h)
		}
	}
	frontMu.Unlock()
	return n
}

// frontWaiting moves up the downloads of titles someone asked for.
func (s *Service) frontWaiting(ctx context.Context) {
	if s.Front == nil || !s.harborFiles("show") && !s.harborFiles("movie") {
		return
	}
	s.moveUp(ctx, s.activeDownloads(ctx, "t.id IN (SELECT title_id FROM asks WHERE state = 'approved' AND title_id IS NOT NULL)"))
}

// front is called by the helper with the shows being watched right now.
func (s *Service) front(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Shows []string `json:"shows"`
	}
	if err := readBody(r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, "send {\"shows\": [names]}")
		return
	}
	if !s.harborFiles("show") || len(in.Shows) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{"moved": 0})
		return
	}
	want := map[string]bool{}
	for _, n := range in.Shows {
		if p := plainName(n); len(p) >= 4 {
			want[p] = true
		}
	}
	ids := []any{}
	rows, err := s.Store.Read().QueryContext(r.Context(), "SELECT id, name FROM titles WHERE kind = 'show' AND state != 'removed'")
	if err == nil {
		for rows.Next() {
			var id int64
			var name string
			if rows.Scan(&id, &name) == nil && want[plainName(name)] {
				ids = append(ids, id)
			}
		}
		rows.Close()
	}
	moved := 0
	if len(ids) > 0 {
		moved = s.moveUp(r.Context(), s.activeDownloads(r.Context(), "t.id IN ("+strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")+")", ids...))
	}
	writeJSON(w, http.StatusOK, map[string]any{"moved": moved})
}
