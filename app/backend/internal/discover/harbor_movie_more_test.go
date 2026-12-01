package discover

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestExtrasIn(t *testing.T) {
	dir := t.TempDir()
	write := func(rel string) {
		p := filepath.Join(dir, rel)
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("Heat (1995).mkv")
	write("Heat (1995)-trailer.mkv")
	write("Behind The Scenes/Making Heat.mkv")
	write("notes.txt")
	got := extrasIn(dir, "Heat (1995).mkv", time.Now())
	if len(got) != 2 {
		t.Fatalf("want 2 extras, got %+v", got)
	}
	if got[0].Kind != "trailer" || got[0].From != "from Trailarr" || got[0].Name != "Heat (1995)" {
		t.Fatalf("trailer: %+v", got[0])
	}
	if got[1].Kind != "behind" || got[1].From != "came with the movie" || got[1].Name != "Making Heat" {
		t.Fatalf("behind the scenes: %+v", got[1])
	}
}

func TestLookingWord(t *testing.T) {
	if lookingWord(true, true, map[string]bool{"better_wanted": true}) != "better" || lookingWord(true, true, map[string]bool{"in_library": true}) != "done" || lookingWord(false, true, nil) != "off" || lookingWord(true, false, map[string]bool{"wanted": true}) != "wanted" {
		t.Fatal("looking words")
	}
}
