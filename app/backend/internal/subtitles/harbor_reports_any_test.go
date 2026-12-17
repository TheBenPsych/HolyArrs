package subtitles

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/subtitles/sites/fakesite"
	"github.com/HolyArrs/holyarrs/app/backend/internal/subtitles/subtext"
)

// A "wrong words" report on a subtitle another app saved replaces it with the
// best one a search finds; the old file is held aside, not deleted.
func TestReport_WrongWordsReplacesAnotherAppsSubtitle(t *testing.T) {
	f := newFix(t)
	site := &fakesite.Site{Subs: []fakesite.Sub{
		{ID: "good", Kind: "movie", Language: "en", Title: "The Lantern", Year: 2010, Release: "The.Lantern.2010.1080p.BluRay.x264-GRP", Format: "srt", Text: fakesite.Cue("the right words", 1000)},
	}}
	s, q := svc(t, f, site)
	ctx := context.Background()
	wishAll(t, f, Want{Language: "en"})
	other := "The Lantern (2010)/The Lantern (2010) 1080p BluRay.en.srt"
	if err := os.WriteFile(f.abs(other), []byte(fakesite.Cue("wrong words", 0)), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Search(ctx, f.movieFile, SearchOptions{}, domain.System); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(f.abs(other)); !strings.Contains(string(b), "wrong words") {
		t.Fatal("a plain search changed the other app's file")
	}
	fc, err := s.load(ctx, f.movieFile)
	if err != nil {
		t.Fatal(err)
	}
	*q = nil
	words := s.actOnReport(ctx, fc, "en", "wrong")
	if !strings.Contains(words, "different one") || len(*q) != 1 || (*q)[0].kind != KindSearch || (*q)[0].params["replace_language"] != "en" {
		t.Fatalf("%q %+v", words, *q)
	}
	id, _ := (*q)[0].params["replace_id"].(int64)
	if id == 0 {
		t.Fatalf("no replace id: %+v", (*q)[0].params)
	}
	res, err := s.Search(ctx, f.movieFile, SearchOptions{ReplaceLanguage: "en", ReplaceID: id}, domain.System)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Outcomes) != 1 || res.Outcomes[0].Result != "upgraded" {
		t.Fatalf("%+v", res.Outcomes)
	}
	if b, _ := os.ReadFile(f.abs(other)); !strings.Contains(string(b), "the right words") {
		t.Fatalf("not replaced: %s", b)
	}
}

// An "out of step" report on another app's subtitle asks for a timing fix
// that may change it; with no ffmpeg it falls back to a search.
func TestReport_OutOfStepOnAnotherAppsSubtitle(t *testing.T) {
	f := newFix(t)
	s, q := svc(t, f, &fakesite.Site{})
	ctx := context.Background()
	wishAll(t, f, Want{Language: "en"})
	other := "The Lantern (2010)/The Lantern (2010) 1080p BluRay.en.srt"
	if err := os.WriteFile(f.abs(other), []byte(fakesite.Cue("late", 0)), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Search(ctx, f.movieFile, SearchOptions{}, domain.System); err != nil {
		t.Fatal(err)
	}
	fc, _ := s.load(ctx, f.movieFile)
	old := ffmpegPath
	t.Cleanup(func() { ffmpegPath = old })
	ffmpegPath = func() string { return "/usr/bin/ffmpeg" }
	*q = nil
	if words := s.actOnReport(ctx, fc, "en", "out_of_step"); !strings.Contains(words, "kept for 7 days") {
		t.Fatalf("%q", words)
	}
	if len(*q) != 1 || (*q)[0].kind != KindHarborTiming || (*q)[0].params["any"] != true || (*q)[0].params["path"] != other {
		t.Fatalf("%+v", *q)
	}
	ffmpegPath = func() string { return "" }
	*q = nil
	if words := s.actOnReport(ctx, fc, "en", "out_of_step"); !strings.Contains(words, "looking") || len(*q) != 1 || (*q)[0].kind != KindSearch {
		t.Fatalf("%q %+v", words, *q)
	}
}

// Fixing the timing of a reported file another app saved holds the old one
// aside and hands the new file to Harbor.
func TestSync_AnyOriginHoldsTheOldFile(t *testing.T) {
	f := newFix(t)
	s, _ := svc(t, f, &fakesite.Site{})
	ctx := context.Background()
	wishAll(t, f, Want{Language: "en"})
	other := "The Lantern (2010)/The Lantern (2010) 1080p BluRay.en.srt"
	if err := os.WriteFile(f.abs(other), []byte(fakesite.Cue("late", 0)), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Search(ctx, f.movieFile, SearchOptions{}, domain.System); err != nil {
		t.Fatal(err)
	}
	var id int64
	if err := f.st.Read().QueryRow("SELECT id FROM subtitles WHERE place = 'beside' AND origin = 'found'").Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Sync(ctx, id, subtext.Fix{OffsetMS: 2000}, domain.System); err != ErrNotOurs {
		t.Fatalf("plain sync of a found file: %v", err)
	}
	nr, err := s.sync(ctx, id, subtext.Fix{OffsetMS: 2000}, true, domain.System)
	if err != nil {
		t.Fatal(err)
	}
	if nr.Origin != "by_hand" || nr.Sync["original"] == nil {
		t.Fatalf("%+v", nr)
	}
	if b, _ := os.ReadFile(f.abs(other)); !strings.Contains(string(b), "00:00:02,000") {
		t.Fatalf("not moved: %s", b)
	}
}

func TestInsideFormatKeepsStyles(t *testing.T) {
	if insideFormat("S_TEXT/ASS") != subtext.ASS || insideFormat("S_TEXT/SSA") != subtext.ASS || insideFormat("S_TEXT/UTF8") != subtext.SRT {
		t.Fatal("formats")
	}
}

func TestSweepGapSpreadsARound(t *testing.T) {
	if sweepGap(6, 3) != 0 {
		t.Error("a handful goes at once")
	}
	if g := sweepGap(6, 100); g < 2*time.Minute || g > 3*time.Minute {
		t.Errorf("100 over 6 h: %v", g)
	}
	if sweepGap(24, 10) != 10*time.Minute {
		t.Error("capped at 10 minutes")
	}
}
