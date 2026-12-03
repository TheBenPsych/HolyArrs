package arrapi

// Harbor only (not part of HolyArrs): the extra Radarr and Sonarr calls
// Glowfin's helper makes, so the helper can talk to Harbor instead of the
// old apps after the switch-over (fixer picks 2, 5 and 16, Ben said yes
// 2026-11-30).
//
//   - releaseprofile: Glowfin's "skipped groups" list (a group with two Bad
//     copies). Harbor has no release profiles, so the groups in it become
//     blocked groups in every set of Pick rules. Groups Glowfin later takes
//     off its list come off again; groups blocked in Harbor by hand stay.
//   - history/failed/{id}: Bad copy marks the download it came from as
//     failed. Harbor turns that release down, so it is never sent again.
//   - moviefile/{id}, episodefile/{id} and episodefile/bulk deletes: Bad
//     copy and the tidy-up remove a file. Harbor moves it to its holding
//     folder (Recently deleted can bring it back) and looks for a new copy.
//   - downloadclient, movie/lookup/tmdb and manualimport: read-only answers
//     the helper needs for its checks.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/library"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// glowfinRoutes adds the helper's extra calls to a Radarr or Sonarr side.
func (h *handler) glowfinRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /releaseprofile", h.listReleaseProfiles)
	mux.HandleFunc("GET /releaseprofile/{id}", h.getReleaseProfile)
	mux.HandleFunc("POST /releaseprofile", h.saveReleaseProfile)
	mux.HandleFunc("PUT /releaseprofile/{id}", h.saveReleaseProfile)
	mux.HandleFunc("DELETE /releaseprofile/{id}", h.deleteReleaseProfile)
	mux.HandleFunc("POST /history/failed/{id}", h.markFailed)
	mux.HandleFunc("GET /downloadclient", h.downloadClients)
	mux.HandleFunc("GET /manualimport", func(w http.ResponseWriter, _ *http.Request) {
		// Harbor sorts finished downloads itself, so there is never
		// anything left to sort by hand.
		writeJSON(w, http.StatusOK, []any{})
	})
	if h.side == "radarr" {
		mux.HandleFunc("GET /movie/lookup/tmdb", h.lookupMovieTMDB)
		mux.HandleFunc("DELETE /moviefile/{id}", h.deleteMovieFile)
	} else {
		mux.HandleFunc("DELETE /episodefile/bulk", h.deleteEpisodeFiles)
		mux.HandleFunc("DELETE /episodefile/{id}", h.deleteEpisodeFile)
	}
}

// ---------------------------------------------------------------- skipped groups

const (
	glowfinGroup   = "links"
	releaseProfKey = "glowfin_release_profile"
)

// releaseProfile is the one release profile Harbor keeps (Glowfin's).
type releaseProfile struct {
	ID        int      `json:"id"`
	Name      string   `json:"name"`
	Enabled   bool     `json:"enabled"`
	Required  []string `json:"required"`
	Ignored   []string `json:"ignored"`
	IndexerID int      `json:"indexerId"`
	Tags      []int    `json:"tags"`
	// Groups are the blocked groups this profile added, so they can come
	// off again. Not part of the old apps' answer.
	Groups []string `json:"-"`
}

type storedProfile struct {
	releaseProfile
	Groups []string `json:"groups"`
}

func (h *handler) loadReleaseProfile(ctx context.Context) (*releaseProfile, error) {
	v, err := database.Setting(ctx, h.Store.Read(), glowfinGroup, releaseProfKey)
	if err != nil || v == "" {
		return nil, err
	}
	var s storedProfile
	if err := json.Unmarshal([]byte(v), &s); err != nil {
		return nil, nil // a broken note counts as none
	}
	p := s.releaseProfile
	p.Groups = s.Groups
	return &p, nil
}

