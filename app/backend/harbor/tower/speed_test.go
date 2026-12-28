package tower

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestOneFailedInternetCheckIsOnlyABlip(t *testing.T) {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	title := func(failed ...string) string {
		dir := t.TempDir()
		var l speedLog
		for i, f := range failed {
			l.Checks = append(l.Checks, SpeedCheck{T: now.Add(time.Duration(i-len(failed)) * 4 * time.Hour).Unix(), Down: 500, Up: 200, Failed: f})
		}
		b, _ := json.Marshal(l)
		if err := os.WriteFile(filepath.Join(dir, speedFile), b, 0o600); err != nil {
			t.Fatal(err)
		}
		got, _ := (&Service{ConfigDir: dir, Now: func() time.Time { return now }}).SlowInternet()
		return got
	}
	if got := title("", "no upload"); got != "" {
		t.Fatalf("one failure should say nothing, got %q", got)
	}
	if got := title("no upload", "no upload"); got == "" {
		t.Fatal("two failures in a row should be told")
	}
}
