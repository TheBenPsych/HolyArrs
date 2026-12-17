package subtitles

// Harbor: "Subtitles are wrong" from Glowfin (Ben said Yes 2026-11-30).
//
// When someone presses it in the Glowfin player, Tower's Glowfin helper adds
// a line to .harbor/subtitle-reports.json in the media folder, the same way
// it hands manga asks to Harbor. Harbor reads that file whenever the
// Subtitles page or Home opens and on every timed subtitle round. Each new
// report becomes a History entry and a row on the Subtitles page ("Sam said
// out of step in Glowfin"), and Harbor acts on it:
//
//   - out of step: the subtitle is lined up with the voices again. One Harbor
//     did not save is held aside for 7 days first; a track inside the video
//     gets a fixed copy beside it.
//   - wrong:       a subtitle Harbor saved is turned down; any other one is
//     replaced by the best a search finds, held aside the same way
//   - missing: Harbor looks for one
//
// While Harbor only watches the media folder (the practice weeks), it only
// notes the report; Glowfin's own helper and Bazarr still do the fixing.

import (
	"context"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/subtitles/container"
)

// EventReported is a "Subtitles are wrong" report from Glowfin.
const EventReported = "harbor_subtitle_reported"

// glowfinReport is one line the Glowfin helper writes.
type glowfinReport struct {
	ID       string `json:"id"`
	At       string `json:"at"`
	Path     string `json:"path"`     // the video's path as Jellyfin sees it
	Language string `json:"language"` // two or three letters; empty is English
	Problem  string `json:"problem"`  // out_of_step, wrong or missing
	Who      string `json:"who"`
	Name     string `json:"name"` // "Dark S2 E4", for when the video cannot be found
}

var problemWords = map[string]string{
	"out_of_step": "out of step",
	"wrong":       "wrong words",
	"missing":     "missing",
}

// reportFiles lists where Glowfin may have left reports: .harbor in each
// Library folder and in the folder above it.
func (s *Service) reportFiles(ctx context.Context) []string {
	rows, err := s.Store.Read().QueryContext(ctx, "SELECT path FROM library_folders")
	if err != nil {
		return nil
	}
	defer rows.Close()
	seen := map[string]bool{}
	var out []string
	for rows.Next() {
		var p string
		if rows.Scan(&p) != nil || p == "" {
			continue
		}
		for _, d := range []string{p, filepath.Dir(filepath.Clean(p))} {
			f := filepath.Join(d, ".harbor", "subtitle-reports.json")
			if !seen[f] {
				seen[f] = true
				out = append(out, f)
			}
		}
	}
	return out
}

// ReadGlowfinReports takes in the reports Harbor has not seen yet.
func (s *Service) ReadGlowfinReports(ctx context.Context) {
	files := s.reportFiles(ctx)
	if len(files) == 0 {
		return
	}
	known := s.knownReports(ctx)
	for _, f := range files {
		fi, err := os.Stat(f)
		if err != nil || !fi.Mode().IsRegular() || fi.Size() > 2<<20 {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var doc struct {
			Reports []glowfinReport `json:"reports"`
		}
		if json.Unmarshal(b, &doc) != nil {
			continue
		}
		for _, r := range doc.Reports {
			if r.ID == "" || known[r.ID] || problemWords[r.Problem] == "" {
				continue
			}
			if at, err := time.Parse(time.RFC3339, r.At); err == nil && now().Sub(at) > 30*24*time.Hour {
				continue
			}
			known[r.ID] = true
			s.takeReport(ctx, r)
		}
	}
}

func (s *Service) knownReports(ctx context.Context) map[string]bool {
	out := map[string]bool{}
	rows, err := s.Store.ReadEvents().QueryContext(ctx, "SELECT COALESCE(json_extract(data, '$.report_id'), '') FROM events WHERE kind = ? AND at >= ?",
		EventReported, now().UTC().AddDate(0, 0, -45).Format(time.RFC3339Nano))
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil && id != "" {
			out[id] = true
		}
	}
	return out
}

// fileByPath finds the main File for a path as another app sees it, by the
// longest tail of the path that is a File's place in its Library folder.
func (s *Service) fileByPath(ctx context.Context, p string) (int64, bool) {
	parts := strings.Split(strings.Trim(path.Clean(strings.ReplaceAll(p, "\\", "/")), "/"), "/")
	for k := 0; k < len(parts); k++ {
		rel := strings.Join(parts[k:], "/")
		rows, err := s.Store.Read().QueryContext(ctx, "SELECT id FROM files WHERE relative_path = ? AND role = 'main' AND state = 'present' LIMIT 2", rel)
		if err != nil {
			return 0, false
		}
		var ids []int64
		for rows.Next() {
			var id int64
			if rows.Scan(&id) == nil {
				ids = append(ids, id)
			}
		}
		rows.Close()
		if len(ids) == 1 {
			return ids[0], true
		}
		if len(ids) > 1 {
			return 0, false // the same tail in two folders: not sure which
		}
	}
	return 0, false
}

