package discover

import "testing"

func TestHarborAskerTable(t *testing.T) {
	rows := []harborAskRow{
		{user: 2, name: "Sam", kind: "movie", state: "available", titleID: 10},
		{user: 2, name: "Sam", kind: "show", state: "available", titleID: 11},
		{user: 2, name: "Sam", kind: "show", state: "asked"},
		{user: 2, name: "Sam", kind: "show", state: "approved", titleID: 12},
		{user: 3, name: "Mia", kind: "artist", state: "turned_down", titleID: 20},
	}
	anime := map[int64]bool{11: true, 12: true}
	sizes := map[int64]int64{10: 5, 11: 7, 12: 1, 20: 100}
	watched := map[string]bool{harborWatchKey(10, "sam"): true}
	got := harborAskerTable(rows, anime, sizes, watched, true)
	if len(got) != 2 || got[0].Name != "Sam" {
		t.Fatalf("order: %+v", got)
	}
	s := got[0]
	if s.Asked != 4 || s.Arrived != 2 || s.Waiting != 1 || s.Watched != 1 || s.Bytes != 13 || s.Mostly != "anime" {
		t.Fatalf("Sam: %+v", s)
	}
	m := got[1]
	if m.Bytes != 0 || m.Mostly != "music" || m.Arrived != 0 {
		t.Fatalf("Mia: %+v", m)
	}
}

func TestHarborAnime(t *testing.T) {
	if !harborAnime("ja", []string{"Animation", "Drama"}) || harborAnime("en", []string{"Animation"}) || harborAnime("ja", []string{"Drama"}) {
		t.Fatal("anime test is off")
	}
}