func (h *handler) listReleaseProfiles(w http.ResponseWriter, r *http.Request) {
	p, err := h.loadReleaseProfile(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	out := []releaseProfile{}
	if p != nil {
		out = append(out, *p)
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *handler) getReleaseProfile(w http.ResponseWriter, r *http.Request) {
	p, err := h.loadReleaseProfile(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	if p == nil || strconv.Itoa(p.ID) != r.PathValue("id") {
		notFound(w)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *handler) saveReleaseProfile(w http.ResponseWriter, r *http.Request) {
	var in releaseProfile
	if !readJSONBody(w, r, &in) {
		return
	}
	in.ID = 1
	if in.Required == nil {
		in.Required = []string{}
	}
	if in.Ignored == nil {
		in.Ignored = []string{}
	}
	if in.Tags == nil {
		in.Tags = []int{}
	}
	groups := []string{}
	if in.Enabled {
		groups = groupsOfTerms(in.Ignored)
	}
	if err := h.putReleaseProfile(r.Context(), &in, groups, actor(r)); err != nil {
		internalError(w, err)
		return
	}
	code := http.StatusAccepted
	if r.Method == http.MethodPost {
		code = http.StatusCreated
	}
	writeJSON(w, code, in)
}

func (h *handler) deleteReleaseProfile(w http.ResponseWriter, r *http.Request) {
	if err := h.putReleaseProfile(r.Context(), nil, nil, actor(r)); err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{})
}

// putReleaseProfile saves the profile (nil removes it) and brings the
// blocked groups of every set of Pick rules in line: groups the profile
// had before and no longer has come off, its groups go on.
func (h *handler) putReleaseProfile(ctx context.Context, p *releaseProfile, groups []string, by domain.Actor) error {
	old, err := h.loadReleaseProfile(ctx)
	if err != nil {
		return err
	}
	var gone []string
	if old != nil {
		for _, g := range old.Groups {
			if !mediafiles.GroupBlocked(groups, g) {
				gone = append(gone, g)
			}
		}
	}
	now := h.now()
	return h.Store.Write(ctx, func(tx *sql.Tx) error {
		sets, err := database.Select[mediafiles.PickRules](ctx, tx, "pick_rules", "")
		if err != nil {
			return err
		}
		for _, pr := range sets {
			list, changed := syncBlockedGroups(pr.Body.BlockedGroups, gone, groups)
			if !changed {
				continue
			}
			pr.Body.BlockedGroups = list
			pr.Revision++
			if err := database.Update(tx, "pick_rules", &pr, by); err != nil {
				return err
			}
		}
		if p == nil {
			_, err := tx.Exec("DELETE FROM settings WHERE grp = ? AND key = ?", glowfinGroup, releaseProfKey)
			return err
		}
		b, _ := json.Marshal(storedProfile{releaseProfile: *p, Groups: groups})
		return database.PutSetting(tx, glowfinGroup, releaseProfKey, string(b), by, now)
	})
}

// syncBlockedGroups takes gone off the list and puts add on, keeping the
// list under the cap. It says whether anything changed.
func syncBlockedGroups(list, gone, add []string) ([]string, bool) {
	out := make([]string, 0, len(list)+len(add))
	changed := false
	for _, g := range list {
		if mediafiles.GroupBlocked(gone, g) && !mediafiles.GroupBlocked(add, g) {
			changed = true
			continue
		}
		out = append(out, g)
	}
	for _, g := range add {
		if len(out) >= 500 {
			break
		}
		var added bool
		out, added = mediafiles.AddBlockedGroup(out, g)
		changed = changed || added
	}
	return out, changed
}

// groupTerm is how Glowfin writes a group: /-NAME\b/i with NAME escaped.
var groupTerm = regexp.MustCompile(`^/-(.+?)\\b/i?$`)

// groupsOfTerms reads the group names out of the ignored terms. Other
// terms (words to skip anywhere in a name) have no place in Harbor's rules
// and are kept in the profile only.
func groupsOfTerms(terms []string) []string {
	out := []string{}
	for _, t := range terms {
		m := groupTerm.FindStringSubmatch(strings.TrimSpace(t))
		if m == nil {
			continue
		}
		var b strings.Builder
		esc := false
		for _, c := range m[1] {
			if c == '\\' && !esc {
				esc = true
				continue
			}
			esc = false
			b.WriteRune(c)
		}
		if g := strings.TrimSpace(b.String()); g != "" && len(g) <= 60 {
			out, _ = mediafiles.AddBlockedGroup(out, g)
		}
	}
	return out
}

// ---------------------------------------------------------------- Bad copy

// markFailed turns down the release a History row was sent from, so
// Harbor never sends it again.
func (h *handler) markFailed(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if h.Search == nil {
		message(w, http.StatusServiceUnavailable, "searching is not ready")
		return
	}
	var e database.Event
	if err := database.Get(r.Context(), h.Store.Read(), "events", id, &e); err != nil {
		notFound(w)
		return
	}
	rel := int64Of(e.Data["release_id"])
	if rel <= 0 {
		message(w, http.StatusBadRequest, "this history row has no download to mark")
		return
	}
	if err := h.Search.TurnDown(r.Context(), rel, "a bad copy, thrown away in Glowfin", actor(r)); err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{})
}

// fileTitle is the title a file belongs to, and its kind.
func (h *handler) fileTitle(ctx context.Context, fileID int64) (int64, string, error) {
	var id int64
	var kind string
	err := h.Store.Read().QueryRowContext(ctx, `SELECT t.id, t.kind FROM files f JOIN versions v ON v.id = f.version_id
		JOIN titles t ON t.id = v.title_id WHERE f.id = ? AND t.state != 'removed'`, fileID).Scan(&id, &kind)
	return id, kind, err
}

// removeOutcome answers a file delete.
func removeOutcome(w http.ResponseWriter, err error) {
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, map[string]any{})
	case errors.Is(err, sql.ErrNoRows), errors.Is(err, library.ErrNoSuchFile), errors.Is(err, library.ErrAlreadyRemoved):
		notFound(w)
	default:
		message(w, http.StatusConflict, "the file could not be removed: "+err.Error())
	}
}

