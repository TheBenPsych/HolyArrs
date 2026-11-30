package sources

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHarborFlareSolverr(t *testing.T) {
	t.Setenv(FlareEnv, "")
	if harborFlareSolverr() != nil {
		t.Fatal("no address set: no FlareSolverr")
	}
	t.Setenv(FlareEnv, "http://192.168.1.105:8191")
	u := harborFlareSolverr()
	if u == nil || u.Host != "192.168.1.105:8191" {
		t.Fatalf("Tower's FlareSolverr: got %v", u)
	}
	t.Setenv(FlareEnv, "not a url")
	if harborFlareSolverr() != nil {
		t.Fatal("a bad address is ignored")
	}
}

func TestHarborBotCheckFallback(t *testing.T) {
	t.Setenv(FlareEnv, "")
	if HarborBotCheck(nil)() != nil {
		t.Fatal("no plugin and no FlareSolverr: no solver")
	}
	plugin := &BotCheckSolver{Pin: "plugin:x"}
	t.Setenv(FlareEnv, "http://192.168.1.105:8191")
	if got := HarborBotCheck(func() *BotCheckSolver { return plugin })(); got != plugin {
		t.Fatal("a plugin's solver wins over Tower's FlareSolverr")
	}
	got := HarborBotCheck(func() *BotCheckSolver { return nil })()
	if got == nil || got.Pin != BotCheckPin(harborFlareID, []string{"192.168.1.105:8191"}) {
		t.Fatalf("no plugin: Tower's FlareSolverr serves, got %+v", got)
	}
}

func TestHarborFlareSolve(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in harborFlareAsk
		if r.URL.Path != "/v1" || json.NewDecoder(r.Body).Decode(&in) != nil || in.Cmd != "request.get" || in.URL != "https://site.example/feed" {
			http.Error(w, "bad ask", http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"status":"ok","solution":{"url":"https://site.example/feed","status":200,"response":"<rss/>","cookies":[{"name":"cf_clearance","value":"abc"}],"userAgent":"UA"}}`))
	}))
	defer srv.Close()
	t.Setenv(FlareEnv, srv.URL)
	s := HarborBotCheck(nil)()
	if s == nil {
		t.Fatal("no solver")
	}
	a, err := s.Solve(context.Background(), BotCheckAsk{URL: "https://site.example/feed"})
	if err != nil || a.Status != 200 || a.Body != "<rss/>" || a.UserAgent != "UA" || len(a.Cookies) != 1 || a.Cookies[0].Value != "abc" {
		t.Fatalf("solve: %+v %v", a, err)
	}
}
