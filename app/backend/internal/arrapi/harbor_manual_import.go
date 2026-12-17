package arrapi

// Harbor only (gap check S3, Ben said yes 2026-12-17).
//
// Glowfin's fixer for shows whose episodes are numbered differently (Angel
// Beats, Steins;Gate 0) does two things an old app answers: it asks which
// files of a finished download are still unsorted (GET manualimport), then
// says which episode each one is (the ManualImport command). Harbor always
// answered "nothing to sort" and did not know the command, so the fixer went
// quiet once Sonarr moved. Both are answered for real here, through the
// same by-hand import the Downloads page uses.

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"path/filepath"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/releasename"
	"github.com/HolyArrs/holyarrs/app/backend/internal/importer"
	"github.com/HolyArrs/holyarrs/app/backend/internal/library"
)

// manualFile is one file of a ManualImport command.
type manualFile struct {
	Path       string  `json:"path"`
	SeriesID   int64   `json:"seriesId"`
	MovieID    int64   `json:"movieId"`
	EpisodeIDs []int64 `json:"episodeIds"`
}

// manualImportList answers GET manualimport?downloadId=...: the videos of
// that finished download.
func (h *handler) manualImportList(w http.ResponseWriter, r *http.Request) {
	out := []map[string]any{}
	id := r.URL.Query().Get("downloadId")
	for i, c := range importer.HarborDownloadVideos(r.Context(), h.Store, id) {
		p := releasename.Parse(filepath.Base(c.Path), releasename.Hints{Size: c.Size})
		out = append(out, map[string]any{
			"id": i + 1, "path": c.Path, "name": filepath.Base(c.Path), "folderName": filepath.Base(filepath.Dir(c.Path)),
			"size": c.Size, "downloadId": id, "releaseGroup": p.Group.Value, "languages": []any{}, "indexerFlags": 0, "rejections": []any{},
			"quality": map[string]any{"quality": map[string]any{"id": 0, "name": "Unknown"}, "revision": map[string]any{"version": 1, "real": 0, "isRepack": false}},
		})
	}
	writeJSON(w, http.StatusOK, out)
}

// manualImport files each named file into the episode (or movie) the
// command gives it. A file that can't be filed is logged and skipped; the
// others still go in.
func (h *handler) manualImport(ctx context.Context, files []manualFile, by domain.Actor) error {
	var items []importer.ByHandItem
	for _, f := range files {
		var slotID int64
		switch {
		case len(f.EpisodeIDs) > 0:
			if slots, err := library.EpisodeSearchSlots(ctx, h.Store.Read(), f.EpisodeIDs[:1]); err == nil && len(slots) > 0 {
				slotID = slots[0].ID
			}
		case f.MovieID > 0:
			if slots, err := library.MovieSearchSlots(ctx, h.Store.Read(), []int64{f.MovieID}); err == nil && len(slots) > 0 {
				slotID = slots[0].ID
			}
		}
		if slotID == 0 || f.Path == "" {
			log.Printf("old-app API: ManualImport: no episode or movie here for %q", filepath.Base(f.Path))
			continue
		}
		items = append(items, importer.ByHandItem{Path: f.Path, SlotID: slotID, Mode: "copy"})
	}
	if len(items) == 0 {
		return nil
	}
	res, err := (&importer.Importer{Store: h.Store}).ImportByHand(ctx, items, by)
	if err != nil {
		return fmt.Errorf("manual import: %w", err)
	}
	for _, r := range res {
		if r.Error != "" {
			log.Printf("old-app API: ManualImport: %s: %s (%s)", filepath.Base(r.Path), r.Outcome, r.Error)
		}
	}
	return nil
}
