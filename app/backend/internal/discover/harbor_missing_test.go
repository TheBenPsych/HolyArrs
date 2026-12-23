package discover

import (
	"context"
	"database/sql"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
)

func TestHarborMissingRows(t *testing.T) {
	rows := harborMissingRows([]harborMissingItem{
		{titleID: 1, itemKind: "episode", season: 2, episode: 10, hasNums: true, airDate: "2026-11-20", state: "wanted", searched: "2026-11-30T10:00:00Z"},
		{titleID: 1, itemKind: "episode", season: 2, episode: 9, hasNums: true, airDate: "2026-11-13", state: "failed", reason: "only fakes found"},
		{titleID: 1, itemKind: "episode", season: 3, episode: 1, hasNums: true, airDate: "2027-01-01", state: "not_out_yet"},
		{titleID: 2, itemKind: "track", partName: "Homework", partDate: "1997-01-20", state: "wanted"},
		{titleID: 2, itemKind: "track", partName: "Homework", partDate: "1997-01-20", state: "wanted"},
		{titleID: 3, itemKind: "movie", state: "better_wanted"},
		{titleID: 4, itemKind: "episode", season: 0, episode: 3, hasNums: true, state: "wanted"},
		{titleID: 4, itemKind: "episode", season: 0, episode: 4, hasNums: true, state: "wanted"},
		{titleID: 5, itemKind: "movie", state: "in_library"},
	})
	got := map[int64]map[string]HarborMissingRow{}
	for _, r := range rows {
		if got[r.TitleID] == nil {
			got[r.TitleID] = map[string]HarborMissingRow{}
		}
		got[r.TitleID][r.Tab] = r
	}
	if r := got[1]["missing"]; r.What != "S2 E9, E10" || r.Count != 2 || !r.Failed || r.AiredAt != "2026-11-13" || r.Reason != "only fakes found" || r.LastLook == "" {
		t.Fatalf("show row: %+v", r)
	}
	if r := got[1]["waiting"]; r.What != "S3 E1" {
		t.Fatalf("waiting row: %+v", r)
	}
	if r := got[2]["missing"]; r.What != "Homework (1997)" || r.Count != 1 {
		t.Fatalf("album row: %+v", r)
	}
	if r := got[3]["better"]; r.Count != 1 {
		t.Fatalf("movie row: %+v", r)
	}
	if r := got[4]["specials"]; r.What != "Specials 3, 4" {
		t.Fatalf("specials row: %+v", r)
	}
	if _, ok := got[4]["missing"]; ok {
		t.Fatal("specials must stay off the Missing tab")
	}
	if _, ok := got[5]; ok {
		t.Fatal("a title that is here must not be listed")
	}
}

// A full list of better copies never pushes a missing title out.
func TestHarborMissingItemsKeepsNewTitles(t *testing.T) {
	st, err := database.Open(t.TempDir(), database.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	add := func(tx *sql.Tx, id int, state string) error {
		for _, q := range []string{
			`INSERT INTO titles (id, created_at, created_by, updated_at, updated_by, kind, name, sort_name, source_ids, metadata_source, why_added, state, keep_up_to_date)
				VALUES (?1, 't', '{}', 't', '{}', 'movie', 'M' || ?1, 'm', '{}', 'local', 'by_hand', 'active', 1)`,
			`INSERT INTO items (id, created_at, created_by, updated_at, updated_by, title_id, kind, keep_up_to_date) VALUES (?1, 't', '{}', 't', '{}', ?1, 'movie', 1)`,
			`INSERT INTO versions (id, created_at, created_by, updated_at, updated_by, title_id, label, pick_rules_id, library_folder_id, folder_name, is_main, keep_up_to_date)
				VALUES (?1, 't', '{}', 't', '{}', ?1, 'HD', (SELECT id FROM pick_rules LIMIT 1), 1, 'M' || ?1, 1, 1)`,
		} {
			if _, err := tx.Exec(q, id); err != nil {
				return err
			}
		}
		_, err := tx.Exec(`INSERT INTO slots (created_at, created_by, updated_at, updated_by, item_id, version_id, state) VALUES ('t', '{}', 't', '{}', ?1, ?1, ?2)`, id, state)
		return err
	}
	if err := st.Write(ctx, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT INTO library_folders (id, created_at, created_by, updated_at, updated_by, path, kind, label, health) VALUES (1, 't', '{}', 't', '{}', '/m', 'movie', 'Movies', 'ok')`); err != nil {
			return err
		}
		for id := 1; id <= 5; id++ {
			if err := add(tx, id, "better_wanted"); err != nil {
				return err
			}
		}
		return add(tx, 6, "wanted")
	}); err != nil {
		t.Fatal(err)
	}
	miss, err := harborMissingItems(ctx, st.Read(), "'wanted', 'failed'", 0)
	if err != nil || len(miss) != 1 || miss[0].titleID != 6 {
		t.Fatalf("missing %v %v", miss, err)
	}
	better, err := harborMissingItems(ctx, st.Read(), "'better_wanted'", 3)
	if err != nil || len(better) != 3 || better[0].titleID != 5 {
		t.Fatalf("a cut list keeps the newest titles: %v %v", better, err)
	}
}
