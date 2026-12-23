package subtitles

// Harbor's subtitle manager (redesign 3, part 2 follow-up; Ben picked every
// screen on 2026-11-30). It replaces Bazarr's pages and sits on top of the
// HolyArrs subtitle engine in this package:
//
//   - the Subtitles tab on a show or movie: every episode with the subtitles
//     it has (inside the video, added by Harbor, missing)
//   - Choose subtitles: every option found, best first, each with why it fits
//     your copy and its first lines
//   - the Subtitles page: what still needs subtitles and why, what Harbor
//     added lately, timing it fixed, and subtitles turned down
//   - Fix the timing: line a subtitle up with the voices (harbor_voices.go)
//
// Ben's extras: a new subtitle is kept next to the old ones instead of over
// them; every new subtitle is checked against the voices; English is
// translated from another language when no English exists (needs the
// translator); Glowfin's "Subtitles are wrong" reports show here
// (harbor_reports.go); and problems reach Home.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/jobs"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
	"github.com/HolyArrs/holyarrs/app/backend/internal/subtitles/subtext"
)

// KindHarborTiming checks one new subtitle against the voices and fixes it.
const KindHarborTiming = "harbor_subtitle_timing"

// harborRoutes adds Harbor's subtitle routes next to HolyArrs's.
func (a *Handlers) harborRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /api/v1/harbor/subtitles", a.harborSubtitlesPage)
	m.HandleFunc("GET /api/v1/harbor/subtitles/title/{id}", a.harborTitleSubtitles)
	m.HandleFunc("POST /api/v1/harbor/subtitles/choices", a.harborChoices)
	m.HandleFunc("POST /api/v1/harbor/subtitles/preview", a.harborPreview)
	m.HandleFunc("POST /api/v1/harbor/subtitles/choose", a.harborChoose)
	m.HandleFunc("POST /api/v1/harbor/subtitles/{id}/voices", a.harborVoices)
	m.HandleFunc("POST /api/v1/harbor/subtitles/{id}/undo-timing", a.harborUndoTiming)
}

// ---------- Keep the subtitles you have ----------

// keepName is where a kept-beside subtitle goes: the usual name with a copy
// number before the extension (Movie.en.2.srt), the first number not taken.
func keepName(lib, rel string) (string, bool) {
	ext := path.Ext(rel)
	stem := strings.TrimSuffix(rel, ext)
	for n := 2; n <= 9; n++ {
		p := stem + "." + strconv.Itoa(n) + ext
		if _, err := os.Lstat(filepath.Join(lib, filepath.FromSlash(p))); errors.Is(err, os.ErrNotExist) {
			return p, true
		}
	}
	return "", false
}

// harborSave is save, except that a kept pick goes next to the subtitle
// already there instead of over it.
func (s *Service) harborSave(ctx context.Context, fc *fileCtx, row *Subtitle, text, format string, set Settings, t target, by domain.Actor) (string, error) {
	if !t.keep {
		return s.save(ctx, fc, row, text, format, set, t.old, by)
	}
	rel := SubtitleName(fc.file.RelativePath, row.Language, row.HearingImpaired, row.Forced, set.HISuffix, format)
	if _, err := os.Lstat(filepath.Join(fc.lib, filepath.FromSlash(rel))); err == nil {
		p, ok := keepName(fc.lib, rel)
		if !ok {
			return "", errors.New("there are already 9 subtitles of this kind next to the video; remove one first")
		}
		rel = p
	}
	return s.saveClean(ctx, fc, row, text, format, rel, set, nil, by)
}

// ---------- Choose subtitles: the options, why each fits, their first lines ----------

// shown keeps a File's last list of options for 20 minutes, so a preview and
// a pick use exactly what was shown without asking every site again, and a
// previewed file is not downloaded twice.
type shownList struct {
	at      time.Time
	results SearchResult
	data    map[string][]byte // site+key: the downloaded file
}

var (
	shownMu sync.Mutex
	shown   = map[int64]*shownList{}
)

func shownKey(site, key string) string { return site + "\x00" + key }

func rememberShown(fileID int64, res SearchResult) {
	shownMu.Lock()
	defer shownMu.Unlock()
	for id, l := range shown {
		if time.Since(l.at) > 20*time.Minute {
			delete(shown, id)
		}
	}
	if len(shown) > 40 {
		for id := range shown {
			delete(shown, id)
			break
		}
	}
	shown[fileID] = &shownList{at: time.Now(), results: res, data: map[string][]byte{}}
}

func shownFor(fileID int64) *shownList {
	shownMu.Lock()
	defer shownMu.Unlock()
	if l := shown[fileID]; l != nil && time.Since(l.at) < 20*time.Minute {
		return l
	}
	return nil
}

// HarborOption is one subtitle found, as Choose subtitles shows it.
type HarborOption struct {
	Scored
	// Why says in plain words how it fits this copy; Tone is good, ok or bad.
	Why  string `json:"why"`
	Tone string `json:"tone"`
	// Pick marks the one Harbor would take by itself.
	Pick bool `json:"pick"`
	// Passes is true when it reaches the pass mark.
	Passes bool `json:"passes"`
	// Release is the site's release name that fits best, if any.
	Release string `json:"release,omitempty"`
}

