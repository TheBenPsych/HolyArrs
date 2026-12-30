package media

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/secrets"
	"github.com/HolyArrs/holyarrs/app/backend/internal/migrate/secretsfile"
)

// Lidarr moves as carefully as Radarr and Sonarr: an artist Angler lacks
// holds the Move button, and downloads on the way are waited for.
func TestLidarrMoveChecksArtistsAndDownloads(t *testing.T) {
	lidarr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/artist":
			_, _ = w.Write([]byte(`[{"artistName":"Nirvana","foreignArtistId":"AAA-1"},{"artistName":"Nirvana","foreignArtistId":"bbb-2"}]`))
		case "/api/v1/queue":
			_, _ = w.Write([]byte(`{"totalRecords":3}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer lidarr.Close()

	ctx := context.Background()
	st, err := database.Open(t.TempDir(), database.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	v, err := secrets.Open(ctx, st, make([]byte, secrets.KeySize))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO users(id, created_at, created_by, updated_at, updated_by, name, role, password_hash) VALUES
			(1, '2026-01-01T00:00:00Z', '{}', '2026-01-01T00:00:00Z', '{}', 'owner', 'owner', 'x')`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := secretsfile.SaveMoveCredential(ctx, st, v, "lidarr", secretsfile.MoveCredential{Address: lidarr.URL, APIKey: "k", AllowLocalNetwork: true}, domain.System); err != nil {
		t.Fatal(err)
	}
	s := &Service{ConfigDir: t.TempDir(), Store: st, Vault: v}

	var got *SwitchCheck
	for _, c := range s.checks(ctx, "lidarr", nil, nil, nil) {
		if c.Name == "Everything from Lidarr is in Angler" {
			got = &c
		}
	}
	if got == nil || got.OK || !got.Must {
		t.Fatalf("artists Angler lacks must hold the button: %+v", got)
	}
	if n, ok := s.oldQueue(ctx, "lidarr"); !ok || n != 3 {
		t.Fatalf("Lidarr's downloads: %d %v", n, ok)
	}

	// Two artists share a name, so only the id tells them apart.
	list := []map[string]any{{"artistName": "Nirvana", "foreignArtistId": "AAA-1"}, {"artistName": "Nirvana", "foreignArtistId": "bbb-2"}}
	if m := missingFrom(map[string]bool{"musicbrainz:aaa-1": true, "name:nirvana:0": true}, list); len(m) != 1 {
		t.Fatalf("missing %v", m)
	}
}
