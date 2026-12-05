package metadata

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestPreferMALNamesFirst(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/anime/5114" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"data":{"title":"Hagane no Renkinjutsushi: Fullmetal Alchemist","title_english":"Fullmetal Alchemist: Brotherhood","title_japanese":"鋼の錬金術師","title_synonyms":["FMA:B"]}}`))
	}))
	defer srv.Close()
	j := &Jikan{BaseURL: srv.URL, HTTP: srv.Client()}
	old := MALNames
	MALNames = j.Names
	defer func() { MALNames = old }()

	m := AnimeMap{
		Entries: []AnimeEntry{{AniList: 5114, MAL: 5114}, {AniList: 99, MAL: 77}},
		Titles:  []AnimeTitle{{AniList: 5114, Romaji: "Hagane no Renkinjutsushi: FULLMETAL ALCHEMIST", English: "Fullmetal Alchemist: Brotherhood"}, {AniList: 99, Romaji: "Only AniList"}},
	}
	preferMAL(context.Background(), &m)
	if m.Titles[0].Romaji != "Hagane no Renkinjutsushi: Fullmetal Alchemist" || m.Titles[0].MAL != 5114 {
		t.Fatalf("MAL names should come first: %+v", m.Titles[0])
	}
	if m.Titles[1].Romaji != "Only AniList" || m.Titles[1].MAL != 0 {
		t.Fatalf("a title MAL doesn't know keeps AniList's names: %+v", m.Titles[1])
	}
	alt := m.AltNames("Fullmetal Alchemist: Brotherhood")
	if alt[0] != "Hagane no Renkinjutsushi: Fullmetal Alchemist" || !slices.Contains(alt, "FMA:B") || !slices.Contains(alt, "Only AniList") {
		t.Fatalf("alt names: %q", alt)
	}
}

func TestPreferMALOffLeavesMap(t *testing.T) {
	old := MALNames
	MALNames = nil
	defer func() { MALNames = old }()
	m := AnimeMap{Entries: []AnimeEntry{{AniList: 1, MAL: 1}}, Titles: []AnimeTitle{{AniList: 1, Romaji: "A"}}}
	preferMAL(context.Background(), &m)
	if m.Titles[0].Romaji != "A" || m.Titles[0].MAL != 0 {
		t.Fatalf("changed: %+v", m.Titles[0])
	}
}