// HarborWant is one wanted language with its options.
type HarborWant struct {
	Want    Want           `json:"want"`
	Result  string         `json:"result"`
	Options []HarborOption `json:"options"`
	Covered []Have         `json:"covered,omitempty"`
}

// optionWhy explains a candidate against the copy: does it match the release,
// is it for the same cut, can it be used at all.
func optionWhy(v Video, c Scored) (string, string, string) {
	if c.Score.Refused != "" {
		return "Cannot be used: " + c.Score.Refused, "bad", ""
	}
	has := map[string]bool{}
	for _, p := range c.Score.Parts {
		has[p.Name] = p.Matched
	}
	release := ""
	if len(c.ReleaseNames) > 0 {
		release = c.ReleaseNames[0]
		for _, n := range c.ReleaseNames {
			if foldName(n) == foldName(v.ReleaseName) {
				release = n
				break
			}
		}
	}
	copyWord := v.ReleaseName
	if len(copyWord) > 60 {
		copyWord = copyWord[:60] + "…"
	}
	machine := ""
	switch c.MachineMade {
	case "ai_translated", "machine_translated":
		machine = " Translated by a machine."
	case "transcribed":
		machine = " Written by a machine from the audio."
	}
	switch {
	case has["group"] && has["source"] && (has["resolution"] || v.Kind == "episode"):
		return "Matches your copy exactly (" + copyWord + ")" + machine, "good", release
	case has["group"]:
		return "Made by the same group as your copy" + machine, "good", release
	case v.Kind == "movie" && release != "" && editionWord(release) != editionWord(v.ReleaseName):
		cut := editionWord(release)
		if cut == "" {
			cut = "the plain cut, yours is the " + editionWord(v.ReleaseName)
		}
		return "Made for a different cut (" + cut + ")" + machine, "bad", release
	case has["source"]:
		return "Made for a copy from the same kind of source; timing is checked after" + machine, "ok", release
	case release != "":
		return "Made for a different copy (" + shortRelease(release) + "); timing is checked after" + machine, "ok", release
	}
	return "The site did not say which copy it was made for; timing is checked after" + machine, "ok", release
}

var editionWords = []string{"extended", "director", "unrated", "uncut", "theatrical", "remastered", "imax", "special edition", "final cut"}

func editionWord(release string) string {
	l := strings.ToLower(strings.NewReplacer(".", " ", "_", " ", "-", " ").Replace(release))
	for _, w := range editionWords {
		if strings.Contains(l, w) {
			return w + " cut"
		}
	}
	return ""
}

func shortRelease(r string) string {
	if len(r) > 60 {
		return r[:60] + "…"
	}
	return r
}

func (a *Handlers) harborChoices(w http.ResponseWriter, r *http.Request) {
	var in struct {
		FileID int64 `json:"file_id"`
	}
	if !webserver.Decode(w, r, &in, `send {"file_id": 1}`) {
		return
	}
	res, err := a.svc.Search(r.Context(), in.FileID, SearchOptions{Show: true}, actorOf(r))
	if err != nil {
		subtitleError(w, err)
		return
	}
	rememberShown(in.FileID, res)
	fc, err := a.svc.load(r.Context(), in.FileID)
	if err != nil {
		subtitleError(w, err)
		return
	}
	v := fc.videoFacts()
	set := ReadSettings(r.Context(), a.store.Read())
	pass := set.PassMark(fc.item.Kind)
	out := []HarborWant{}
	sitesSeen := map[string]bool{}
	for _, o := range res.Outcomes {
		hw := HarborWant{Want: o.Want, Result: o.Result, Options: []HarborOption{}, Covered: o.Covered}
		picked := false
		for _, c := range o.Choices {
			why, tone, rel := optionWhy(v, c)
			op := HarborOption{Scored: c, Why: why, Tone: tone, Release: rel, Passes: c.Score.Refused == "" && c.Score.Total >= pass}
			if !picked && op.Passes && c.MachineMade == "" {
				op.Pick, picked = true, true
			}
			sitesSeen[c.Site] = true
			hw.Options = append(hw.Options, op)
		}
		out = append(out, hw)
	}
	webserver.WriteJSON(w, http.StatusOK, map[string]any{
		"file_id": in.FileID, "wants": out, "sites_asked": res.Asked, "sites_with_some": len(sitesSeen),
		"pass_mark": pass, "watch_only": fc.look, "copy": v.ReleaseName,
	})
}

// PreviewLine is one line of a subtitle with when it shows.
type PreviewLine struct {
	AtMS int64  `json:"at_ms"`
	Text string `json:"text"`
}

