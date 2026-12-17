package arrapi

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Glowfin's shifted-numbers fixer: the list answers (empty for a download
// Harbor doesn't know) and the ManualImport command is a known command.
func TestManualImportAnswers(t *testing.T) {
	r := newPinRig(t)
	h := Sonarr(Deps{Store: r.st, Now: func() time.Time { return pinClock }})
	call := func(method, path, body string) (int, string) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, "/sonarr/api/v3"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	if code, body := call("GET", "/manualimport?downloadId=ABC&seriesId=1", ""); code != 200 || strings.TrimSpace(body) != "[]" {
		t.Fatalf("list: %d %s", code, body)
	}
	if code, body := call("POST", "/command", `{"name":"ManualImport","files":[],"importMode":"auto"}`); code != 201 {
		t.Fatalf("ManualImport must be a known command: %d %s", code, body)
	}
	if code, _ := call("POST", "/command", `{"name":"ManualImport","files":[{"path":"/nowhere/x.mkv","seriesId":1,"episodeIds":[999999]}]}`); code != 201 {
		t.Fatalf("a file with no episode here is skipped, not an error: %d", code)
	}
}
