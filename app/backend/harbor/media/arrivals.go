package media

// What Harbor does the moment a file comes in, once it does Radarr's or
// Sonarr's job (fixer picks 9, 12 and 13, Ben said yes 2026-11-30).
//
//   - 9: an anime movie that is a special of a show Harbor has (Mugen Train
//     is Demon Slayer's special 1) goes straight into that show's Specials,
//     and the separate movie is removed, so there is never a second copy.
//     When Harbor isn't sure which special it is, it leaves the movie alone
//     and Glowfin's "Pick which special" card asks, as before.
//   - 12: when Harbor swaps in a better copy it tells Glowfin's helper right
//     away, and the helper puts Jellyfin's "date added" back at once, so an
//     upgrade never shows as New.
//   - 13: every new file gets the same track tidy-up as the Server page's
//     track tool (the helper runs it on just the new files).

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/importer"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

// ArrivalDeps are what the arrival work needs from the rest of Harbor. Any
// nil part turns that part off.
type ArrivalDeps struct {
	AnimeMap     func(ctx context.Context, by, id string) (metadata.AnimeMap, error)
	ImportByHand func(ctx context.Context, items []importer.ByHandItem, by domain.Actor) ([]importer.ByHandResult, error)
	RemoveMovie  func(ctx context.Context, titleID int64) error
}

// OnEvent is told about every stored Event; it must return at once.
func (s *Service) OnEvent(e database.Event) {
	if e.TitleID == nil {
		return
	}
	switch e.Kind {
	case "import_done", "import_partly_done", "file_replaced":
	default:
		return
	}
	go s.arrived(context.Background(), e)
}

func (s *Service) arrived(ctx context.Context, e database.Event) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	var t mediafiles.Title
	if s.Store == nil || database.Get(ctx, s.Store.Read(), "titles", *e.TitleID, &t) != nil {
		return
	}
	if !s.harborFiles(t.Kind) {
		return // the old app still brings this kind in; Glowfin's own fixers look after it
	}
	paths := eventPaths(e)
	if e.Kind == "file_replaced" {
		paths = s.filePaths(ctx, int64Of(e.Data["new_file_id"]))
	}
	if len(paths) == 0 {
		return
	}
	if e.Kind != "file_replaced" && t.Kind == "movie" && s.Arrivals.AnimeMap != nil {
		if s.animeMovieToSpecial(ctx, t, paths[0]) {
			return
		}
	}
	body, _ := json.Marshal(map[string]any{"kind": t.Kind, "name": t.Name, "paths": paths, "upgrade": e.Kind == "file_replaced"})
	if res, err := s.call(ctx, http.MethodPost, "arrived", bytes.NewReader(body)); err == nil {
		res.Body.Close()
	}
}