func (a *Handlers) harborPreview(w http.ResponseWriter, r *http.Request) {
	var in struct {
		FileID int64  `json:"file_id"`
		Site   string `json:"site"`
		Key    string `json:"key"`
	}
	if !webserver.Decode(w, r, &in, `send {"file_id": 1, "site": "...", "key": "..."} from the choices`) {
		return
	}
	ctx := r.Context()
	l := shownFor(in.FileID)
	if l == nil {
		webserver.Fail(w, http.StatusConflict, "the list of options is old; open Choose subtitles again")
		return
	}
	var cand *Scored
	for _, o := range l.results.Outcomes {
		for i := range o.Choices {
			if o.Choices[i].Site == in.Site && o.Choices[i].Key == in.Key {
				cand = &o.Choices[i]
			}
		}
	}
	if cand == nil {
		webserver.Fail(w, http.StatusNotFound, "that option is not in the list")
		return
	}
	data, err := a.svc.harborFetch(ctx, in.FileID, l, *cand)
	if err != nil {
		subtitleError(w, err)
		return
	}
	entries, err := subtext.Unpack(data, cand.Key+"."+cand.Format)
	if err != nil {
		subtitleError(w, err)
		return
	}
	e := pickEntry(entries)
	text, err := subtext.CleanFor(e.Data, e.Format, cand.Language)
	if err != nil {
		subtitleError(w, err)
		return
	}
	cues, err := subtext.ParseCues(text, e.Format)
	if err != nil {
		subtitleError(w, err)
		return
	}
	lines := []PreviewLine{}
	for _, c := range cues {
		t := strings.TrimSpace(strings.ReplaceAll(subtext.ASSText(c.Text), "\n", " "))
		if t == "" || isAdLine(t) {
			continue
		}
		lines = append(lines, PreviewLine{AtMS: c.StartMS, Text: t})
		if len(lines) == 3 {
			break
		}
	}
	out := map[string]any{"lines": lines, "count": len(cues), "ends_ms": cues[len(cues)-1].EndMS}
	// Does it end about when this copy ends? A much longer subtitle was made for a longer cut.
	if fc, err := a.svc.load(ctx, in.FileID); err == nil {
		if length, err := videoLength(ctx, fc.video()); err == nil && length > 0 {
			out["video_ms"] = length
			diff := cues[len(cues)-1].EndMS - length
			if diff > 90_000 {
				out["fit"] = fmt.Sprintf("Its last line is %d min after your copy ends: made for a longer cut", (diff+30_000)/60_000)
			}
		}
	}
	webserver.WriteJSON(w, http.StatusOK, out)
}

func isAdLine(t string) bool {
	l := strings.ToLower(t)
	return strings.Contains(l, "opensubtitles") || strings.Contains(l, "subtitles by") || strings.Contains(l, "www.") || strings.Contains(l, "subscene")
}

// harborFetch downloads a shown option once and keeps it with the list.
func (s *Service) harborFetch(ctx context.Context, fileID int64, l *shownList, c Scored) ([]byte, error) {
	k := shownKey(c.Site, c.Key)
	shownMu.Lock()
	if b, ok := l.data[k]; ok {
		shownMu.Unlock()
		return b, nil
	}
	shownMu.Unlock()
	rows, err := Sites(ctx, s.Store.Read())
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if r.Name != c.Site {
			continue
		}
		if r.Kind == "plugin" {
			return nil, errors.New("this site makes its subtitle when picked, so there is nothing to show yet")
		}
		site, err := s.client(ctx, r)
		if err != nil {
			return nil, err
		}
		if !s.countDownload(ctx, r) {
			return nil, errors.New("the site's downloads for today are used up")
		}
		b, err := site.Download(ctx, c.Candidate)
		if err != nil {
			s.pause(ctx, r, err)
			return nil, err
		}
		shownMu.Lock()
		l.data[k] = b
		shownMu.Unlock()
		return b, nil
	}
	return nil, ErrNotFound
}

func (a *Handlers) harborChoose(w http.ResponseWriter, r *http.Request) {
	var in struct {
		FileID int64  `json:"file_id"`
		Site   string `json:"site"`
		Key    string `json:"key"`
		Keep   *bool  `json:"keep"`
	}
	if !webserver.Decode(w, r, &in, `send {"file_id": 1, "site": "...", "key": "...", "keep": true}`) {
		return
	}
	keep := in.Keep == nil || *in.Keep // Ben: keep the ones you have, unless switched off
	p, err := a.svc.HarborChoose(r.Context(), in.FileID, in.Site, in.Key, keep, actorOf(r))
	if err != nil {
		subtitleError(w, err)
		return
	}
	if p == "" {
		webserver.WriteJSON(w, http.StatusAccepted, map[string]any{"path": "", "making": true})
		return
	}
	webserver.WriteJSON(w, http.StatusOK, map[string]any{"path": p, "kept": keep})
}

// HarborChoose saves a picked option. With keep, it goes next to the
// subtitles already there; without, it replaces the one Harbor saved before
// (which is held aside for 7 days, as always).
func (s *Service) HarborChoose(ctx context.Context, fileID int64, siteName, key string, keep bool, by domain.Actor) (string, error) {
	l := shownFor(fileID)
	if l == nil {
		res, err := s.Search(ctx, fileID, SearchOptions{Show: true}, by)
		if err != nil {
			return "", err
		}
		rememberShown(fileID, res)
		l = shownFor(fileID)
	}
	fc, err := s.load(ctx, fileID)
	if err != nil {
		return "", err
	}
	if fc.look {
		return "", mediafiles.ErrLookOnly
	}
	rows, err := Sites(ctx, s.Store.Read())
	if err != nil {
		return "", err
	}
	set := ReadSettings(ctx, s.Store.Read())
	for _, o := range l.results.Outcomes {
		for _, c := range o.Choices {
			if c.Site != siteName || c.Key != key {
				continue
			}
			if c.Score.Refused != "" {
				return "", fmt.Errorf("that subtitle cannot be used: %s", c.Score.Refused)
			}
			for _, r := range rows {
				if r.Name != siteName {
					continue
				}
				if r.Kind == "plugin" {
					return "", s.QueueMake(ctx, fileID, makeRequest(o.Want, c, r, true))
				}
				t := target{want: o.Want, beat: -1, keep: keep}
				if !keep {
					t.old = s.savedFor(ctx, fileID, o.Want)
				}
				data, err := s.harborFetch(ctx, fileID, l, c)
				if err != nil {
					return "", err
				}
				p, err := s.saveDownloaded(ctx, fc, t, c, r, data, set, by)
				if err != nil {
					return "", err
				}
				s.markByHand(ctx, fileID, p)
				out := Outcome{Want: o.Want, Result: "saved", Path: p, Score: c.Score.Total, Site: c.Site}
				s.afterTarget(ctx, fc, t, &out, time.Time{}, set, by)
				return p, nil
			}
		}
	}
	return "", ErrNotFound
}