// takeReport records one report and acts on it.
func (s *Service) takeReport(ctx context.Context, r glowfinReport) {
	lang := NormLanguage(r.Language)
	if lang == "" {
		lang = "en"
	}
	who := strings.TrimSpace(r.Who)
	if who == "" {
		who = "Someone"
	}
	if len(who) > 40 {
		who = who[:40]
	}
	data := map[string]any{"report_id": r.ID, "problem": r.Problem, "who": who, "language": lang, "name": r.Name}
	e := &domain.Event{Actor: domain.System, Kind: EventReported, GroupKey: "glowfin-report:" + r.ID}
	fileID, found := s.fileByPath(ctx, r.Path)
	if !found {
		e.Summary = who + " said the " + LanguageName(lang) + " subtitles of " + nonEmpty(r.Name, "a video") + " are " + problemWords[r.Problem] + " in Glowfin, but Harbor could not find that video"
		e.Data = data
		s.event(ctx, e)
		return
	}
	data["file_id"] = fileID
	fc, err := s.load(ctx, fileID)
	if err != nil {
		return
	}
	titleID, slotID := fc.title.ID, fc.file.SlotIDs[0]
	e.TitleID, e.SlotID = &titleID, &slotID
	action := s.actOnReport(ctx, fc, lang, r.Problem)
	data["action"] = action
	e.Summary = who + " said the " + LanguageName(lang) + " subtitles are " + problemWords[r.Problem] + " in Glowfin. " + action
	e.Data = data
	s.event(ctx, e)
}

func nonEmpty(s, d string) string {
	if strings.TrimSpace(s) == "" {
		return d
	}
	return s
}

// actOnReport does what a report asks and says what Harbor did. It works on
// whichever subtitle was most likely playing: one Harbor saved, else one
// another app left beside the video, else a text track inside the video.
func (s *Service) actOnReport(ctx context.Context, fc *fileCtx, lang, problem string) string {
	if fc.look {
		return "Harbor is only watching for now, so Glowfin's own fixer handles it."
	}
	var mine, other *Subtitle
	if rows, err := database.Select[Subtitle](ctx, s.Store.Read(), "subtitles",
		"file_id = ? AND place = 'beside' AND state = 'present' AND forced = 0 AND relative_path IS NOT NULL ORDER BY saved_at DESC", fc.file.ID); err == nil {
		for i := range rows {
			if !LangMatches(lang, rows[i].Language) {
				continue
			}
			switch {
			case mine == nil && (rows[i].Origin == "fetched" || rows[i].Origin == "by_hand"):
				mine = &rows[i]
			case other == nil && rows[i].Origin == "found":
				other = &rows[i]
			}
		}
	}
	var inside *Subtitle
	if rows, err := database.Select[Subtitle](ctx, s.Store.Read(), "subtitles",
		"file_id = ? AND place = 'built_in' AND state = 'present' AND forced = 0 AND track_index IS NOT NULL ORDER BY track_index", fc.file.ID); err == nil {
		for i := range rows {
			if inside == nil && LangMatches(lang, rows[i].Language) && rows[i].Codec != nil && container.TextCodec(*rows[i].Codec) {
				inside = &rows[i]
			}
		}
	}
	timing := func(params map[string]any, key string) {
		if s.Enqueue != nil {
			params["file_id"] = fc.file.ID
			_ = s.Enqueue(ctx, KindHarborTiming, &domain.Subject{Type: "file", ID: fc.file.ID}, params, KindHarborTiming+":"+itoa(fc.file.ID)+":"+key)
		}
	}
	listens := HaveFFmpeg()
	switch {
	case problem == "out_of_step" && mine != nil && listens:
		timing(map[string]any{"path": *mine.RelativePath}, *mine.RelativePath)
		return "Harbor is lining it up with the voices again."
	case problem == "out_of_step" && other != nil && listens:
		timing(map[string]any{"path": *other.RelativePath, "any": true}, *other.RelativePath)
		return "Harbor is lining it up with the voices. The file as it was is kept for 7 days."
	case problem == "out_of_step" && inside != nil && listens:
		timing(map[string]any{"track": *inside.TrackIndex, "language": inside.Language}, "track:"+itoa(int64(*inside.TrackIndex)))
		return "Harbor is lining up the subtitles inside the video with the voices and will save the fixed copy beside it."
	case problem == "wrong" && mine != nil && mine.SiteName != nil:
		if err := s.TurnDown(ctx, mine.ID, "Glowfin: wrong words", domain.System); err == nil {
			return "Harbor turned that one down and is finding another."
		}
	case problem == "wrong" && (mine != nil || other != nil || inside != nil):
		params := map[string]any{"replace_language": lang}
		switch {
		case mine != nil:
			params["replace_id"] = mine.ID
		case other != nil:
			params["replace_id"] = other.ID
		}
		if s.Enqueue != nil {
			_ = s.Enqueue(ctx, KindSearch, &domain.Subject{Type: "file", ID: fc.file.ID}, params, KindSearch+":"+itoa(fc.file.ID)+":replace")
		}
		return "Harbor is finding a different one to use instead."
	}
	_ = s.Queue(ctx, fc.file.ID, nil)
	return "Harbor is looking for other subtitles."
}

