package media

import (
	"context"
	"database/sql"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
)

// Sonarr can know a show under another id. When Harbor looks after that very
// folder, the show isn't missing.
func TestSameFolderIsHere(t *testing.T) {
	ctx := context.Background()
	st, err := database.Open(t.TempDir(), database.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	const at = "'2026-01-01T00:00:00Z', '{}', '2026-01-01T00:00:00Z', '{}'"
	if err := st.Write(ctx, func(tx *sql.Tx) error {
		for _, q := range []string{
			"INSERT INTO library_folders(id, created_at, created_by, updated_at, updated_by, path, kind, label) VALUES (90, " + at + ", '/data/Shows', 'show', 'Shows')",
			"INSERT INTO titles(id, created_at, created_by, updated_at, updated_by, kind, name, sort_name, year, source_ids, metadata_source, why_added) VALUES (90, " + at + ", 'show', 'The Blacklist', 'blacklist', 2013, '{\"tvdb\":\"266189\"}', 'tmdb', 'import')",
			"INSERT INTO versions(id, created_at, created_by, updated_at, updated_by, title_id, label, pick_rules_id, library_folder_id, folder_name) VALUES (90, " + at + ", 90, 'Main', (SELECT min(id) FROM pick_rules), 90, 'The Blacklist (2013)')",
		} {
			if _, err := tx.Exec(q); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	s := &Service{Store: st}
	got, err := s.notInHarbor(ctx, "show", []map[string]any{
		{"title": "The Blacklist (2014)", "year": 2014.0, "tvdbId": 394358.0, "path": "/tv/Shows/The Blacklist (2013)"},
		{"title": "King of the Hill", "year": 1997.0, "tvdbId": 73903.0, "path": "/tv/Shows/King of the Hill (1997)"},
		{"title": "No path", "year": 1997.0, "tvdbId": 5.0},
	})
	if err != nil || len(got) != 2 || got[0] != "King of the Hill" {
		t.Fatalf("missing %v, %v", got, err)
	}
}