// ---------- Check the timing of every new subtitle ----------

// harborCheckTiming turns the voices check after every save on; HolyArrs's
// own tests, which count the Jobs a save queues, turn it off.
var harborCheckTiming = true

// harborAfterSave queues the voices check for a subtitle Harbor just saved.
func (s *Service) harborAfterSave(ctx context.Context, fileID int64, rel string) {
	if !harborCheckTiming || s.Enqueue == nil || rel == "" || !HaveFFmpeg() {
		return
	}
	_ = s.Enqueue(ctx, KindHarborTiming, &domain.Subject{Type: "file", ID: fileID},
		map[string]any{"file_id": fileID, "path": rel}, KindHarborTiming+":"+itoa(fileID)+":"+rel)
}

func (s *Service) handleHarborTiming(ctx context.Context, r *jobs.Run) error {
	fileID, _ := num(r.Job.Params["file_id"])
	if tr, ok := num(r.Job.Params["track"]); ok {
		lang, _ := r.Job.Params["language"].(string)
		err := s.lineUpInside(ctx, fileID, int(tr), lang, jobActor(r))
		if errors.Is(err, ErrNoFFmpeg) || errors.Is(err, mediafiles.ErrLookOnly) {
			return nil
		}
		return err
	}
	rel, _ := r.Job.Params["path"].(string)
	anyOrigin, _ := r.Job.Params["any"].(bool)
	var row Subtitle
	rs, err := database.Select[Subtitle](ctx, s.Store.Read(), "subtitles",
		"file_id = ? AND place = 'beside' AND state = 'present' AND relative_path = ?", fileID, rel)
	if err != nil || len(rs) == 0 {
		return nil // replaced or removed since
	}
	row = rs[0]
	_, _, err = s.harborLineUp(ctx, row.ID, true, anyOrigin, jobActor(r))
	if errors.Is(err, ErrNoFFmpeg) || errors.Is(err, mediafiles.ErrLookOnly) {
		return nil
	}
	return err
}

// HarborLineUp listens to the video and lines a subtitle Harbor saved up with
// the voices. With fix, a sure answer that needs a change is saved at once
// (the old timing is held aside for 7 days). It returns the match and the
// row after any change.
func (s *Service) HarborLineUp(ctx context.Context, id int64, fix bool, by domain.Actor) (VoiceMatch, Subtitle, error) {
	return s.harborLineUp(ctx, id, fix, false, by)
}

// harborLineUp is HarborLineUp that, with anyOrigin, also fixes a file
// another app saved, because a person reported it.
func (s *Service) harborLineUp(ctx context.Context, id int64, fix, anyOrigin bool, by domain.Actor) (VoiceMatch, Subtitle, error) {
	var row Subtitle
	if err := database.Get(ctx, s.Store.Read(), "subtitles", id, &row); err != nil {
		return VoiceMatch{}, row, ErrNotFound
	}
	if row.Place != "beside" || row.RelativePath == nil {
		return VoiceMatch{}, row, ErrNotBeside
	}
	fc, err := s.load(ctx, row.FileID)
	if err != nil {
		return VoiceMatch{}, row, err
	}
	full := filepath.Join(fc.lib, filepath.FromSlash(*row.RelativePath))
	fi, err := os.Lstat(full)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > subtext.MaxText {
		return VoiceMatch{}, row, errors.New("the subtitle file cannot be read")
	}
	b, err := os.ReadFile(full)
	if err != nil {
		return VoiceMatch{}, row, err
	}
	format := strings.TrimPrefix(path.Ext(*row.RelativePath), ".")
	text, err := subtext.CleanFor(b, format, row.Language)
	if err != nil {
		return VoiceMatch{}, row, err
	}
	m, err := MatchVoices(ctx, fc.video(), text, format, !fix)
	if err != nil {
		return m, row, err
	}
	if !fix || !m.Sure || m.Fits {
		return m, row, nil
	}
	if fc.look {
		return m, row, mediafiles.ErrLookOnly
	}
	if row.Origin == "found" && !anyOrigin {
		return m, row, nil // a file Harbor did not save changes only when someone reports it
	}
	nr, err := s.sync(ctx, id, m.Fix, anyOrigin, by)
	if err != nil {
		return m, row, err
	}
	s.markVoices(ctx, nr.ID, m)
	return m, nr, nil
}

// markVoices notes on a synced row that the voices decided its timing.
func (s *Service) markVoices(ctx context.Context, id int64, m VoiceMatch) {
	_ = s.Store.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "UPDATE subtitles SET sync = json_set(sync, '$.voices', json('true'), '$.agree', ?) WHERE id = ?", m.Agree, id)
		return err
	})
}

