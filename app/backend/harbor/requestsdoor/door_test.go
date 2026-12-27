package requestsdoor

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/accounts"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

func TestCamel(t *testing.T) {
	var raw map[string]any
	_ = json.Unmarshal([]byte(`{"poster_path":"/a.jpg","spoken_languages":[{"english_name":"English","iso_639_1":"en"}],"external_ids":{"tvdb_id":5}}`), &raw)
	m := camel(raw).(map[string]any)
	if m["posterPath"] != "/a.jpg" {
		t.Fatalf("posterPath: %v", m)
	}
	sl := m["spokenLanguages"].([]any)[0].(map[string]any)
	if sl["englishName"] != "English" || sl["iso_639_1"] != "en" {
		t.Fatalf("spoken: %v", sl)
	}
	if m["externalIds"].(map[string]any)["tvdbId"] != 5.0 {
		t.Fatalf("tvdb: %v", m["externalIds"])
	}
	// The raw answer stays as TMDB wrote it.
	if _, ok := raw["spoken_languages"].([]any)[0].(map[string]any)["english_name"]; !ok {
		t.Fatal("camel changed the raw answer")
	}
}

func TestDetailsShape(t *testing.T) {
	b := []byte(`{"id":1,"title":"X","imdb_id":"tt1","videos":{"results":[{"key":"abc","site":"YouTube","type":"Trailer","name":"T"}]},
		"keywords":{"keywords":[{"id":9,"name":"anime"}]},"release_dates":{"results":[{"iso_3166_1":"US","release_dates":[{"type":3}]}]},
		"belongs_to_collection":{"id":7,"name":"C","poster_path":"/p"}}`)
	m, raw, ok := decodeBoth(b)
	if !ok {
		t.Fatal("decode")
	}
	d := details(m, raw, "movie")
	if d["mediaType"] != "movie" || d["externalIds"].(map[string]any)["imdbId"] != "tt1" {
		t.Fatalf("ids: %v", d)
	}
	if v := d["relatedVideos"].([]any)[0].(map[string]any); v["url"] != "https://www.youtube.com/watch?v=abc" {
		t.Fatalf("video: %v", v)
	}
	if kw := d["keywords"].([]any); len(kw) != 1 {
		t.Fatalf("keywords: %v", kw)
	}
	rel := d["releases"].(map[string]any)["results"].([]any)[0].(map[string]any)
	if _, ok := rel["release_dates"]; !ok {
		t.Fatalf("releases keep TMDB's names: %v", rel)
	}
	if d["collection"].(map[string]any)["posterPath"] != "/p" {
		t.Fatalf("collection: %v", d["collection"])
	}
}

func TestSeasonList(t *testing.T) {
	for in, want := range map[string]int{`"all"`: 0, `[1,2]`: 2, `[{"seasonNumber":3}]`: 1, ``: 0} {
		got, ok := seasonList(json.RawMessage(in))
		if !ok || len(got) != want {
			t.Fatalf("%s: %v %v", in, got, ok)
		}
	}
	if _, ok := seasonList(json.RawMessage(`"x"`)); ok {
		t.Fatal("a word isn't a season list")
	}
}

func TestPerms(t *testing.T) {
	if seerrPerms(accounts.DoorPerson{Role: webserver.RoleOwner}) != permAdmin {
		t.Fatal("Ben is admin")
	}
	if seerrPerms(accounts.DoorPerson{Role: webserver.RoleMember, Kid: true}) != 0 {
		t.Fatal("Kids can't ask")
	}
	if p := seerrPerms(accounts.DoorPerson{Role: webserver.RoleMember}); p&permRequest == 0 || p&permAutoApprove != 0 {
		t.Fatalf("members ask and wait for Ben: %d", p)
	}
}

func TestStates(t *testing.T) {
	id := int64(4)
	cases := []struct {
		a    ask
		want int
	}{
		{ask{State: "asked"}, reqPending},
		{ask{State: "approved", TitleID: &id}, reqApproved},
		{ask{State: "approved"}, reqFailed},
		{ask{State: "approved", Adding: true}, reqApproved},
		{ask{State: "turned_down"}, reqDeclined},
		{ask{State: "available"}, reqCompleted},
	}
	for _, c := range cases {
		if got := c.a.seerrStatus(); got != c.want {
			t.Fatalf("%+v: %d, want %d", c.a, got, c.want)
		}
	}
	if !keep(ask{State: "asked"}, "pending") || keep(ask{State: "asked"}, "approved") {
		t.Fatal("filters")
	}
}

// A door with a stand-in Harbor behind it.
func testDoor(t *testing.T, inner http.HandlerFunc) *Door {
	t.Helper()
	d := &Door{ConfigDir: t.TempDir(),
		TMDB: func(_ context.Context, path string, _ url.Values) ([]byte, error) {
			switch path {
			case "/search/multi":
				return []byte(`{"page":1,"total_pages":1,"total_results":2,"results":[{"id":1,"media_type":"movie","title":"A"},{"id":2,"media_type":"collection"}]}`), nil
			}
			return []byte(`{"genres":[{"id":1,"name":"Action"}]}`), nil
		},
		Inner: func() http.Handler { return inner },
		People: func(context.Context) ([]accounts.DoorPerson, error) {
			return []accounts.DoorPerson{{ID: 1, Name: "ben", Role: webserver.RoleOwner, Active: true, JellyfinID: "abc"}, {ID: 2, Name: "sam", Role: webserver.RoleMember, Active: true}}, nil
		},
		Caller: func(_ context.Context, id int64) (webserver.Caller, error) {
			if id == 0 || id == 1 {
				return webserver.Caller{UserID: 1, Name: "ben", Role: webserver.RoleOwner}, nil
			}
			return webserver.Caller{UserID: id, Name: "sam", Role: webserver.RoleMember, Perms: []webserver.Perm{webserver.PermAsk}}, nil
		},
	}
	return d
}

