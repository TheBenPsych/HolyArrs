package media

// Folders added by hand (fixer pick 7, Ben said yes 2026-11-30).
//
// Radarr and Sonarr notice a folder Ben copies into Movies or Shows on
// their next rescan. Once Harbor does their job, it looks every night at
// 3 AM: each Library folder of a kind Harbor is in charge of is scanned
// (the same scan as Library › Add existing), every folder Harbor is sure
// about is brought in, and the ones it isn't sure about are listed on the
// Drop folders card so Ben can pick on Add existing. Files dropped in the
// Drop folder are filed as they arrive, as before.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/jobs"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/library"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

const nightScanFile = "harbor-night-scan.json"

// nightScanMax caps the folders one night brings in, so a wrong Library
// folder can't flood Harbor.
const nightScanMax = 200

type nightScan struct {
	Day    string           `json:"day"`
	Scans  map[string]int64 `json:"scans"` // library folder id -> scan job
	Added  int              `json:"added"`
	Sorted []DropLine       `json:"sorted"`
	Unsure []string         `json:"unsure"`
}

func (s *Service) loadNightScan() nightScan {
	st := nightScan{}
	if s.ConfigDir != "" {
		if b, err := os.ReadFile(filepath.Join(s.ConfigDir, nightScanFile)); err == nil {
			_ = json.Unmarshal(b, &st)
		}
	}
	if st.Scans == nil {
		st.Scans = map[string]int64{}
	}
	return st
}

func (s *Service) saveNightScan(st nightScan) {
	if s.ConfigDir == "" {
		return
	}
	if len(st.Sorted) > 30 {
		st.Sorted = st.Sorted[len(st.Sorted)-30:]
	}
	if len(st.Unsure) > 30 {
		st.Unsure = st.Unsure[:30]
	}
	b, _ := json.MarshalIndent(st, "", "  ")
	p := filepath.Join(s.ConfigDir, nightScanFile)
	if os.WriteFile(p+".part", b, 0o600) == nil {
		_ = os.Rename(p+".part", p)
	}
}

// nightFolders starts the 3 AM scans and finishes the ones that are done.
func (s *Service) nightFolders(ctx context.Context, now time.Time) {
	if s.Queue == nil || s.Store == nil {
		return
	}
	s.pmu.Lock()
	defer s.pmu.Unlock()
	st := s.loadNightScan()
	today := now.Format("2006-01-02")
	if now.Hour() == 3 && st.Day != today && len(st.Scans) == 0 {
		st.Day, st.Added, st.Unsure = today, 0, nil
		lfs, err := database.Select[mediafiles.LibraryFolder](ctx, s.Store.Read(), "library_folders", "kind IN ('movie', 'show') ORDER BY id")
		if err == nil {
			for _, lf := range lfs {
				if !s.harborFiles(lf.Kind) {
					continue
				}
				if id := s.startScan(ctx, lf.ID, ""); id > 0 {
					st.Scans[strconv.FormatInt(lf.ID, 10)] = id
				}
			}
		}
	}
	for key, jobID := range st.Scans {
		var j jobs.Job
		if database.Get(ctx, s.Store.Read(), "jobs", jobID, &j) != nil {
			delete(st.Scans, key)
			continue
		}
		switch j.State {
		case "queued", "running":
			continue
		case "done":
			next := s.takeScan(ctx, &st, j)
			if next > 0 {
				st.Scans[key] = next
				continue
			}
		}
		delete(st.Scans, key)
	}
	s.saveNightScan(st)
}

// harborFiles says Harbor does this kind's job on Tower now (and so
// writes to the media folder).
func (s *Service) harborFiles(kind string) bool {
	if watchOnly() {
		return false
	}
	return s.InChargeOfKind(map[string]string{"movie": "movie", "show": "show"}[kind])
}

func (s *Service) startScan(ctx context.Context, folderID int64, after string) int64 {
	id, _, err := s.Queue.Enqueue(ctx, library.KindScanLibrary, &domain.Subject{Type: "library_folder", ID: folderID}, map[string]any{"after": after},
		"harbor-night:"+strconv.FormatInt(folderID, 10)+":"+after, domain.System)
	if err != nil {
		return 0
	}
	return id
}

// takeScan brings in the sure folders of a finished scan and notes the
// unsure ones. It returns the next part's scan when the folder had more.
func (s *Service) takeScan(ctx context.Context, st *nightScan, j jobs.Job) int64 {
	var p library.AdoptPlan
	raw, err := json.Marshal(j.Result["plan"])
	if err != nil || json.Unmarshal(raw, &p) != nil || j.Subject == nil {
		return 0
	}
	var choices []any
	var names []string
	for _, c := range p.Folders {
		switch {
		case c.Status == "matched" && c.Match != nil && st.Added < nightScanMax:
			choices = append(choices, map[string]any{"folder": c.Folder, "tmdb_id": c.Match.TMDB, "id": c.Match.ID})
			names = append(names, fmt.Sprintf("%s (%d)", c.Match.Name, c.Match.Year))
			st.Added++
		case c.Status == "unsure" || c.Status == "unmatched":
			st.Unsure = append(st.Unsure, filepath.Base(c.Folder))
		}
	}
	if len(choices) > 0 {
		_, _, err := s.Queue.Enqueue(ctx, library.KindAdopt, &domain.Subject{Type: "library_folder", ID: j.Subject.ID},
			map[string]any{"choices": choices, "follow": false}, "", domain.System)
		if err == nil {
			for _, n := range names {
				st.Sorted = append(st.Sorted, DropLine{Text: n + " was found in " + filepath.Base(p.Path) + " and brought in", At: time.Now().UTC().Format(time.RFC3339)})
			}
		}
	}
	if p.More && p.Next != "" && st.Added < nightScanMax {
		return s.startScan(ctx, j.Subject.ID, p.Next)
	}
	return 0
}