func (a *Handlers) harborVoices(w http.ResponseWriter, r *http.Request) {
	id, ok := subID(r)
	if !ok {
		webserver.Fail(w, http.StatusNotFound, "no such subtitle")
		return
	}
	m, _, err := a.svc.HarborLineUp(r.Context(), id, false, actorOf(r))
	if err != nil {
		if errors.Is(err, ErrNoFFmpeg) {
			webserver.WriteJSON(w, http.StatusOK, VoiceMatch{Words: "This Angler cannot listen to the audio yet. It comes with the next Angler update; until then, move it by hand below."})
			return
		}
		subtitleError(w, err)
		return
	}
	webserver.WriteJSON(w, http.StatusOK, m)
}

// harborUndoTiming puts the timing back to how it was before the last fix.
func (a *Handlers) harborUndoTiming(w http.ResponseWriter, r *http.Request) {
	id, ok := subID(r)
	if !ok {
		webserver.Fail(w, http.StatusNotFound, "no such subtitle")
		return
	}
	var row Subtitle
	if err := database.Get(r.Context(), a.store.Read(), "subtitles", id, &row); err != nil {
		subtitleError(w, ErrNotFound)
		return
	}
	fix, ok := undoFix(row.Sync)
	if !ok {
		webserver.Fail(w, http.StatusConflict, "this subtitle's timing was never changed")
		return
	}
	nr, err := a.svc.Sync(r.Context(), id, fix, actorOf(r))
	if err != nil {
		subtitleError(w, err)
		return
	}
	webserver.WriteJSON(w, http.StatusOK, nr)
}

// undoFix is the change that reverses the last one: times went to
// t*F/T + O, so they come back with (t - O)*T/F = t*T/F - O*T/F.
func undoFix(sync map[string]any) (subtext.Fix, bool) {
	f := func(k string) float64 {
		v, _ := sync[k].(float64)
		return v
	}
	o, from, to := f("offset_ms"), f("from_fps"), f("to_fps")
	if o == 0 && from == 0 {
		return subtext.Fix{}, false
	}
	if from == 0 || to == 0 {
		return subtext.Fix{OffsetMS: -int64(o)}, true
	}
	return subtext.Fix{FromFPS: to, ToFPS: from, OffsetMS: -int64(o*to/from + 0.5*sign(o))}, true
}

func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}

// ---------- Translate when there is no English ----------

// anyLanguage, as where to translate from, takes any other language the File has.
const anyLanguage = "*"

// harborFrom is where a missing want may be translated from: the wish's own
// choice, or, for English with none chosen, any language there is (Ben
// 2026-11-30: translate when there is no English).
func harborFrom(w Want) string {
	if w.TranslateFrom != "" {
		return w.TranslateFrom
	}
	if baseOf(w.Language) == "en" {
		return anyLanguage
	}
	return ""
}

// fromMatches says a subtitle in got can be translated into want's language.
func fromMatches(from, wantLang, got string) bool {
	if from == anyLanguage {
		return got != "" && !LangMatches(wantLang, got) && !LangMatches(got, wantLang)
	}
	return LangMatches(from, got)
}

// ---------- The Subtitles tab on a show or movie ----------

// HarborTabFile is one episode (or the movie) on the Subtitles tab.
type HarborTabFile struct {
	FileID    int64      `json:"file_id"`
	ItemID    int64      `json:"item_id"`
	Season    *int       `json:"season,omitempty"`
	Episode   *int       `json:"episode,omitempty"`
	Name      string     `json:"name"`
	Version   string     `json:"version,omitempty"`
	Wants     []Want     `json:"wants"`
	Subtitles []Subtitle `json:"subtitles"`
	Missing   []Subtitle `json:"missing"`
}

func (a *Handlers) harborTitleSubtitles(w http.ResponseWriter, r *http.Request) {
	t, ok := a.titleID(w, r)
	if !ok {
		return
	}
	ctx, db := r.Context(), a.store.Read()
	ids, err := FilesOf(ctx, db, t.ID, 0)
	if err != nil {
		webserver.Internal(w, "api", err)
		return
	}
	files := []HarborTabFile{}
	for _, id := range ids {
		f := HarborTabFile{FileID: id}
		var versionID int64
		var season, episode sql.NullInt64
		if err := db.QueryRowContext(ctx, `SELECT i.id, json_extract(i.numbers, '$.season'), json_extract(i.numbers, '$.episode'), COALESCE(i.name, ''), f.version_id, COALESCE(ve.label, '')
			FROM files f JOIN slots s ON s.id = json_extract(f.slot_ids, '$[0]') JOIN items i ON i.id = s.item_id LEFT JOIN versions ve ON ve.id = f.version_id WHERE f.id = ?`, id).
			Scan(&f.ItemID, &season, &episode, &f.Name, &versionID, &f.Version); err != nil {
			continue
		}
		if season.Valid {
			n := int(season.Int64)
			f.Season = &n
		}
		if episode.Valid {
			n := int(episode.Int64)
			f.Episode = &n
		}
		wish, _ := WishFor(ctx, db, t.ID, versionID, f.ItemID)
		f.Wants = wish.Wants
		if f.Wants == nil {
			f.Wants = []Want{}
		}
		rows, _ := ListFor(ctx, db, id)
		f.Subtitles, f.Missing = []Subtitle{}, []Subtitle{}
		for _, s := range rows {
			switch {
			case s.State == "present" && s.Place != "wish":
				f.Subtitles = append(f.Subtitles, s)
			case s.Place == "wish" && (s.State == "wanted" || s.State == "none_good_enough"):
				f.Missing = append(f.Missing, s)
			}
		}
		files = append(files, f)
	}
	sort.SliceStable(files, func(i, j int) bool {
		si, sj := intOr(files[i].Season, 0), intOr(files[j].Season, 0)
		if si != sj {
			return si < sj
		}
		return intOr(files[i].Episode, 0) < intOr(files[j].Episode, 0)
	})
	look := false
	_ = db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM library_folders WHERE look_only = 1)").Scan(&look)
	webserver.WriteJSON(w, http.StatusOK, map[string]any{"title_id": t.ID, "kind": t.Kind, "files": files, "watch_only": look,
		"listens": HaveFFmpeg(), "reports": a.svc.openReports(ctx, t.ID)})
}

