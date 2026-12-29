package library

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
)

// With the anime folder first in the list and none named, only anime goes
// into it (Mystery Team, Ben 2026-12-29).
func TestHarborOnlyAnimeGoesInTheAnimeFolder(t *testing.T) {
	ctx, s, root := context.Background(), open(t), t.TempDir()
	ids := map[string]int64{}
	for _, n := range []string{"Anime Movies", "Movies"} {
		p := filepath.Join(root, n)
		if err := os.Mkdir(p, 0o755); err != nil {
			t.Fatal(err)
		}
		lf, err := AddFolder(ctx, s, FolderInput{Path: p, Kind: "movie", Label: n}, nil, domain.System)
		if err != nil {
			t.Fatal(err)
		}
		ids[n] = lf.ID
	}
	for want, anime := range map[string]bool{"Anime Movies": true, "Movies": false} {
		lf, _, turn, err := TitleFolderFor(ctx, s, 0, "movie", anime, 0, nil, true, domain.System)
		DropTurn(turn)
		if err != nil || lf.ID != ids[want] {
			t.Fatalf("anime %v went to %q: %v", anime, lf.Path, err)
		}
	}
	id, err := AddMovie(ctx, s, dune, AddOptions{WhyAdded: "ask"}, nil, now, domain.System)
	if err != nil {
		t.Fatal(err)
	}
	var at int64
	if err := s.Read().QueryRow("SELECT library_folder_id FROM versions WHERE title_id = ?", id).Scan(&at); err != nil || at != ids["Movies"] {
		t.Fatalf("Dune is in folder %d: %v", at, err)
	}
}
