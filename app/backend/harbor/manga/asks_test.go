package manga

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeSearch map[string][]Hit

func (f fakeSearch) Search(_ context.Context, q string, _ SiteRules) (SearchResult, error) {
	return SearchResult{Hits: f[q]}, nil
}

func TestHandleAsks(t *testing.T) {
	dir := t.TempDir()
	s := &Service{Lib: Librarian{Library: dir}, Engine: "http://engine"}
	asks := []Ask{
		{ID: "a1", AniList: 1, Title: "Frieren: Beyond Journey's End", Titles: []string{"Sousou no Frieren"}},
		{ID: "a2", AniList: 2, Title: "Nowhere Manga"},
	}
	b, _ := json.Marshal(asks)
	_ = os.MkdirAll(filepath.Join(dir, ".harbor"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, ".harbor", "asks.json"), b, 0o644)
	eng := fakeSearch{
		"Frieren: Beyond Journey's End": {{Title: "Frieren", On: []Found{{ID: 9, Title: "Frieren", Site: "X"}}}},
		"Sousou no Frieren": {
			{Title: "Sousou no Frieren", On: []Found{{ID: 1, Title: "Sousou no Frieren", Site: "Fan"}}},
			{Title: "Sousou no Frieren", Official: true, On: []Found{{ID: 2, Title: "Sousou no Frieren", Site: "Official"}}},
		},
	}
	var gotTitle string
	var gotOn []Found
	get := func(_ context.Context, title string, on []Found) GetResult {
		gotTitle, gotOn = title, on
		return GetResult{Title: title, Queued: 5, Total: 5}
	}
	s.handleAsks(context.Background(), eng, get)
	done := s.Lib.loadAsksDone()
	if d := done["a1"]; d.State != "got" || d.Site != "Official" || d.Queued != 5 {
		t.Fatalf("a1 = %+v", d)
	}
	if gotTitle != "Frieren: Beyond Journey's End" || len(gotOn) != 1 || gotOn[0].ID != 2 {
		t.Fatalf("get(%q, %+v)", gotTitle, gotOn)
	}
	if d := done["a2"]; d.State != "notfound" {
		t.Fatalf("a2 = %+v", d)
	}
	// A second round does nothing new
	gotTitle = ""
	s.handleAsks(context.Background(), eng, get)
	if gotTitle != "" {
		t.Fatal("asked twice")
	}
}

// searchFunc answers a search with whatever the test says.
type searchFunc func(q string) (SearchResult, error)

func (f searchFunc) Search(_ context.Context, q string, _ SiteRules) (SearchResult, error) {
	return f(q)
}

// "Not found" is final, so it is only said once the sites really answered.
func TestAskIsHonest(t *testing.T) {
	a := Ask{ID: "a", Title: "Kagurabachi"}
	hit := func(site string) Hit {
		return Hit{Key: TitleKey("Kagurabachi"), Title: "Kagurabachi", On: []Found{{ID: 1, Title: "Kagurabachi", Site: site}}}
	}
	none := func(context.Context, string, []Found) GetResult { return GetResult{} }
	try := func(tried int, eng searchFunc, get func(context.Context, string, []Found) GetResult) AskDone {
		return tryAsk(context.Background(), eng, get, a, tried, SiteRules{}, nil)
	}
	down := func(string) (SearchResult, error) {
		return SearchResult{Sites: 2, Failed: []string{"A", "B"}}, nil
	}
	if d := try(9, down, none); d.State != "trouble" || d.Tries >= askTries || !notYet(d.Next) {
		t.Errorf("every site silent: %+v", d)
	}
	if d := try(9, func(string) (SearchResult, error) { return SearchResult{}, errors.New("engine down") }, none); d.State != "trouble" || d.Tries >= askTries {
		t.Errorf("engine silent: %+v", d)
	}
	some := func(string) (SearchResult, error) { return SearchResult{Sites: 2, Failed: []string{"B"}}, nil }
	if d := try(0, some, none); d.State != "trouble" || !strings.Contains(d.Note, "B didn't answer") {
		t.Errorf("one site silent: %+v", d)
	}
	if d := try(2, some, none); d.State != "notfound" || !strings.Contains(d.Note, "B never answered") {
		t.Errorf("one site silent for good: %+v", d)
	}
	both := func(string) (SearchResult, error) {
		return SearchResult{Sites: 2, Hits: []Hit{hit("A"), hit("B")}}, nil
	}
	onlyB := func(_ context.Context, _ string, on []Found) GetResult {
		if on[0].Site == "B" {
			return GetResult{Queued: 4, Total: 4}
		}
		return GetResult{}
	}
	if d := try(0, both, onlyB); d.State != "got" || d.Site != "B" || d.Queued != 4 {
		t.Errorf("no chapters on A, four on B: %+v", d)
	}
	if d := try(5, both, none); d.State != "trouble" || d.Why != "empty" || d.Tries >= askTries || !strings.Contains(d.Note, "no chapters are out there yet") {
		t.Errorf("no chapters anywhere: %+v", d)
	}
}

// An ask that waits for its next try is left alone until then.
func TestAskWaitsForItsNextTry(t *testing.T) {
	dir := t.TempDir()
	s := &Service{Lib: Librarian{Library: dir}, Engine: "http://engine"}
	_ = os.MkdirAll(filepath.Join(dir, ".harbor"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, ".harbor", "asks.json"), []byte(`[{"id":"a","title":"Kagurabachi"}]`), 0o644)
	n := 0
	eng := searchFunc(func(string) (SearchResult, error) {
		n++
		return SearchResult{Sites: 1, Failed: []string{"A"}}, nil
	})
	s.handleAsks(context.Background(), eng, nil)
	s.handleAsks(context.Background(), eng, nil)
	if n != 1 {
		t.Fatalf("searched %d times, want once until the hour is over", n)
	}
}