// reportEvent is a report as read back from History.
type reportEvent struct {
	at      time.Time
	titleID int64
	data    map[string]any
}

// recentReports lists the reports of the last 14 days that nothing has
// answered since: no subtitle was saved, retimed or turned down for that
// video after it.
func (s *Service) recentReports(ctx context.Context) []reportEvent {
	ev := s.Store.ReadEvents()
	since := now().UTC().AddDate(0, 0, -14).Format(time.RFC3339Nano)
	rows, err := ev.QueryContext(ctx, "SELECT at, COALESCE(title_id, 0), data FROM events WHERE kind = ? AND at >= ? ORDER BY at DESC LIMIT 200", EventReported, since)
	if err != nil {
		return nil
	}
	var reps []reportEvent
	for rows.Next() {
		var at, data string
		var r reportEvent
		if rows.Scan(&at, &r.titleID, &data) != nil {
			continue
		}
		r.at, _ = time.Parse(time.RFC3339Nano, at)
		_ = json.Unmarshal([]byte(data), &r.data)
		reps = append(reps, r)
	}
	rows.Close()
	var out []reportEvent
	for _, r := range reps {
		fid, _ := r.data["file_id"].(float64)
		if fid > 0 {
			var n int
			_ = ev.QueryRowContext(ctx, "SELECT count(*) FROM events WHERE kind IN (?, ?, ?, ?) AND at > ? AND json_extract(data, '$.file_id') = ?",
				EventSaved, EventUpgraded, EventSynced, EventTurnedDown, r.at.UTC().Format(time.RFC3339Nano), int64(fid)).Scan(&n)
			if n > 0 {
				continue
			}
		}
		out = append(out, r)
	}
	return out
}

// reportRows turns open reports into Subtitles page rows.
func (s *Service) reportRows(ctx context.Context) []HarborSubRow {
	out := []HarborSubRow{}
	db := s.Store.Read()
	for _, r := range s.recentReports(ctx) {
		x := HarborSubRow{}
		fid, _ := r.data["file_id"].(float64)
		str := func(k string) string { v, _ := r.data[k].(string); return v }
		x.Language = str("language")
		at := r.at
		x.At = &at
		x.Reported = str("who") + ` said "` + problemWords[str("problem")] + `" in Glowfin`
		x.Why = x.Reported
		if a := str("action"); a != "" {
			x.Why += ". " + a
		}
		if fid > 0 {
			row := db.QueryRowContext(ctx, "SELECT "+rowBaseCols+" FROM files f JOIN slots sl ON sl.id = json_extract(f.slot_ids, '$[0]') JOIN items i ON i.id = sl.item_id JOIN titles t ON t.id = i.title_id WHERE f.id = ?", int64(fid))
			if scanBase(row, &x) != nil {
				continue
			}
		} else {
			x.Title = nonEmpty(str("name"), "A video Harbor could not find")
		}
		out = append(out, x)
	}
	return out
}

// openReports are the open reports for one title, for its Subtitles tab.
func (s *Service) openReports(ctx context.Context, titleID int64) []HarborSubRow {
	s.ReadGlowfinReports(ctx)
	out := []HarborSubRow{}
	for _, r := range s.reportRows(ctx) {
		if r.TitleID == titleID {
			out = append(out, r)
		}
	}
	return out
}
