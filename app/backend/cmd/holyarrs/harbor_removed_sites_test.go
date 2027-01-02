package main

import (
	"context"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/sources"
)

// A search site a person removes stays away when Prowlarr syncs again, for
// every app it signs in as, and the two Ben had removed go once more.
func TestHarborRemovedSitesStayAway(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newOldAppFix(t)
	f.turnOn()
	feed := newProwlarrFeed(t)
	push := func(side, key, name, path string) int64 {
		t.Helper()
		p := "/" + side + "/api/v3/"
		tmpl := arrList(t, "schema", f.arrOK(key, "GET", p+"indexer/schema", "", 200), 2)[1]
		got := f.arrOK(key, "POST", p+"indexer", jsonOf(fillIndexer(t, tmpl, name, feed.URL+path, nil)), 201).(map[string]any)
		if got["name"] != name {
			t.Fatalf("%s heard %v for %s", side, got["name"], name)
		}
		return num(got["id"])
	}
	names := func() (out []string) {
		t.Helper()
		rows, err := f.s.Read().Query("SELECT name FROM sources ORDER BY id")
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		for rows.Next() {
			var n string
			if err := rows.Scan(&n); err != nil {
				t.Fatal(err)
			}
			out = append(out, n)
		}
		return out
	}
	want := func(when string, n int) {
		t.Helper()
		if got := names(); len(got) != n {
			t.Fatalf("%s: %v, want %d", when, got, n)
		}
	}

	push("sonarr", f.sonarrKey, "1337x (Prowlarr)", "/1/")
	lab := push("sonarr", f.sonarrKey, "Lab Tracker (Prowlarr)", "/2/")
	push("sonarr", f.sonarrKey, "Nyaa.si (Prowlarr)", "/3/")
	want("first sync", 3)
	for range 2 {
		if err := sources.HarborDropRemoved(ctx, f.s); err != nil {
			t.Fatal(err)
		}
		want("after a start", 2)
	}
	if st, b := f.session("DELETE", "/api/v1/sources/"+arrItoa(lab), ""); st != 204 {
		t.Fatalf("remove: %d %s", st, b)
	}
	id := push("sonarr", f.sonarrKey, "Lab Tracker (Prowlarr)", "/2/")
	push("radarr", f.radarrKey, "Lab Tracker (Prowlarr)", "/2/")
	push("radarr", f.radarrKey, "1337x (Prowlarr)", "/1/")
	want("the next sync", 1)
	// Prowlarr asks for the one it was told about: it is not there, so it sends it again.
	f.arrOK(f.sonarrKey, "GET", "/sonarr/api/v3/indexer/"+arrItoa(id), "", 404)
}
