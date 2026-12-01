package media

import (
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

func TestEventPaths(t *testing.T) {
	e := database.Event{Data: map[string]any{"paths": []map[string]string{
		{"from": "/dl/a.mkv", "to": "/data/Movies/A (2020)/A (2020).mkv"}, {"from": "/dl/a.srt", "to": "/data/Movies/A (2020)/A (2020).en.srt"}}}}
	got := eventPaths(e)
	if len(got) != 1 || got[0] != "/data/Movies/A (2020)/A (2020).mkv" {
		t.Fatalf("got %v", got)
	}
}

func TestSpecialOf(t *testing.T) {
	zero := 0
	m := metadata.AnimeMap{Entries: []metadata.AnimeEntry{
		{TVDB: 348545, TMDBMovies: []int64{635302}, TVDBSeason: &zero, TVDBOffset: 1},
	}}
	tvdb, ep, ok := specialOf(m, 635302)
	if !ok || tvdb != 348545 || ep != 2 {
		t.Fatalf("got %d %d %v", tvdb, ep, ok)
	}
	if _, _, ok := specialOf(m, 1); ok {
		t.Fatal("an unknown movie matched")
	}
}

func TestSameStory(t *testing.T) {
	if !sameStory("Demon Slayer -Kimetsu no Yaiba- The Movie: Mugen Train", "Mugen Train") {
		t.Fatal("Mugen Train should fit")
	}
	if sameStory("Demon Slayer -Kimetsu no Yaiba- The Movie: Mugen Train", "Entertainment District Arc Recap") {
		t.Fatal("a recap should not fit")
	}
}
