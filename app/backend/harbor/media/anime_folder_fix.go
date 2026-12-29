package media

// Eight titles that are not anime were saved in an anime folder (Ben
// 2026-12-29: Mystery Team and Surf's Up 2 stood in Glowfin's Anime movies).
// Nothing named a folder for them, so Angler took the first on its list,
// which was the anime one. mediafiles.FirstFolderFor stops new ones; this
// puts the eight that were found back in the plain folder, once each. A title
// a person moves again afterwards stays where they put it.

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/library"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

const (
	animeFixFile  = "harbor-anime-folder-fix.json"
	animeFixTries = 6 // 10 minutes apart; then it is left alone
	animeFixDone  = -1
)

// misplaced are Ben's titles by their id, with a word of the name so that no
// other library's title is ever touched.
var misplaced = []struct {
	id   int64
	kind string
	word string
}{
	{4200, "movie", "mystery team"},
	{4198, "movie", "wavemania"},
	{4298, "movie", "berlin decision"},
	{4284, "show", "bad monkey"},
	{4201, "show", "da ali g"},
	{4202, "show", "human"},
	{4282, "show", "jonben"},
	{4283, "show", "stick"},
}

func (s *Service) fixAnimeFolders(ctx context.Context) {
	if s.Store == nil || s.Library == nil || s.ConfigDir == "" || watchOnly() {
		return
	}
	file := filepath.Join(s.ConfigDir, animeFixFile)
	tries := map[string]int{}
	if b, err := os.ReadFile(file); err == nil {
		if json.Unmarshal(b, &tries) != nil {
			return
		}
	} else if !os.IsNotExist(err) {
		return
	}
	changed := false
	for _, m := range misplaced {
		key := strconv.FormatInt(m.id, 10)
		if n := tries[key]; n == animeFixDone || n >= animeFixTries {
			continue
		}
		changed = true
		done, err := s.fixAnimeFolder(ctx, m.id, m.kind, m.word)
		if err != nil {
			log.Printf("harbor: couldn't move title %d out of the anime folder: %v", m.id, err)
		}
		if done {
			tries[key] = animeFixDone
		} else {
			tries[key]++
		}
	}
	if !changed {
		return
	}
	if b, err := json.Marshal(tries); err == nil {
		if err := os.WriteFile(file, b, 0o600); err != nil {
			log.Printf("harbor: couldn't save %s: %v", animeFixFile, err)
		}
	}
}

// fixAnimeFolder says true once the title needs nothing more. A title with
// files is moved by a Job, so the next round is the one that says true.
func (s *Service) fixAnimeFolder(ctx context.Context, id int64, kind, word string) (bool, error) {
	db := s.Store.Read()
	var t mediafiles.Title
	if err := database.Get(ctx, db, "titles", id, &t); err != nil {
		return errors.Is(err, database.ErrNotFound), err
	}
	if t.Kind != kind || t.State == "removed" || !strings.Contains(strings.ToLower(t.Name), word) {
		return true, nil
	}
	var at int64
	var path string
	if err := db.QueryRowContext(ctx, `SELECT lf.id, lf.path FROM versions v JOIN library_folders lf ON lf.id = v.library_folder_id
		WHERE v.title_id = ? AND v.is_main = 1`, id).Scan(&at, &path); err != nil {
		return false, err
	}
	if !mediafiles.AnimeFolder(path) {
		return true, nil
	}
	to, found, err := mediafiles.FirstFolderFor(ctx, db, kind, false)
	if err != nil {
		return false, err
	}
	if !found || to.ID == at || mediafiles.AnimeFolder(to.Path) {
		return true, nil
	}
	if s.count(ctx, "SELECT count(*) FROM files f JOIN versions v ON v.id = f.version_id WHERE v.title_id = "+strconv.FormatInt(id, 10)+" AND f.state = 'present'") == 0 {
		res, err := s.Library.Edit(ctx, id, library.TitleChange{LibraryFolderID: &to.ID}, false, domain.System)
		return err == nil && res.FolderMoved, err
	}
	_, err = s.Library.Move(ctx, id, to.ID, true, domain.System)
	return false, err
}
