package media

// Finished downloads leave qBittorrent by themselves, as they did with
// Radarr and Sonarr ("Remove completed" there). A new Downloader keeps its
// torrents until a person ticks "Remove after seeding", and nothing ticked it
// when Radarr moved, so every finished movie stayed in the list (Ben
// 2026-12-25). While Harbor does Radarr's or Sonarr's job this is on, with
// the download's files. internal/downloads/seed_cleanup.go does the removing:
// only torrents Harbor grabbed, only once the import is done and qBittorrent
// is done seeding, and never a file in a Library folder.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
)

// clearDoneFile remembers what each Downloader was set to before, by id. One
// that is in it is never switched on again, so a person can untick it.
const clearDoneFile = "harbor-clear-done-before.json"

type clearBefore struct {
	AfterImport string `json:"after_import"`
	DeleteFiles bool   `json:"delete_files"`
}

// clearDoneFollow keeps "Remove after seeding" in step with the switch-over:
// on once Harbor sends downloads itself, back to what it was when Radarr and
// Sonarr both do their own again.
func (s *Service) clearDoneFollow(ctx context.Context) {
	if s.Store == nil || s.ConfigDir == "" {
		return
	}
	s.cmu.Lock()
	defer s.cmu.Unlock()
	st := s.loadCharge()
	_, movies := st.Apps["radarr"]
	_, shows := st.Apps["sonarr"]
	if err := s.clearDone(ctx, movies || shows); err != nil {
		log.Printf("harbor switch: couldn't set finished downloads to leave the download app: %v", err)
	}
}

func (s *Service) clearDone(ctx context.Context, on bool) error {
	file := filepath.Join(s.ConfigDir, clearDoneFile)
	before := map[int64]clearBefore{}
	b, err := os.ReadFile(file)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err == nil {
		if err := json.Unmarshal(b, &before); err != nil {
			return err
		}
	}
	if !on && len(before) == 0 {
		return nil
	}
	list, err := database.Select[domain.Downloader](ctx, s.Store.Read(), "downloaders", "protocol = 'torrent' AND removed = 0")
	if err != nil {
		return err
	}
	var ids []int64
	for _, d := range list {
		if _, seen := before[d.ID]; seen == on {
			continue
		}
		ids = append(ids, d.ID)
		if on {
			before[d.ID] = clearBefore{d.AfterImport, d.SeedGoal.DeleteFiles}
		}
	}
	if len(ids) == 0 && on {
		return nil
	}
	return s.Store.Write(ctx, func(tx *sql.Tx) error {
		for _, id := range ids {
			var d domain.Downloader
			if err := database.Get(ctx, tx, "downloaders", id, &d); err != nil {
				return err
			}
			if on && d.AfterImport == "remove" {
				continue // a person's own choice, files and all
			}
			d.AfterImport, d.SeedGoal.DeleteFiles = "remove", true
			if !on {
				d.AfterImport, d.SeedGoal.DeleteFiles = before[id].AfterImport, before[id].DeleteFiles
			}
			if err := database.Update(tx, "downloaders", &d, domain.System); err != nil {
				return err
			}
		}
		// Last, so the note and the setting are saved together or not at all.
		if !on {
			return os.Remove(file)
		}
		out, err := json.Marshal(before)
		if err != nil {
			return err
		}
		return os.WriteFile(file, out, 0o600)
	})
}
