package subtitles

import (
	"context"
	"database/sql"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
)

func TestTurnOffClosedSites(t *testing.T) {
	s, err := database.Open(t.TempDir(), database.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	ctx := context.Background()
	add := func(name, kind, url string) {
		t.Helper()
		if err := s.Write(ctx, func(tx *sql.Tx) error {
			_, err := tx.Exec(`INSERT INTO subtitle_sites (name, kind, url, state, limits, created_at, created_by, updated_at, updated_by)
				VALUES (?, ?, ?, 'enabled', '{}', '2026-12-18T00:00:00Z', '{}', '2026-12-18T00:00:00Z', '{}')`, name, kind, url)
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	add("Anime Tosho", "animetosho", "https://feed.animetosho.org")
	add("My copy", "animetosho", "http://192.168.1.5:9000")
	add("Gestdown", "gestdown", "https://api.gestdown.info")
	if err := TurnOffClosedSites(ctx, s); err != nil {
		t.Fatal(err)
	}
	var off string
	if err := s.Read().QueryRow("SELECT group_concat(name) FROM subtitle_sites WHERE state = 'disabled'").Scan(&off); err != nil || off != "Anime Tosho" {
		t.Fatalf("turned off %q (%v), want only Anime Tosho", off, err)
	}
}
