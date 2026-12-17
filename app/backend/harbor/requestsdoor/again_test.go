package requestsdoor

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// Try again starts a real search, and an edit adds the new seasons.
func TestDoorRetryAndEdit(t *testing.T) {
	var calls []string
	var sent map[string]any
	askJSON := `{"id":9,"kind":"show","tmdb_id":"55","seasons":[1],"state":"approved","title_id":40,"asked_by":{"id":2,"name":"sam"},"asked_at":"2026-12-02T00:00:00Z"}`
	d := testDoor(t, func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.Path)
		switch {
		case r.Method == "GET" && r.URL.Path == "/api/v1/asks/9":
			_, _ = w.Write([]byte(askJSON))
		case r.Method == "POST" && r.URL.Path == "/api/v1/titles/40/search":
			w.WriteHeader(202)
		case r.Method == "POST" && r.URL.Path == "/api/v1/asks":
			_ = json.NewDecoder(r.Body).Decode(&sent)
			w.WriteHeader(200)
			_, _ = w.Write([]byte(`{"ask":` + askJSON + `}`))
		default:
			w.WriteHeader(409)
		}
	})
	if w := doorCall(d, "POST", "/request/9/retry", "", ""); w.Code != 200 || !strings.Contains(strings.Join(calls, ","), "POST /api/v1/titles/40/search") {
		t.Fatalf("retry: %d %s calls=%v", w.Code, w.Body, calls)
	}
	// A member can't.
	if w := doorCall(d, "POST", "/request/9/retry", "2", ""); w.Code != 403 {
		t.Fatalf("member retry: %d", w.Code)
	}
	// An edit that adds season 2 asks for season 2 only.
	if w := doorCall(d, "PUT", "/request/9", "", `{"mediaType":"tv","seasons":[1,2]}`); w.Code != 200 {
		t.Fatalf("edit: %d %s", w.Code, w.Body)
	}
	if got, _ := json.Marshal(sent["seasons"]); string(got) != "[2]" || sent["id"] != "tmdb:55" {
		t.Fatalf("edit sent %v", sent)
	}
	// An edit that adds nothing asks for nothing.
	sent = nil
	if w := doorCall(d, "PUT", "/request/9", "", `{"mediaType":"tv","seasons":[1]}`); w.Code != 200 || sent != nil {
		t.Fatalf("same edit: %d sent=%v", w.Code, sent)
	}
}

func TestDoorRatings(t *testing.T) {
	d := testDoor(t, func(w http.ResponseWriter, r *http.Request) {})
	if w := doorCall(d, "GET", "/movie/5/ratingscombined", "", ""); w.Code != 404 {
		t.Fatalf("no reader: %d", w.Code)
	}
	tm := d.TMDB
	d.TMDB = func(ctx context.Context, path string, q url.Values) ([]byte, error) {
		if strings.HasSuffix(path, "/external_ids") {
			return []byte(`{"imdb_id":"tt0133093"}`), nil
		}
		return tm(ctx, path, q)
	}
	imdb, rt := 8.7, 83
	d.Scores = func(_ context.Context, id string) (Scores, bool) {
		return Scores{IMDb: &imdb, RottenTomatoes: &rt}, id == "tt0133093"
	}
	w := doorCall(d, "GET", "/movie/5/ratingscombined", "", "")
	var out map[string]map[string]any
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil || out["rt"]["criticsScore"] != 83.0 || out["imdb"]["criticsScore"] != 8.7 {
		t.Fatalf("combined: %d %s", w.Code, w.Body)
	}
	w = doorCall(d, "GET", "/tv/5/ratings", "", "")
	var one map[string]any
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &one) != nil || one["criticsScore"] != 83.0 || one["criticsRating"] != "Fresh" {
		t.Fatalf("ratings: %d %s", w.Code, w.Body)
	}
}

func TestSpecialsDontDecide(t *testing.T) {
	m := &mediaRow{titleID: 1, show: true, have: 10, miss: 0, specialMiss: 3}
	if m.status() != mediaAvailable {
		t.Fatalf("all real episodes here but status %d", m.status())
	}
	only := &mediaRow{titleID: 1, show: true, specialHave: 1, specialMiss: 1}
	if only.status() != mediaPartly {
		t.Fatalf("specials-only show: %d", only.status())
	}
}
