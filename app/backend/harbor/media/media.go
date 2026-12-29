// Package media is Harbor's music, books, audiobooks and manga extras
// (redesign 3, the music and books pick page; Ben said yes to all 11 on
// 2026-11-30): the Books place, one book in both formats, audiobook checks,
// just this song with a preview, playlists, following artists, authors and
// manga, a Drop folder for every kind, the switch-over check for every kind
// and the Calendar's books.
//
// Until the switch-over (fixer step 3) the old apps still do the work for
// books, audiobooks, single songs and playlists: Chaptarr, Lidarr and
// Soulseek, through Glowfin's helper on Tower. Harbor is the face. It calls
// the helper's /api/harbor-media/ routes with its own Glowfin key (the
// glowfin-key file in Harbor's config folder, which the helper already reads
// for Glowfin's Server page), so nobody copies a key by hand.
package media

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/jobs"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/secrets"
	"github.com/HolyArrs/holyarrs/app/backend/internal/library"
	"github.com/HolyArrs/holyarrs/app/backend/internal/sources"
)

// HelperEnv is the address of Glowfin's helper, for example
// http://192.168.1.105:8097. Without it Harbor guesses the helper is on the
// same machine as HARBOR_ADDRESS, on port 8097.
const HelperEnv = "HARBOR_GLOWFIN_HELPER"

// KeyFile is the key Harbor keeps for Glowfin (accounts.HarborGlowfinKeyFile).
const KeyFile = "glowfin-key"

// Service serves the music, books and manga extras.
type Service struct {
	Store     *database.Store
	Vault     *secrets.Vault
	ConfigDir string
	// MangaDir is the tidy manga folder ("" when manga is off).
	MangaDir string
	// MangaSearch asks the manga engine for a title and says how many it
	// found (nil when manga is off). Used by the nightly pretend asks.
	MangaSearch func(ctx context.Context, q string) (int, error)
	// MangaFollowing lists the titles the manga lane keeps up with.
	MangaFollowing func() []string
	// MangaUnfollow stops keeping up with a title.
	MangaUnfollow func(title string) error

	// Queue and CheckResult let the practice score run Harbor's own
	// searches (judged only, never sent). Nil turns the score off.
	Queue       *jobs.Queue
	CheckResult func(jobID int64) ([]sources.ReleaseView, bool)
	// Arrivals is what Harbor does as a file comes in (fixers 9, 12, 13).
	Arrivals ArrivalDeps
	// Library moves titles saved in the wrong folder (anime_folder_fix.go).
	Library *library.Service
	// Front moves downloads to the front of a download app's line (fixer 14).
	Front FrontDeps
	// ForgetDownloader drops the live connection to a download app after its
	// settings changed here, so the next call uses the new ones.
	ForgetDownloader func(id int64)
	// Subtitles are the subtitle calls "Get different subtitles" needs (fixer 16).
	Subtitles SubtitleDeps

	hc   *http.Client
	once sync.Once
	mu   sync.Mutex // guards the switch-over file
	pmu  sync.Mutex // guards the practice file
	cmu  sync.Mutex // guards the in-charge file
	// chargeMemo keeps the in-charge file for a few seconds (the feed asks per title).
	chargeMemo chargeState
	chargeAt   time.Time
	lmu        sync.Mutex // guards the link test memo
	linkMemo   map[string]linkTestApp
	linkAt     time.Time
}

func (s *Service) client() *http.Client {
	s.once.Do(func() { s.hc = &http.Client{Timeout: 4 * time.Minute} })
	return s.hc
}

// helperBase is where Glowfin's helper answers.
func helperBase() string {
	if v := strings.TrimRight(strings.TrimSpace(os.Getenv(HelperEnv)), "/"); v != "" {
		return v
	}
	if a := strings.TrimSpace(os.Getenv("HARBOR_ADDRESS")); a != "" {
		if u, err := url.Parse(a); err == nil && u.Hostname() != "" {
			return "http://" + net.JoinHostPort(u.Hostname(), "8097")
		}
	}
	return ""
}

