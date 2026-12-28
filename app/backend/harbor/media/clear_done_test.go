package media

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
)

// Finished downloads leave qBittorrent once Radarr has moved, a person can
// still turn that off, and putting Radarr back puts the old choice back.
func TestFinishedDownloadsLeaveAfterMove(t *testing.T) {
	ctx := context.Background()
	st, err := database.Open(t.TempDir(), database.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	s := &Service{ConfigDir: t.TempDir(), Store: st}
	ratio := 1.5
	add := func(name, protocol, after string) int64 {
		d := domain.Downloader{Name: name, Adapter: "qbittorrent", Protocol: protocol, URL: "http://" + name, Category: "radarr",
			Priority: 1, PathMap: []domain.PathMap{}, AfterImport: after, State: "ok", SeedGoal: domain.SeedGoal{Ratio: &ratio}, Tags: []string{}}
		var id int64
		if err := st.Write(ctx, func(tx *sql.Tx) (err error) { id, err = database.Insert(tx, "downloaders", &d, domain.System); return }); err != nil {
			t.Fatal(err)
		}
		return id
	}
	want := func(when string, id int64, after string, files bool) {
		t.Helper()
		var d domain.Downloader
		if err := database.Get(ctx, st.Read(), "downloaders", id, &d); err != nil {
			t.Fatal(err)
		}
		if d.AfterImport != after || d.SeedGoal.DeleteFiles != files {
			t.Fatalf("%s: %s is %q, files %v", when, d.Name, d.AfterImport, d.SeedGoal.DeleteFiles)
		}
		if d.SeedGoal.Ratio == nil || *d.SeedGoal.Ratio != ratio {
			t.Fatalf("%s: the seeding goal of %s was lost", when, d.Name)
		}
	}
	qbit, own, usenet := add("qbit", "torrent", "leave"), add("own", "torrent", "remove"), add("usenet", "usenet", "leave")

	s.clearDoneFollow(ctx)
	want("nothing moved", qbit, "leave", false)

	_ = s.chargeSet(func(c *chargeState) { c.Apps["radarr"] = chargeEntry{By: "Ben"} })
	s.clearDoneFollow(ctx)
	want("moved", qbit, "remove", true)
	want("moved, a person's own choice", own, "remove", false)
	want("moved, not torrents", usenet, "leave", false)

	if err := st.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec("UPDATE downloaders SET after_import = 'leave' WHERE id = ?", qbit)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	s.clearDoneFollow(ctx)
	want("turned off by a person", qbit, "leave", true)

	_ = s.chargeSet(func(c *chargeState) { delete(c.Apps, "radarr") })
	s.clearDoneFollow(ctx)
	want("put back", qbit, "leave", false)
	want("put back, a person's own choice", own, "remove", false)

	_ = s.chargeSet(func(c *chargeState) { c.Apps["radarr"] = chargeEntry{By: "Ben"} })
	s.clearDoneFollow(ctx)
	want("moved again", qbit, "remove", true)
}

// A look-only qBittorrent may be changed once Radarr has moved, also where
// the first version of this already left its note, and the live connection is
// made again. A person can turn look-only back on.
func TestLookOnlyEndsAfterMove(t *testing.T) {
	ctx := context.Background()
	st, err := database.Open(t.TempDir(), database.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	var forgot []int64
	s := &Service{ConfigDir: t.TempDir(), Store: st, ForgetDownloader: func(id int64) { forgot = append(forgot, id) }}
	d := domain.Downloader{Name: "qbit", Adapter: "qbittorrent", Protocol: "torrent", URL: "http://qbit", Category: "radarr",
		Priority: 1, PathMap: []domain.PathMap{}, AfterImport: "remove", State: "ok", SeedGoal: domain.SeedGoal{DeleteFiles: true}, Tags: []string{}}
	var id int64
	if err := st.Write(ctx, func(tx *sql.Tx) (err error) { id, err = database.Insert(tx, "downloaders", &d, domain.System); return }); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.ConfigDir, clearDoneFile), []byte(fmt.Sprintf(`{"%d":{"after_import":"leave","delete_files":false}}`, id)), 0o600); err != nil {
		t.Fatal(err)
	}
	want := func(when string, writable bool, after string, times int) {
		t.Helper()
		var d domain.Downloader
		if err := database.Get(ctx, st.Read(), "downloaders", id, &d); err != nil {
			t.Fatal(err)
		}
		if d.Writable != writable || d.AfterImport != after || len(forgot) != times {
			t.Fatalf("%s: writable %v, %q, connection made again %d times", when, d.Writable, d.AfterImport, len(forgot))
		}
	}
	_ = s.chargeSet(func(c *chargeState) { c.Apps["radarr"] = chargeEntry{By: "Ben"} })
	s.clearDoneFollow(ctx)
	want("moved", true, "remove", 1)

	if err := st.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec("UPDATE downloaders SET writable = 0 WHERE id = ?", id)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	s.clearDoneFollow(ctx)
	want("look-only again by a person", false, "remove", 1)

	_ = s.chargeSet(func(c *chargeState) { delete(c.Apps, "radarr") })
	s.clearDoneFollow(ctx)
	want("put back", false, "leave", 2)
}
