package health

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fp(v float64) *float64 { return &v }
func sp(v string) *string   { return &v }

func TestHarborTowerAlertsWorstFirst(t *testing.T) {
	now := time.Date(2026, 11, 30, 20, 0, 0, 0, time.UTC)
	in := HarborTowerInput{
		Now:     now,
		Status:  &towerStatus{T: now.Unix(), Array: "STARTED", Errors: map[string]int{"disk": 12}},
		Reading: &towerReading{T: now.Unix() - 10, CT: fp(91), UPS: sp("ONBATT"), FF: 1},
		Checks:  []harborCheck{{Kind: "source", Subject: "1337x", State: Warning, Since: now.Add(-2 * time.Hour)}, {Kind: "downloader", Subject: "qBittorrent", State: Error}},
	}
	as := HarborTowerAlerts(in)
	if len(as) != 5 {
		t.Fatalf("want 5 alerts, got %d: %+v", len(as), as)
	}
	for i, a := range as {
		if a.Level == "amber" {
			for _, b := range as[i:] {
				if b.Level == "red" {
					t.Fatalf("red after amber: %+v", as)
				}
			}
			break
		}
	}
	if as[0].Kind != "power" {
		t.Fatalf("power cut should lead, got %+v", as[0])
	}
}

func TestHarborTowerAlertsAllFine(t *testing.T) {
	now := time.Now()
	in := HarborTowerInput{Now: now, Status: &towerStatus{T: now.Unix(), Array: "STARTED"}, Reading: &towerReading{T: now.Unix(), CT: fp(54), AT: fp(61), Mem: fp(64), UPS: sp("ONLINE")}}
	if as := HarborTowerAlerts(in); len(as) != 0 {
		t.Fatalf("want none, got %+v", as)
	}
	tl := harborTiles(in)
	if tl.Power == nil || *tl.Power != "mains" || tl.CPUTemp == nil || *tl.CPUTemp != 54 {
		t.Fatalf("tiles wrong: %+v", tl)
	}
}

func TestHarborTowerStaleReadings(t *testing.T) {
	now := time.Now()
	in := HarborTowerInput{Now: now, Status: &towerStatus{T: now.Add(-time.Hour).Unix(), Array: "STARTED"}, Reading: &towerReading{T: now.Add(-time.Hour).Unix(), CT: fp(99)}}
	as := HarborTowerAlerts(in)
	if len(as) != 1 || as[0].Key != "readings" {
		t.Fatalf("old readings should only say they stopped, got %+v", as)
	}
}

func TestPhoneDueQuietHours(t *testing.T) {
	told := map[string]phoneNote{}
	night := time.Date(2026, 11, 30, 23, 0, 0, 0, time.UTC)
	as := []HarborAlert{{Key: "power", Level: "red"}, {Key: "heat:cpu:amber", Level: "amber"}}
	due := phoneDue(as, night, told)
	if len(due) != 1 || due[0].Key != "power" {
		t.Fatalf("at night only red goes, got %+v", due)
	}
	if again := phoneDue(as, night.Add(time.Minute), told); len(again) != 0 {
		t.Fatalf("told once, got %+v", again)
	}
	morning := time.Date(2026, 12, 1, 9, 5, 0, 0, time.UTC)
	if due := phoneDue(as, morning, told); len(due) != 1 || due[0].Key != "heat:cpu:amber" {
		t.Fatalf("amber waits until 9 AM, got %+v", due)
	}
	// Fixed: forgotten, so it is told again if it comes back.
	phoneDue(nil, morning.Add(phoneCalm), told)
	if len(told) != 0 {
		t.Fatalf("fixed alerts should be forgotten: %v", told)
	}
}

// One message per problem: no repeat every 12 hours, none for a drive that
// hovers around its limit, and none because Harbor restarted for an update.
func TestPhoneDueDoesNotNag(t *testing.T) {
	dir := t.TempDir()
	told := readPhoneTold(dir)
	noon := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	red := []HarborAlert{{Key: "drive:3", Level: "red"}}
	amber := []HarborAlert{{Key: "heat:disk2", Level: "amber"}}
	both := append(append([]HarborAlert{}, red...), amber...)
	if due := phoneDue(both, noon, told); len(due) != 2 {
		t.Fatalf("both are new, got %+v", due)
	}
	savePhoneTold(dir, told)
	told = readPhoneTold(dir)
	phoneDue(red, noon.Add(time.Hour), told)
	if due := phoneDue(both, noon.Add(2*time.Hour), told); len(due) != 0 {
		t.Fatalf("back after an hour and a restart is not new, got %+v", due)
	}
	for h := 3; h < 48; h++ {
		due := phoneDue(both, noon.Add(time.Duration(h)*time.Hour), told)
		if want := h == 24; (len(due) == 1) != want || len(due) > 1 {
			t.Fatalf("hour %d: red once a day and amber not again, got %+v", h, due)
		}
	}
}

func TestReadTowerFiles(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	day := now.Format("2006-01-02")
	_ = os.WriteFile(filepath.Join(dir, "status.json"), []byte(`{"t":1,"boot":2,"array":"STARTED","errors":{"disk":0}}`), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "blackbox-"+day+".jsonl"), []byte("{\"t\":1,\"ct\":50}\n{\"t\":2,\"ct\":52,\"ups\":null}\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "boots.jsonl"), []byte("{\"boot\":5,\"clean\":1}\n"), 0o644)
	st, r, b := readTowerFiles(dir, now)
	if st == nil || st.Boot != 2 || r == nil || r.CT == nil || *r.CT != 52 || len(b) != 1 {
		t.Fatalf("read wrong: %+v %+v %+v", st, r, b)
	}
}

func TestQuietSearchSitesShareOneLine(t *testing.T) {
	now := time.Date(2026, 12, 27, 20, 0, 0, 0, time.UTC)
	since := now.Add(-24 * 24 * time.Hour)
	as := HarborTowerAlerts(HarborTowerInput{Now: now, Checks: []harborCheck{
		{Kind: "source", Subject: "RuTracker.org (Prowlarr)", State: Warning, Since: since},
		{Kind: "source", Subject: "1337x (Prowlarr)", State: Warning, Since: since},
	}})
	if len(as) != 1 || as[0].Title != "1337x and RuTracker.org have not answered for 24 days." {
		t.Fatalf("got %+v", as)
	}
}
