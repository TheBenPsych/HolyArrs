package importer

// Harbor only (gap check S3, Ben said yes 2026-12-17): Glowfin's fixer for
// shows with shifted episode numbers asks Sonarr which files of a finished
// download still need sorting. Harbor answered "none" every time. This
// lists them for real.

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/releasename"
)

// HarborDownloadVideos lists the videos of a finished download, found by
// the id its download app gave it (a torrent's hash). Samples, programs and
// fake double extensions are left out, as in Review.
func HarborDownloadVideos(ctx context.Context, st *database.Store, externalID string) []Candidate {
	externalID = strings.TrimSpace(externalID)
	if st == nil || externalID == "" {
		return nil
	}
	db := st.Read()
	ds, err := database.Select[domain.Download](ctx, db, "downloads", "lower(external_id) = lower(?) AND state IN ('finished', 'seeding') ORDER BY id DESC LIMIT 1", externalID)
	if err != nil || len(ds) == 0 {
		return nil
	}
	d := ds[0]
	var dr domain.Downloader
	if database.Get(ctx, db, "downloaders", d.DownloaderID, &dr) != nil {
		return nil
	}
	root, ok := domain.MapPath(d.SavePath, dr.PathMap)
	if !ok {
		return nil
	}
	cands, _ := candidates(root, d.FilesSeen)
	var out []Candidate
	for _, c := range cands {
		ext := strings.ToLower(filepath.Ext(c.Path))
		p := releasename.Parse(filepath.Base(c.Path), releasename.Hints{Size: c.Size})
		if !videoExt[ext] || programExt[ext] || p.Has("double_extension") || isSample(c.Path, p) {
			continue
		}
		out = append(out, c)
	}
	return out
}