func (s *Service) key() string {
	if s.ConfigDir == "" {
		return ""
	}
	b, err := os.ReadFile(filepath.Join(s.ConfigDir, KeyFile))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// errNoHelper says the helper can't be reached, in plain words.
var errNoHelper = errors.New("Angler can't reach Glowfin's helper on Tower yet. It links up by itself within the hour after both have updated")

// call asks the helper. path starts after /api/harbor-media/.
func (s *Service) call(ctx context.Context, method, path string, body io.Reader) (*http.Response, error) {
	base, key := helperBase(), s.key()
	if base == "" || key == "" {
		return nil, errNoHelper
	}
	req, err := http.NewRequestWithContext(ctx, method, base+"/api/harbor-media/"+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Harbor-Key", key)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := s.client().Do(req)
	if err != nil {
		return nil, errNoHelper
	}
	return res, nil
}

// getJSON reads one helper answer into out.
func (s *Service) getJSON(ctx context.Context, path string, out any) error {
	res, err := s.call(ctx, http.MethodGet, path, nil)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if res.StatusCode != http.StatusOK {
		return helperError(res.StatusCode, b)
	}
	return json.Unmarshal(b, out)
}

func helperError(code int, b []byte) error {
	var e struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(b, &e) == nil && e.Error != "" {
		return errors.New(e.Error)
	}
	if code == http.StatusNotFound {
		return errors.New("Glowfin's helper on Tower doesn't know this yet. It arrives with Tower's next hourly update")
	}
	return fmt.Errorf("Glowfin's helper answered %d", code)
}

// Routes registers the routes. They are not in the route table, so they
// are for the owner only.
func (s *Service) Routes(m *http.ServeMux) {
	// Everything the helper answers, passed through as it is.
	m.HandleFunc("GET /api/v1/harbor/media/{rest...}", s.pass)
	m.HandleFunc("POST /api/v1/harbor/media/{rest...}", s.pass)
	m.HandleFunc("GET /api/v1/harbor/switchover", s.switchover)
	m.HandleFunc("POST /api/v1/harbor/switchover/run", s.switchoverRun)
	m.HandleFunc("GET /api/v1/harbor/practice", s.practice)
	m.HandleFunc("POST /api/v1/harbor/practice/run", s.practiceRun)
	m.HandleFunc("GET /api/v1/harbor/link", s.link)
	m.HandleFunc("POST /api/v1/harbor/front", s.front)
	m.HandleFunc("POST /api/v1/harbor/subtitles/better", s.betterSubtitles)
	m.HandleFunc("GET /api/v1/harbor/switch", s.switchApps)
	m.HandleFunc("POST /api/v1/harbor/switch/{app}/move", s.switchMove)
	m.HandleFunc("POST /api/v1/harbor/switch/{app}/back", s.switchBack)
	m.HandleFunc("GET /api/v1/harbor/following", s.following)
	m.HandleFunc("POST /api/v1/harbor/following/artist", s.followArtist)
	m.HandleFunc("POST /api/v1/harbor/following/manga", s.unfollowManga)
	m.HandleFunc("GET /api/v1/harbor/following/news", s.news)
	m.HandleFunc("POST /api/v1/harbor/following/undo-album", s.undoAlbum)
	m.HandleFunc("GET /api/v1/harbor/drops", s.drops)
	m.HandleFunc("POST /api/v1/harbor/drops/tell", s.dropTell)
}

// pass hands a request to the helper and its answer back unchanged.
func (s *Service) pass(w http.ResponseWriter, r *http.Request) {
	rest := r.PathValue("rest")
	if strings.Contains(rest, "..") {
		writeErr(w, http.StatusBadRequest, "That address isn't right.")
		return
	}
	if r.URL.RawQuery != "" {
		rest += "?" + r.URL.RawQuery
	}
	var body io.Reader
	if r.Method == http.MethodPost {
		b, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			writeErr(w, http.StatusBadRequest, "Couldn't read that.")
			return
		}
		body = bytes.NewReader(b)
	}
	res, err := s.call(r.Context(), r.Method, rest, body)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden {
		// The helper turned Harbor's key down (a new key it hasn't read yet). Not the person's sign-in.
		b, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
		writeErr(w, http.StatusBadGateway, helperError(res.StatusCode, b).Error())
		return
	}
	if ct := res.Header.Get("Content-Type"); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	if strings.HasPrefix(res.Header.Get("Content-Type"), "image/") {
		w.Header().Set("Cache-Control", "private, max-age=86400")
	}
	w.WriteHeader(res.StatusCode)
	_, _ = io.Copy(w, io.LimitReader(res.Body, 32<<20))
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

// readBody reads a small JSON body.
func readBody(r *http.Request, out any) error {
	return json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(out)
}