func intOr(p *int, d int) int {
	if p == nil {
		return d
	}
	return *p
}

// ---------- The Subtitles page ----------

// HarborSubRow is one line on the Subtitles page.
type HarborSubRow struct {
	FileID     int64      `json:"file_id"`
	SubtitleID int64      `json:"subtitle_id,omitempty"`
	TitleID    int64      `json:"title_id"`
	Title      string     `json:"title"`
	Kind       string     `json:"kind"` // movie or show
	Anime      bool       `json:"anime,omitempty"`
	Art        string     `json:"art,omitempty"`
	Season     *int       `json:"season,omitempty"`
	Episode    *int       `json:"episode,omitempty"`
	Language   string     `json:"language"`
	Forced     bool       `json:"forced,omitempty"`
	HI         bool       `json:"hearing_impaired,omitempty"`
	Why        string     `json:"why"`
	Site       string     `json:"site,omitempty"`
	At         *time.Time `json:"at,omitempty"`
	ByItself   bool       `json:"by_itself,omitempty"`
	Reported   string     `json:"reported,omitempty"` // a Glowfin report: who said what
}

func (a *Handlers) harborSubtitlesPage(w http.ResponseWriter, r *http.Request) {
	ctx, db := r.Context(), a.store.Read()
	a.svc.ReadGlowfinReports(ctx)
	tab := r.URL.Query().Get("tab")
	stats, err := a.svc.harborStats(ctx)
	if err != nil {
		webserver.Internal(w, "api", err)
		return
	}
	rows := []HarborSubRow{}
	switch tab {
	case "", "needs":
		rows = append(rows, a.svc.reportRows(ctx)...)
		more, err := harborNeeds(ctx, db, 300)
		if err != nil {
			webserver.Internal(w, "api", err)
			return
		}
		rows = append(rows, more...)
	case "added":
		rows, err = harborAdded(ctx, db, 150)
	case "timing":
		rows, err = a.svc.harborTimingRows(ctx, 150)
	case "turned":
		rows, err = harborTurned(ctx, db, 150)
	case "summary":
	default:
		webserver.Fail(w, http.StatusBadRequest, "tab must be needs, added, timing, turned or summary")
		return
	}
	if err != nil {
		webserver.Internal(w, "api", err)
		return
	}
	webserver.WriteJSON(w, http.StatusOK, map[string]any{"stats": stats, "rows": rows})
}

// HarborSubStats are the four numbers on top of the Subtitles page.
type HarborSubStats struct {
	Files       int  `json:"files"`
	HaveEnglish int  `json:"have_english"`
	Missing     int  `json:"missing"`
	TimingMonth int  `json:"timing_month"`
	TimingSelf  int  `json:"timing_self"`
	TurnedDown  int  `json:"turned_down"`
	Reported    int  `json:"reported"`
	LookHours   int  `json:"look_hours"`
	WatchOnly   bool `json:"watch_only"`
	Listens     bool `json:"listens"`
	Translates  bool `json:"translates"`
	// ArrivedToday counts things that came in today and still miss a subtitle (for Home).
	ArrivedToday int `json:"arrived_today"`
	// BrokenSites are subtitle sites that need a person: a refused sign-in, a
	// block or answers Harbor cannot read. Resting after "slow down" is not here.
	BrokenSites []BrokenSite `json:"broken_sites"`
}

// BrokenSite is one subtitle site that stopped working until someone looks.
type BrokenSite struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Reason string `json:"reason"`
	Words  string `json:"words"`
}

var brokenWords = map[string]string{
	"login_refused": "turned down Angler's sign-in, so Angler gets nothing from it. Check the account details and key, save, then press Test.",
	"blocked":       "is blocked from this network, so Angler gets nothing from it. Check its address, then press Test.",
	"unreadable":    "sends answers Angler cannot read; the site may have changed. Press Test to see what it says.",
}

func brokenSites(ctx context.Context, db *sql.DB) []BrokenSite {
	out := []BrokenSite{}
	rows, err := db.QueryContext(ctx, "SELECT id, name, pause_reason FROM subtitle_sites WHERE state = 'paused' AND pause_reason IN ('login_refused', 'blocked', 'unreadable') ORDER BY priority, id")
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var b BrokenSite
		if rows.Scan(&b.ID, &b.Name, &b.Reason) == nil {
			b.Words = brokenWords[b.Reason]
			out = append(out, b)
		}
	}
	return out
}