// eventPaths reads the placed files of an import Event. The import keeps
// its plan as from/to pairs; the Event may still hold Go values (the hook
// runs before any read back), so it goes through JSON once.
func eventPaths(e database.Event) []string {
	raw, err := json.Marshal(e.Data["paths"])
	if err != nil {
		return nil
	}
	var steps []struct {
		To string `json:"to"`
	}
	var plain []string
	if json.Unmarshal(raw, &steps) != nil {
		steps = nil
		_ = json.Unmarshal(raw, &plain)
	}
	for _, st := range steps {
		plain = append(plain, st.To)
	}
	var out []string
	for _, v := range plain {
		if filepath.IsAbs(v) && videoExts[strings.ToLower(filepath.Ext(v))] && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

// filePaths is a File's full path.
func (s *Service) filePaths(ctx context.Context, fileID int64) []string {
	if fileID <= 0 {
		return nil
	}
	var root, rel string
	err := s.Store.Read().QueryRowContext(ctx, `SELECT lf.path, f.relative_path FROM files f JOIN versions v ON v.id = f.version_id
		JOIN library_folders lf ON lf.id = v.library_folder_id WHERE f.id = ?`, fileID).Scan(&root, &rel)
	if err != nil {
		return nil
	}
	return []string{filepath.Join(root, filepath.FromSlash(rel))}
}

func int64Of(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case int:
		return int64(n)
	case json.Number:
		i, _ := n.Int64()
		return i
	}
	return 0
}

// specialOf finds the TVDB show and special number an anime movie is,
// from the anime lists. ok is false when the lists don't say for sure.
func specialOf(m metadata.AnimeMap, tmdb int64) (tvdb int64, ep int, ok bool) {
	for _, e := range m.Entries {
		if e.TVDB <= 0 || !slices.Contains(e.TMDBMovies, tmdb) {
			continue
		}
		for _, g := range e.Episodes {
			if g.TVDBSeason == nil || *g.TVDBSeason != 0 {
				continue
			}
			for _, p := range g.Pairs {
				if p.AniDB == 1 && len(p.To) == 1 && p.To[0] > 0 {
					return e.TVDB, p.To[0], true
				}
			}
			if g.Start <= 1 && (g.End == 0 || g.End >= 1) && 1+g.Offset > 0 {
				return e.TVDB, 1 + g.Offset, true
			}
		}
		if e.TVDBSeason != nil && *e.TVDBSeason == 0 {
			return e.TVDB, 1 + e.TVDBOffset, true
		}
	}
	return 0, 0, false
}

var wordRx = regexp.MustCompile(`[\p{L}\p{N}]+`)

// sameStory says a special's name fits the movie's: every longer word of
// the special's name is in the movie's name ("Mugen Train" in "Demon
// Slayer the Movie: Mugen Train").
func sameStory(movie, special string) bool {
	have := map[string]bool{}
	for _, w := range wordRx.FindAllString(strings.ToLower(movie), -1) {
		have[w] = true
	}
	n := 0
	for _, w := range wordRx.FindAllString(strings.ToLower(special), -1) {
		if len([]rune(w)) < 3 || w == "the" || w == "movie" {
			continue
		}
		if !have[w] {
			return false
		}
		n++
	}
	return n > 0
}

// animeMovieToSpecial files an anime movie into its show's Specials and
// removes the separate movie. It says whether it did.
func (s *Service) animeMovieToSpecial(ctx context.Context, t mediafiles.Title, path string) bool {
	tmdb, _ := strconv.ParseInt(t.SourceIDs["tmdb"], 10, 64)
	if tmdb <= 0 || s.Arrivals.ImportByHand == nil || s.Arrivals.RemoveMovie == nil {
		return false
	}
	m, err := s.Arrivals.AnimeMap(ctx, "tmdb_movie", strconv.FormatInt(tmdb, 10))
	if err != nil {
		return false
	}
	tvdb, ep, ok := specialOf(m, tmdb)
	if !ok {
		return false
	}
	db := s.Store.Read()
	var show int64
	err = db.QueryRowContext(ctx, `SELECT id FROM titles WHERE kind = 'show' AND state != 'removed'
		AND CAST(json_extract(source_ids, '$.tvdb') AS TEXT) = ? ORDER BY id LIMIT 1`, strconv.FormatInt(tvdb, 10)).Scan(&show)
	if err != nil {
		return false
	}
	var name sql.NullString
	err = db.QueryRowContext(ctx, `SELECT name FROM items WHERE title_id = ? AND kind = 'episode'
		AND json_extract(numbers, '$.season') = 0 AND json_extract(numbers, '$.episode') = ?`, show, ep).Scan(&name)
	if err != nil || !sameStory(t.Name, name.String) {
		return false // not sure which special: Glowfin's card asks
	}
	zero, n := 0, ep
	res, err := s.Arrivals.ImportByHand(ctx, []importer.ByHandItem{{Path: path, TitleID: show, Season: &zero, Episode: &n, Mode: "copy"}}, domain.System)
	if err != nil || len(res) != 1 || res[0].FileID == 0 {
		return false
	}
	// The by-hand import tells the helper about the special itself.
	_ = s.Arrivals.RemoveMovie(ctx, t.ID)
	return true
}
