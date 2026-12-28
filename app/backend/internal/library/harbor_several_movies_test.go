package library

import (
	"context"
	"path/filepath"
	"testing"
)

// The nightly scan brings in every "matched" folder, and adopt refuses one
// that holds several movies, so the scan must not call it matched.
func TestScanIsUnsureAboutAFolderHoldingSeveralMovies(t *testing.T) {
	s := open(t)
	lf := addFolder(t, s)
	for _, f := range []string{"Heat (1995)/Heat (1995).mkv", "Heat (1995)/Dune - Part Two (2024).mkv"} {
		writeFile(t, filepath.Join(lf.Path, filepath.FromSlash(f)), "movie")
	}
	p, err := PlanAdopt(context.Background(), s.Read(), adoptTMDB, lf.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Folders) != 1 || p.Folders[0].Status != "unsure" {
		t.Fatalf("want one unsure folder, got %+v", p.Folders)
	}
}
