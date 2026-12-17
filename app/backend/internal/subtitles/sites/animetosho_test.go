package sites

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ulikunitz/xz"
)

func atServer(t *testing.T, sub []byte) (*httptest.Server, *[]string) {
	t.Helper()
	var asked []string
	var z bytes.Buffer
	w, err := xz.NewWriter(&z)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write(sub)
	_ = w.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.RawQuery)
		switch {
		case r.URL.Path == "/json" && r.URL.Query().Get("show") == "torrent" && r.URL.Query().Get("id") == "11":
			_, _ = rw.Write([]byte(`{"files":[{"filename":"[Group] Sea Show - 07 (1080p).mkv","attachments":[
				{"id":4660,"type":"subtitle","info":{"lang":"eng","name":"English"}},
				{"id":4661,"type":"subtitle","info":{"lang":"eng","name":"Signs & Songs","forced":1}},
				{"id":4662,"type":"subtitle","info":{"lang":"spa","name":"Español"}},
				{"id":4663,"type":"font","info":{}}]}]}`))
		case r.URL.Path == "/json" && strings.Contains(r.URL.Query().Get("q"), "Group"):
			_, _ = rw.Write([]byte(`[{"id":11,"title":"[Group] Sea Show - 07 (1080p)"}]`))
		case r.URL.Path == "/json":
			_, _ = rw.Write([]byte(`[{"id":12,"title":"[Other] Sea Show - 08 (720p)"},{"id":11,"title":"[Group] Sea Show - 07 (1080p)"}]`))
		case r.URL.Path == "/storage/attach/00001234/4660.xz":
			_, _ = rw.Write(z.Bytes())
		default:
			http.NotFound(rw, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &asked
}

func TestAnimeToshoFindsSubtitlesInsideTheRelease(t *testing.T) {
	text := []byte("1\n00:00:01,000 --> 00:00:02,000\nmade up\n")
	srv, _ := atServer(t, text)
	s, err := New("animetosho", cfg(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	got, err := s.Search(ctx, Query{Kind: "episode", Anime: true, Title: "Sea Show", Season: 1, Episode: 7,
		ReleaseName: "[Group] Sea Show - 07 (1080p)", Languages: []string{"en"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Key != "4660" || got[0].Forced || !got[1].Forced || got[0].Language != "en" {
		t.Fatalf("got %+v", got)
	}
	if len(got[0].ReleaseNames) == 0 || got[0].ReleaseNames[0] != "[Group] Sea Show - 07 (1080p)" {
		t.Fatalf("release names %v", got[0].ReleaseNames)
	}
	b, err := s.Download(ctx, got[0])
	if err != nil || !bytes.Equal(b, text) {
		t.Fatalf("download %q %v", b, err)
	}
}

func TestAnimeToshoFallsBackToEpisodeAndSkipsOtherEpisodes(t *testing.T) {
	srv, asked := atServer(t, nil)
	s, _ := New("animetosho", cfg(srv.URL))
	got, err := s.Search(context.Background(), Query{Kind: "episode", Anime: true, Title: "Sea Show", Season: 1, Episode: 7,
		ReleaseName: "Sea.Show.S01E07.1080p.WEB", Languages: []string{"en"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %+v", got)
	}
	for _, q := range *asked {
		if strings.Contains(q, "id=12") {
			t.Fatal("opened episode 8's release")
		}
	}
}

func TestAnimeToshoAsksOnlyForAnime(t *testing.T) {
	srv, asked := atServer(t, nil)
	s, _ := New("animetosho", cfg(srv.URL))
	got, err := s.Search(context.Background(), Query{Kind: "episode", Title: "Sea Show", Episode: 7, Languages: []string{"en"}})
	if err != nil || len(got) != 0 || len(*asked) != 0 {
		t.Fatalf("got %v %v asked %v", got, err, *asked)
	}
}

func TestAnimeToshoEpisodeMatch(t *testing.T) {
	for title, want := range map[string]bool{
		"[G] Show - 07 (1080p)": true, "[G] Show - 07v2": true, "Show S01E07 1080p": true, "Show EP07": true,
		"[G] Show - 17 (1080p)": false, "[G] Show - 70": false, "[G] Show 1080p": false,
	} {
		if atEpisode(title, 7) != want {
			t.Errorf("%q: want %v", title, want)
		}
	}
}

func TestAnimeToshoSeasonMatch(t *testing.T) {
	for title, want := range map[string]bool{
		"[G] Show S2 - 07": true, "[G] Show Season 2 - 07": true, "[G] Show 2nd Season - 07": true, "Show S02E07": true,
		"[G] Show - 07": false, "[G] Show S3 - 07": false,
	} {
		if atSeason(title, 2) != want {
			t.Errorf("%q: want %v", title, want)
		}
	}
	if !atSeason("[G] Show - 07", 1) {
		t.Error("season 1 needs no mark")
	}
}
