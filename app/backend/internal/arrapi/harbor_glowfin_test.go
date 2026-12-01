package arrapi

import (
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

func TestGroupsOfTerms(t *testing.T) {
	got := groupsOfTerms([]string{`/-FLUX\b/i`, `/-YTS\.MX\b/i`, `/-flux\b/i`, "cam", ""})
	if !slices.Equal(got, []string{"FLUX", "YTS.MX"}) {
		t.Fatalf("got %v", got)
	}
}

// Glowfin's skipped-groups profile becomes blocked groups in every set of
// Pick rules, and groups it drops come off again; hand-blocked ones stay.
func TestReleaseProfileBlocksGroups(t *testing.T) {
	r := newPinRig(t)
	r.movie("Group Movie", "811", 1)
	ctx := t.Context()
	if err := r.st.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec(`UPDATE pick_rules SET body = json_set(body, '$.blocked_groups', json('["HAND"]'))`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	h := Radarr(Deps{Store: r.st, Now: func() time.Time { return pinClock }})
	call := func(method, path, body string, want int) string {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, "/radarr/api/v3"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s: %d %s", method, path, rec.Code, rec.Body.String())
		}
		return rec.Body.String()
	}
	groups := func() [][]string {
		sets, err := database.Select[mediafiles.PickRules](ctx, r.st.Read(), "pick_rules", "")
		if err != nil || len(sets) == 0 {
			t.Fatalf("pick rules: %v %d", err, len(sets))
		}
		var out [][]string
		for _, s := range sets {
			out = append(out, s.Body.BlockedGroups)
		}
		return out
	}
	call("POST", "/releaseprofile", `{"name":"Glowfin: skipped groups","enabled":true,"ignored":["/-FLUX\\b/i","/-YTS\\.MX\\b/i"]}`, 201)
	for _, g := range groups() {
		if !slices.Equal(g, []string{"HAND", "FLUX", "YTS.MX"}) {
			t.Fatalf("after add: %v", g)
		}
	}
	var list []releaseProfile
	_ = json.Unmarshal([]byte(call("GET", "/releaseprofile", "", 200)), &list)
	if len(list) != 1 || list[0].ID != 1 || len(list[0].Ignored) != 2 {
		t.Fatalf("list: %+v", list)
	}
	call("PUT", "/releaseprofile/1", `{"id":1,"name":"Glowfin: skipped groups","enabled":true,"ignored":["/-FLUX\\b/i"]}`, 202)
	for _, g := range groups() {
		if !slices.Equal(g, []string{"HAND", "FLUX"}) {
			t.Fatalf("after drop: %v", g)
		}
	}
	call("DELETE", "/releaseprofile/1", "", 200)
	for _, g := range groups() {
		if !slices.Equal(g, []string{"HAND"}) {
			t.Fatalf("after delete: %v", g)
		}
	}
	if call("GET", "/releaseprofile", "", 200) != "[]\n" {
		t.Fatal("profile still listed")
	}
	call("GET", "/downloadclient", "", 200)
	call("GET", "/manualimport?downloadId=x", "", 200)
}
