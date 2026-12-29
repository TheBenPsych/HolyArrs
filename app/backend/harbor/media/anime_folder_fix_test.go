package media

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/jobs"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/library"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

// The titles Ben found go to Movies, with and without a file; another title
// under one of those ids, or one moved back by a person, stays.
func TestMisplacedTitlesLeaveTheAnimeFolder(t *testing.T) {
	t.Setenv("HARBOR_WATCH_ONLY", "")
	ctx, root := context.Background(), t.TempDir()
	st, err := database.Open(t.TempDir(), database.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	folder := map[string]int64{}
	for _, n := range []string{"Anime Movies", "Movies"} {
		p := filepath.Join(root, n)
		if err := os.Mkdir(p, 0o755); err != nil {
			t.Fatal(err)
		}
		lf, err := library.AddFolder(ctx, st, library.FolderInput{Path: p, Kind: "movie", Label: n}, nil, domain.System)
		if err != nil {
			t.Fatal(err)
		}
		folder[n] = lf.ID
	}
	add := func(name, tmdb string) int64 {
		t.Helper()
		id, err := library.AddMovie(ctx, st, metadata.Movie{Name: name, Year: 2009, IDs: map[string]string{"tmdb": tmdb}},
			library.AddOptions{LibraryFolderID: folder["Anime Movies"], WhyAdded: "ask"}, nil, time.Now(), domain.System)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	surf, other, team := add("Surf's Up 2: WaveMania", "1"), add("Something Else", "2"), add("Mystery Team", "3")
	old := misplaced
	defer func() { misplaced = old }()
	misplaced = append(misplaced[:0:0], old[:3]...)
	misplaced[0].id, misplaced[1].id, misplaced[2].id = team, surf, other
	if err := st.Write(ctx, func(tx *sql.Tx) error {
		var v int64
		if err := tx.QueryRow("SELECT id FROM versions WHERE title_id = ?", team).Scan(&v); err != nil {
			return err
		}
		f := mediafiles.File{VersionID: v, RelativePath: "Mystery Team (2009)/Mystery Team (2009).mkv", Size: 1, State: "present", Origin: "found", SlotIDs: []int64{}, AddedAt: time.Now(), PlacedBy: "none", Role: "main", Languages: []string{}, MediaInfo: map[string]any{}}
		_, err := database.Insert(tx, "files", &f, domain.System)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	where := func(id int64) (at int64) {
		t.Helper()
		if err := st.Read().QueryRow("SELECT library_folder_id FROM versions WHERE title_id = ?", id).Scan(&at); err != nil {
			t.Fatal(err)
		}
		return at
	}
	s := &Service{ConfigDir: t.TempDir(), Store: st, Library: &library.Service{Store: st, Queue: jobs.New(st, jobs.Options{})}}
	s.fixAnimeFolders(ctx)
	if where(surf) != folder["Movies"] {
		t.Fatal("Surf's Up 2 is still in the anime folder")
	}
	if where(other) != folder["Anime Movies"] {
		t.Fatal("another title was moved")
	}
	var move string
	if err := st.Read().QueryRow("SELECT params FROM jobs WHERE kind = ? AND subject LIKE ?", library.KindMoveTitle, "%"+strconv.FormatInt(team, 10)+"%").Scan(&move); err != nil || !strings.Contains(move, `"apply":true`) {
		t.Fatalf("Mystery Team's file isn't being moved: %q %v", move, err)
	}
	back := folder["Anime Movies"]
	if _, err := s.Library.Edit(ctx, surf, library.TitleChange{LibraryFolderID: &back}, false, domain.System); err != nil {
		t.Fatal(err)
	}
	s.fixAnimeFolders(ctx)
	if where(surf) != back {
		t.Fatal("a person's own choice was undone")
	}
}
