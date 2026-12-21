package shows

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
)

// The find box on Harbor's History looks through every Event: by the title's
// name, its other names, and the Event's own words.
func TestHarborHistoryFind(t *testing.T) {
	ctx := context.Background()
	s, err := database.Open(t.TempDir(), database.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	const at = "2026-01-01T00:00:00Z"
	err = s.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO titles(id,created_at,created_by,updated_at,updated_by,kind,name,sort_name,aliases,metadata_source,why_added) VALUES
			(1,?,'{}',?,'{}','movie','Spider-Man: No Way Home','spider-man','[]','tmdb','by_hand'),
			(2,?,'{}',?,'{}','show','Attack on Titan','attack on titan','["Shingeki no Kyojin"]','tmdb','by_hand')`, at, at, at, at)
		return err
	})
	if err == nil {
		err = s.WriteEvents(ctx, func(tx *sql.Tx) error {
			_, err := tx.Exec(`INSERT INTO events(at,actor,kind,title_id,summary,data,created_at,created_by,updated_at,updated_by) VALUES
				(?,'{}','import_done',1,'one','{}',?,'{}',?,'{}'),
				(?,'{}','import_done',2,'two','{}',?,'{}',?,'{}'),
				(?,'{}','title_removed',NULL,'Removed Old Show from the disk','{}',?,'{}',?,'{}')`, at, at, at, at, at, at, at, at, at)
			return err
		})
	}
	if err != nil {
		t.Fatal(err)
	}
	for typed, want := range map[string]int{"spider man": 1, "shingeki": 1, "old show": 1, "nothing here": 0, "  ": 3, "%": 3} {
		rec := httptest.NewRecorder()
		ListEvents(s, nil)(rec, httptest.NewRequest("GET", "/api/v1/events?find="+url.QueryEscape(typed), nil))
		var got struct {
			Total int `json:"total"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || got.Total != want {
			t.Errorf("%q: total %d (%v), want %d", typed, got.Total, err, want)
		}
	}
}
