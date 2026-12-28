package issues

import (
	"strings"
	"testing"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/jobs"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/outbound"
)

func clock(t *time.Time) func() time.Time { return func() time.Time { return *t } }

func TestRepeatedLogLineIsOneIssue(t *testing.T) {
	now := time.Date(2026, 12, 17, 15, 0, 0, 0, time.UTC)
	s := &Service{Now: clock(&now), Version: "1"}
	for i := range 180 {
		s.Log("warning", "2026/12/17 12:13:"+itoa(int64(10+i%40))+" supervisor: schedules pass failed: context deadline exceeded")
	}
	s.Log("warning", "something else once")
	a := s.List()
	if a.Open != 1 || len(a.Issues) != 1 {
		t.Fatalf("want one open issue, got %+v", a)
	}
	is := a.Issues[0]
	if is.Title != "Angler's schedule pass keeps timing out" || is.Count != 180 || is.Group != "harbor" {
		t.Fatalf("card: %+v", is)
	}
	if is.Hours[23] != 180 {
		t.Fatalf("strip: %v", is.Hours)
	}
}

func TestRefusingSiteAndGroupedSearchSites(t *testing.T) {
	now := time.Date(2026, 12, 17, 15, 0, 0, 0, time.UTC)
	s := &Service{Now: clock(&now), Version: "1"}
	for range 12 {
		s.Site(outbound.HarborResult{Kind: "subtitle_site", Name: "OpenSubtitles", Outcome: outbound.TerminalFailure, Status: 403})
		s.Site(outbound.HarborResult{Kind: "subtitle_site", Name: "Podnapisi", Outcome: outbound.Success})
		// A plain "not found" from an info source is a working answer.
		s.Site(outbound.HarborResult{Kind: "metadata_tmdb", Name: "TMDB", Outcome: outbound.TerminalFailure, Status: 404})
		for _, n := range []string{"A", "B", "C"} {
			s.Site(outbound.HarborResult{Kind: "source", Name: n, Outcome: outbound.TransientFailure})
		}
	}
	s.Rested = func() []string { return []string{"D (old)", "E (old)"} }
	a := s.List()
	var titles []string
	for _, is := range a.Issues {
		titles = append(titles, is.Title)
	}
	got := strings.Join(titles, " | ")
	if !strings.Contains(got, "OpenSubtitles refuses Angler (403)") || !strings.Contains(got, "5 search sites Angler can't reach") || strings.Contains(got, "TMDB") || strings.Contains(got, "Podnapisi") {
		t.Fatalf("titles: %s", got)
	}
	st := s.StatsFor("24h")
	if st.SitesAll != 6 || st.SitesOK != 2 {
		t.Fatalf("sites %d of %d", st.SitesOK, st.SitesAll)
	}
}

func TestPageLoopIsRedAndStopsAfterUpdate(t *testing.T) {
	now := time.Date(2026, 12, 17, 16, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	s := &Service{Now: clock(&now), Version: "1", Dir: dir}
	if !s.Page(PageReport{Page: "/explore", Name: "Explore", Opens: 1, LoadMS: 2900, Asks: 1840, Freezes: 1, FreezeMS: 6100, LoopRoute: "/harbor/finish", LoopCount: 1840, Browser: "Firefox 134"}) {
		t.Fatal("report refused")
	}
	if s.Page(PageReport{Page: "javascript:alert(1)"}) {
		t.Fatal("bad page taken")
	}
	is := s.List().Issues[0]
	if is.Level != "red" || is.State != "open" || !strings.Contains(is.Text, "1,840 times") {
		t.Fatalf("card: %+v", is)
	}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	// Two days later on a new version, read back from the file: fixed in update.
	later := now.Add(48 * time.Hour)
	s2 := &Service{Now: clock(&later), Version: "2", Dir: dir}
	is = s2.List().Issues[0]
	if is.State != "fixed" || is.Level != "green" {
		t.Fatalf("after update: %+v", is)
	}
	if s2.List().Open != 0 {
		t.Fatal("still counted open")
	}
}

func TestHideAndJobs(t *testing.T) {
	now := time.Date(2026, 12, 17, 16, 0, 0, 0, time.UTC)
	s := &Service{Now: clock(&now), JobLabel: func(k string) string { return "Feed check" }}
	for range 3 {
		s.Job(jobs.HarborJob{Kind: "feed_check", Took: 2 * time.Second, Error: "boom"})
		s.Job(jobs.HarborJob{Kind: "feed_check", Took: 30 * time.Second, Check: true, Limit: 20 * time.Second})
	}
	a := s.List()
	if a.Open != 2 {
		t.Fatalf("open %d: %+v", a.Open, a.Issues)
	}
	s.Hide(a.Issues[0].Key, 7)
	if s.List().Open != 1 || len(s.HomeLines()) != 1 {
		t.Fatal("hide did not take")
	}
	st := s.StatsFor("7d")
	if len(st.Jobs) != 1 || st.Jobs[0].Failed != 3 || len(st.Checks) != 1 || st.Checks[0].Over != 3 {
		t.Fatalf("stats: %+v", st)
	}
}

func TestLogKeyGroupsNumbers(t *testing.T) {
	a := logKey(`jobs: schedule feed_check: its check took 54s (limit 20s), job #12345 "Movie A"`)
	b := logKey(`jobs: schedule feed_check: its check took 21s (limit 20s), job #99 "Other"`)
	if a != b {
		t.Fatalf("%q != %q", a, b)
	}
}

func TestARestedSearchSiteIsOneCardAndNotOnHome(t *testing.T) {
	now := time.Date(2026, 12, 27, 15, 0, 0, 0, time.UTC)
	s := &Service{Now: clock(&now), Version: "1"}
	for range 6 {
		s.Site(outbound.HarborResult{Kind: "source", Name: "1337x (Prowlarr)", Outcome: outbound.TransientFailure})
	}
	for range 20 {
		s.Log("error", `sources: TorrentDownload (Prowlarr): search failed (rate_limited): "the Source asked us to slow down"`)
	}
	if n := len(s.HomeLines()); n != 1 {
		t.Fatalf("a failing site that is not rested has its own line, got %d", n)
	}
	s.Rested = func() []string { return []string{"1337x (Prowlarr)", "RuTracker.org (Prowlarr)"} }
	a := s.List()
	if len(a.Issues) != 1 || a.Issues[0].Key != "sites|rested" || a.Issues[0].Hours[23] != 6 {
		t.Fatalf("want one card with the site's failures on it, got %+v", a.Issues)
	}
	if got := s.HomeLines(); len(got) != 0 {
		t.Fatalf("the health check already says it on Home, got %+v", got)
	}
}