const harborMainFiles = ` FROM files f JOIN slots sl ON sl.id = json_extract(f.slot_ids, '$[0]') JOIN items i ON i.id = sl.item_id JOIN titles t ON t.id = i.title_id
	WHERE f.role = 'main' AND f.state = 'present' AND i.kind IN ('movie', 'episode') AND t.state != 'removed'`

func (s *Service) harborStats(ctx context.Context) (HarborSubStats, error) {
	db := s.Store.Read()
	var st HarborSubStats
	if err := db.QueryRowContext(ctx, "SELECT count(*), COALESCE(sum(EXISTS (SELECT 1 FROM subtitles s WHERE s.file_id = f.id AND s.place != 'wish' AND s.state = 'present' AND s.forced = 0 AND (s.language = 'en' OR s.language LIKE 'en-%'))), 0)"+harborMainFiles).
		Scan(&st.Files, &st.HaveEnglish); err != nil {
		return st, err
	}
	if err := db.QueryRowContext(ctx, "SELECT count(*)"+missingFrom).Scan(&st.Missing); err != nil {
		return st, err
	}
	_ = db.QueryRowContext(ctx, "SELECT count(*) FROM subtitle_turned_down").Scan(&st.TurnedDown)
	since := database.FormatTime(now().AddDate(0, 0, -30))
	_ = db.QueryRowContext(ctx, "SELECT count(*), COALESCE(sum(json_extract(sync, '$.voices') = 1), 0) FROM subtitles WHERE place = 'beside' AND json_extract(sync, '$.from_subtitle_id') IS NOT NULL AND updated_at >= ?", since).
		Scan(&st.TimingMonth, &st.TimingSelf)
	day := database.FormatTime(time.Date(now().Year(), now().Month(), now().Day(), 0, 0, 0, 0, time.Local).UTC())
	_ = db.QueryRowContext(ctx, "SELECT count(DISTINCT s.file_id)"+missingFrom+" AND f.created_at >= ?", day).Scan(&st.ArrivedToday)
	_ = db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM library_folders WHERE look_only = 1)").Scan(&st.WatchOnly)
	st.LookHours = ReadSettings(ctx, db).SearchHours
	st.Listens = HaveFFmpeg()
	st.Translates = s.Translator(ctx).Ready()
	st.Reported = len(s.reportRows(ctx))
	st.BrokenSites = brokenSites(ctx, db)
	return st, nil
}

// rowBase reads the title part of a row from a File.
const rowBaseCols = `f.id, t.id, t.name, t.kind, COALESCE(json_extract(t.artwork, '$[0]'), ''), json_extract(i.numbers, '$.season'), json_extract(i.numbers, '$.episode'), COALESCE(t.genres, '[]')`

func scanBase(sc interface{ Scan(...any) error }, row *HarborSubRow, extra ...any) error {
	var season, episode sql.NullInt64
	var genres string
	args := append([]any{&row.FileID, &row.TitleID, &row.Title, &row.Kind, &row.Art, &season, &episode, &genres}, extra...)
	if err := sc.Scan(args...); err != nil {
		return err
	}
	if season.Valid {
		n := int(season.Int64)
		row.Season = &n
	}
	if episode.Valid {
		n := int(episode.Int64)
		row.Episode = &n
	}
	row.Anime = strings.Contains(strings.ToLower(genres), "anim")
	return nil
}

