package migrate

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
)

// Every request comes over, however long Seerr's list is.
func TestHarborLongRequests(t *testing.T) {
	s := &Snapshot{Kind: Seerr, Users: []User{{SourceID: 1, Name: "ben", Owner: true, Admin: true}}}
	for i := 1; i <= MaxPlanOthers+50; i++ {
		s.Requests = append(s.Requests, Request{SourceID: int64(i), Kind: "movie", IDs: map[string]string{"tmdb": fmt.Sprint(i)}, State: "pending", By: 1, ByName: "ben"})
	}
	p := BuildPlan([]Input{{1, s}}, Choices{})
	if n := len(p.Group(GroupRequests).Items); n != MaxPlanOthers+50 {
		t.Fatalf("%d requests planned", n)
	}
}

// Seerr names Harbor as its Radarr once Radarr has moved. That is not an
// old app to read.
func TestHarborSelfNotRead(t *testing.T) {
	st, err := database.Open(t.TempDir(), database.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	self := fakeAPI(t, "X-Api-Key", "k", map[string]any{
		"/api/v3/system/status": map[string]any{"appName": "Radarr", "version": "1.4.16", "packageAuthor": "HolyArrs"}})
	su := seerrWithArrs(t, "seerr", []any{}, []any{arrEntry(self.URL, "k")})
	h := &Handlers{Store: st}
	linked, unread, _ := h.readSeerrArrs(httptest.NewRequest("POST", "/", nil), Source{Kind: Seerr, URL: su, Key: "seerr", AllowLocal: true}, 0, nil)
	if len(linked) != 0 || len(unread) != 0 {
		t.Fatalf("linked %+v unread %+v", linked, unread)
	}
	ru, rk := radarrAPIKeyed(t, "real", nil)
	if harborSelf(context.Background(), Source{Kind: Radarr, URL: ru, Key: rk, AllowLocal: true}) {
		t.Fatal("a real Radarr taken for Harbor")
	}
}