func doorCall(d *Door, method, path, user, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, Prefix+path, strings.NewReader(body))
	r.Header.Set("X-Api-Key", d.Key())
	if user != "" {
		r.Header.Set("X-Api-User", user)
	}
	w := httptest.NewRecorder()
	d.Gate(http.NotFoundHandler()).ServeHTTP(w, r)
	return w
}

func TestDoorKeyAndSearch(t *testing.T) {
	d := testDoor(t, func(w http.ResponseWriter, r *http.Request) {})
	r := httptest.NewRequest("GET", Prefix+"/search?query=a", nil)
	w := httptest.NewRecorder()
	d.Gate(http.NotFoundHandler()).ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatalf("no key: %d", w.Code)
	}
	w = doorCall(d, "GET", "/search?query=a", "", "")
	var out struct {
		Results []map[string]any `json:"results"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil || len(out.Results) != 1 || out.Results[0]["mediaType"] != "movie" {
		t.Fatalf("search: %d %s", w.Code, w.Body)
	}
	// Anything else passes by the door.
	w = httptest.NewRecorder()
	d.Gate(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(418) })).ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/asks", nil))
	if w.Code != 418 {
		t.Fatalf("pass on: %d", w.Code)
	}
}

// Explicit titles stay out of a search unless it asks for them, and then they
// still say what they are.
func TestDoorSearchExplicit(t *testing.T) {
	d := testDoor(t, func(w http.ResponseWriter, r *http.Request) {})
	var sent []string
	d.TMDB = func(_ context.Context, _ string, v url.Values) ([]byte, error) {
		sent = append(sent, v.Get("include_adult"))
		return []byte(`{"page":1,"total_pages":1,"total_results":1,"results":[{"id":1,"media_type":"movie","title":"A","adult":true}]}`), nil
	}
	doorCall(d, "GET", "/search?query=a", "", "")
	w := doorCall(d, "GET", "/search?query=a&includeAdult=true", "", "")
	if strings.Join(sent, ",") != "false,true" || !strings.Contains(w.Body.String(), `"adult":true`) {
		t.Fatalf("explicit: %v %s", sent, w.Body)
	}
}

func TestDoorAsksAsThePerson(t *testing.T) {
	var asker int64
	var sent map[string]any
	d := testDoor(t, func(w http.ResponseWriter, r *http.Request) {
		who, _ := webserver.From(r.Context())
		switch {
		case r.Method == "POST" && r.URL.Path == "/api/v1/asks":
			asker = who.UserID
			_ = json.NewDecoder(r.Body).Decode(&sent)
			w.WriteHeader(201)
			_, _ = w.Write([]byte(`{"ask":{"id":9,"kind":"show","tmdb_id":"55","seasons":[1],"state":"asked","asked_by":{"id":2,"name":"sam"},"asked_at":"2026-12-02T00:00:00Z"}}`))
		default:
			w.WriteHeader(404)
		}
	})
	w := doorCall(d, "POST", "/request", "2", `{"mediaType":"tv","mediaId":55,"seasons":[1]}`)
	if w.Code != 201 || asker != 2 || sent["id"] != "tmdb:55" || sent["kind"] != "show" {
		t.Fatalf("ask: %d %s asker=%d sent=%v", w.Code, w.Body, asker, sent)
	}
	var req map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &req)
	if req["status"] != 1.0 || req["requestedBy"].(map[string]any)["displayName"] != "sam" || req["type"] != "tv" {
		t.Fatalf("request: %v", req)
	}
	// A member can't ask for someone else.
	if w := doorCall(d, "POST", "/request", "2", `{"mediaType":"movie","mediaId":5,"userId":1}`); w.Code != 403 {
		t.Fatalf("ask for other: %d", w.Code)
	}
	// Ben can: the ask is theirs.
	if w := doorCall(d, "POST", "/request", "", `{"mediaType":"movie","mediaId":5,"userId":2}`); asker != 2 || w.Code != 201 {
		t.Fatalf("Ben asks for sam: %d asker=%d", w.Code, asker)
	}
}

func TestDoorUsers(t *testing.T) {
	d := testDoor(t, nil)
	w := doorCall(d, "GET", "/user?take=1000", "", "")
	var out struct {
		Results []map[string]any `json:"results"`
	}
	if json.Unmarshal(w.Body.Bytes(), &out) != nil || len(out.Results) != 2 || out.Results[0]["jellyfinUserId"] != "abc" || out.Results[0]["permissions"] != 2.0 {
		t.Fatalf("users: %s", w.Body)
	}
}