func harborNeeds(ctx context.Context, db *sql.DB, limit int) ([]HarborSubRow, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+rowBaseCols+", s.language, s.forced, s.hearing_impaired, s.state, s.tries, s.last_tried_at, s.next_try_at"+missingFrom+
		" ORDER BY f.created_at DESC, t.sort_name LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []HarborSubRow{}
	for rows.Next() {
		var x HarborSubRow
		var state string
		var tries int
		var last, next sql.NullString
		if err := scanBase(rows, &x, &x.Language, &x.Forced, &x.HI, &state, &tries, &last, &next); err != nil {
			return nil, err
		}
		x.Why = needWhy(state, tries, last.String, next.String)
		if t, err := time.Parse(database.TimeLayout, last.String); err == nil {
			x.At = &t
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// needWhy says why a subtitle is still missing.
func needWhy(state string, tries int, last, next string) string {
	when := func(s string) string {
		t, err := time.Parse(database.TimeLayout, s)
		if err != nil {
			return ""
		}
		return agoWords(now().Sub(t))
	}
	switch {
	case tries == 0:
		return "Not looked for yet"
	case state == "none_good_enough" && last != "":
		return "Looked " + when(last) + ", none good enough"
	case state == "none_good_enough":
		return "None good enough yet"
	case last != "":
		return "Looked " + when(last) + ", none found"
	}
	return "None found yet"
}

func agoWords(d time.Duration) string {
	switch {
	case d < 2*time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%d min ago", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%d h ago", int(d.Hours()))
	}
	return fmt.Sprintf("%d days ago", int(d.Hours()/24))
}

func harborAdded(ctx context.Context, db *sql.DB, limit int) ([]HarborSubRow, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+rowBaseCols+`, s.id, s.language, s.forced, s.hearing_impaired, COALESCE(s.site_name, ''), s.saved_at, s.origin, s.made, s.score
		FROM subtitles s JOIN files f ON f.id = s.file_id JOIN slots sl ON sl.id = json_extract(f.slot_ids, '$[0]') JOIN items i ON i.id = sl.item_id JOIN titles t ON t.id = i.title_id
		WHERE s.place = 'beside' AND s.state = 'present' AND s.origin IN ('fetched', 'by_hand') AND f.state = 'present' ORDER BY s.saved_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []HarborSubRow{}
	for rows.Next() {
		var x HarborSubRow
		var saved sql.NullString
		var origin string
		var made sql.NullString
		var score sql.NullInt64
		if err := scanBase(rows, &x, &x.SubtitleID, &x.Language, &x.Forced, &x.HI, &x.Site, &saved, &origin, &made, &score); err != nil {
			return nil, err
		}
		if t, err := time.Parse(database.TimeLayout, saved.String); err == nil {
			x.At = &t
		}
		x.ByItself = origin == "fetched"
		parts := []string{}
		if x.Site != "" {
			parts = append(parts, "From "+x.Site)
		}
		if score.Valid {
			parts = append(parts, fmt.Sprintf("match %d", score.Int64))
		}
		if made.Valid && made.String != "" {
			parts = append(parts, madeWords(made.String))
		}
		if !x.ByItself {
			parts = append(parts, "picked by hand")
		}
		x.Why = strings.Join(parts, " · ")
		out = append(out, x)
	}
	return out, rows.Err()
}

func madeWords(m string) string {
	switch m {
	case MadeTranslated, MadeTranslatedPartial:
		return "translated by Angler"
	case "ai_translated", "machine_translated":
		return "translated by a machine"
	case "transcribed":
		return "written from the audio"
	}
	return ""
}

func (s *Service) harborTimingRows(ctx context.Context, limit int) ([]HarborSubRow, error) {
	db := s.Store.Read()
	rows, err := db.QueryContext(ctx, "SELECT "+rowBaseCols+`, s.id, s.language, s.forced, s.hearing_impaired, s.sync, s.updated_at, s.state
		FROM subtitles s JOIN files f ON f.id = s.file_id JOIN slots sl ON sl.id = json_extract(f.slot_ids, '$[0]') JOIN items i ON i.id = sl.item_id JOIN titles t ON t.id = i.title_id
		WHERE s.place = 'beside' AND json_extract(s.sync, '$.from_subtitle_id') IS NOT NULL AND s.state = 'present' AND f.state = 'present' ORDER BY s.updated_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []HarborSubRow{}
	for rows.Next() {
		var x HarborSubRow
		var syncJSON, at, state string
		if err := scanBase(rows, &x, &x.SubtitleID, &x.Language, &x.Forced, &x.HI, &syncJSON, &at, &state); err != nil {
			return nil, err
		}
		var sy map[string]any
		_ = json.Unmarshal([]byte(syncJSON), &sy)
		if t, err := time.Parse(database.TimeLayout, at); err == nil {
			x.At = &t
		}
		x.ByItself, _ = sy["voices"].(bool)
		f := subtext.Fix{}
		if v, ok := sy["offset_ms"].(float64); ok {
			f.OffsetMS = int64(v)
		}
		if v, ok := sy["from_fps"].(float64); ok {
			f.FromFPS = v
		}
		if v, ok := sy["to_fps"].(float64); ok {
			f.ToFPS = v
		}
		x.Why = movedWords(f, x.ByItself)
		out = append(out, x)
	}
	return out, rows.Err()
}

// movedWords says what a timing fix did: "Moved 1.8 s earlier to match the voices".
func movedWords(f subtext.Fix, voices bool) string {
	s := ""
	if f.OffsetMS != 0 {
		way := "later"
		if f.OffsetMS < 0 {
			way = "earlier"
		}
		s = fmt.Sprintf("Moved %.1f s %s", float64(absMS(f.OffsetMS))/1000, way)
	}
	if f.FromFPS != 0 {
		if s != "" {
			s += ", "
		} else {
			s = "Changed "
		}
		s += "speed " + fpsWord(f.FromFPS) + " to " + fpsWord(f.ToFPS) + " fps"
	}
	if s == "" {
		s = "Timing changed"
	}
	if voices {
		s += " to match the voices"
	} else {
		s += " by hand"
	}
	return s
}

func harborTurned(ctx context.Context, db *sql.DB, limit int) ([]HarborSubRow, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+rowBaseCols+`, d.site_name, d.reason, d.created_at, COALESCE(json_extract(d.created_by, '$.kind'), '')
		FROM subtitle_turned_down d JOIN files f ON f.id = d.file_id JOIN slots sl ON sl.id = json_extract(f.slot_ids, '$[0]') JOIN items i ON i.id = sl.item_id JOIN titles t ON t.id = i.title_id
		ORDER BY d.created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []HarborSubRow{}
	for rows.Next() {
		var x HarborSubRow
		var reason, at, who string
		if err := scanBase(rows, &x, &x.Site, &reason, &at, &who); err != nil {
			return nil, err
		}
		if t, err := time.Parse(database.TimeLayout, at); err == nil {
			x.At = &t
		}
		x.ByItself = who == "job"
		x.Why = "From " + x.Site
		if reason != "" {
			x.Why += ": " + reason
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