func (h *handler) deleteMovieFile(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	tid, kind, err := h.fileTitle(r.Context(), id)
	if err == nil && kind != "movie" {
		err = sql.ErrNoRows
	}
	if err == nil {
		_, err = h.Library.RemoveFileOf(r.Context(), tid, id, library.RemoveChoice{DeleteFiles: true}, true, actor(r))
	}
	removeOutcome(w, err)
}

// removeEpisodeFile moves one episode file to the holding folder. The
// episodes it filled stay kept up to date as they were, so Harbor looks
// for a new copy (Sonarr keeps watching an episode whose file is deleted).
func (h *handler) removeEpisodeFile(ctx context.Context, id int64, by domain.Actor) error {
	tid, items, err := h.fileItems(ctx, id, "show")
	if err != nil {
		return err
	}
	ids, kept := make([]int64, 0, len(items)), []int64{}
	for it, keep := range items {
		ids = append(ids, it)
		if keep {
			kept = append(kept, it)
		}
	}
	if _, err := h.Library.RemoveEpisodes(ctx, tid, library.RemoveScope{EpisodeIDs: ids}, library.RemoveChoice{DeleteFiles: true}, true, by); err != nil {
		return err
	}
	if len(kept) == 0 {
		return nil
	}
	return h.Store.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec("UPDATE items SET keep_up_to_date = 1, updated_at = ?, updated_by = ? WHERE id IN "+idList(kept),
			database.FormatTime(h.now()), library.ActorText(by))
		return err
	})
}

func (h *handler) deleteEpisodeFile(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	removeOutcome(w, h.removeEpisodeFile(r.Context(), id, actor(r)))
}

func (h *handler) deleteEpisodeFiles(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IDs []int64 `json:"episodeFileIds"`
	}
	if !readJSONBody(w, r, &in) {
		return
	}
	var last error
	for _, id := range in.IDs {
		if err := h.removeEpisodeFile(r.Context(), id, actor(r)); err != nil && !errors.Is(err, sql.ErrNoRows) {
			last = err
		}
	}
	removeOutcome(w, last)
}

// ---------------------------------------------------------------- read-only answers

// downloadClients lists Harbor's downloaders as the old apps list theirs.
func (h *handler) downloadClients(w http.ResponseWriter, r *http.Request) {
	ds, err := database.Select[domain.Downloader](r.Context(), h.Store.Read(), "downloaders", "1=1 ORDER BY priority, id")
	if err != nil {
		internalError(w, err)
		return
	}
	impl := map[string]string{"qbittorrent": "QBittorrent", "sabnzbd": "Sabnzbd", "transmission": "Transmission", "nzbget": "Nzbget", "deluge": "Deluge"}
	out := []map[string]any{}
	for _, d := range ds {
		cat := d.Category
		field := "movieCategory"
		if h.side == "lidarr" {
			field = "musicCategory"
			if d.CategoryMusic != "" {
				cat = d.CategoryMusic
			}
		} else if h.side == "sonarr" {
			field = "tvCategory"
			if d.CategoryShows != "" {
				cat = d.CategoryShows
			}
		} else if d.CategoryMovies != "" {
			cat = d.CategoryMovies
		}
		name := impl[d.Adapter]
		if name == "" {
			name = d.Adapter
		}
		out = append(out, map[string]any{"id": d.ID, "name": d.Name, "enable": d.State != "disabled", "protocol": d.Protocol,
			"priority": d.Priority, "implementation": name, "implementationName": name, "configContract": name + "Settings",
			"fields": []map[string]any{{"name": field, "value": cat}}, "tags": []int{}})
	}
	writeJSON(w, http.StatusOK, out)
}

// lookupMovieTMDB answers Radarr's lookup by TMDB number with one movie.
func (h *handler) lookupMovieTMDB(w http.ResponseWriter, r *http.Request) {
	id := atoi64(query(r, "tmdbId"))
	if id <= 0 {
		message(w, http.StatusBadRequest, "send tmdbId")
		return
	}
	r2 := r.Clone(r.Context())
	q := r2.URL.Query()
	q.Set("term", "tmdb:"+strconv.FormatInt(id, 10))
	r2.URL.RawQuery = q.Encode()
	rec := httptest.NewRecorder()
	h.lookupMovies(rec, r2)
	if rec.Code != http.StatusOK {
		w.WriteHeader(rec.Code)
		_, _ = w.Write(rec.Body.Bytes())
		return
	}
	var list []json.RawMessage
	if json.Unmarshal(rec.Body.Bytes(), &list) != nil || len(list) == 0 {
		notFound(w)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(list[0])
}
