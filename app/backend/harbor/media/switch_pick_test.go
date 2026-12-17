package media

import "testing"

func TestSeerrPick(t *testing.T) {
	profiles := []map[string]any{{"id": 8.0, "name": "HD - 720p/1080p"}, {"id": 11.0, "name": "HD - 720p/1080p (sonarr)"}, {"id": 10.0, "name": "Anime HD (sonarr)"}}
	if p, err := seerrPick("sonarr", "quality choice", "Anime HD", profiles, "name"); err != nil || intOf(p["id"]) != 10 {
		t.Fatalf("the copied choice should match, got %v %v", p, err)
	}
	if p, err := seerrPick("sonarr", "quality choice", "hd - 720p/1080p", profiles, "name"); err != nil || intOf(p["id"]) != 8 {
		t.Fatalf("the same name wins, got %v %v", p, err)
	}
	if _, err := seerrPick("sonarr", "quality choice", "Ultra", profiles, "name"); err == nil {
		t.Fatal("a name with no match must stop the move, not take the first")
	}
	folders := []map[string]any{{"path": "/media/Shows"}, {"path": "/media/Anime"}}
	if p, err := seerrPick("sonarr", "anime folder", "/data/Anime/", folders, "path"); err != nil || strOf(p["path"]) != "/media/Anime" {
		t.Fatalf("the same folder name should match, got %v %v", p, err)
	}
	if p, _ := seerrPick("radarr", "folder", "/x", folders[:1], "path"); strOf(p["path"]) != "/media/Shows" {
		t.Fatal("one choice is always taken")
	}
}

func TestMissingFrom(t *testing.T) {
	have := map[string]bool{"tvdb:121361": true, "name:ghosts:2021": true}
	list := []map[string]any{
		{"title": "Game of Thrones", "year": 2011.0, "tvdbId": 121361.0},
		{"title": "Ghosts", "year": 2021.0, "tvdbId": 0.0},
		{"title": "Timberlake", "year": 2026.0, "tvdbId": 999.0},
	}
	got := missingFrom(have, list)
	if len(got) != 1 || got[0] != "Timberlake" {
		t.Fatalf("got %v", got)
	}
}
