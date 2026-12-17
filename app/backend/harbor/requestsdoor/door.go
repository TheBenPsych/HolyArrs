// Package requestsdoor is Harbor's Requests door (checklist line 17, Ben's
// pick 2026-12-01: "Glowfin talks to Harbor directly").
//
// Glowfin's Requests pages on the TV, phone and browser speak Seerr's
// language, through the Jellyfin Enhanced plugin. The door answers that
// language at /seerr/api/v1/..., so once Seerr is moved on Harbor's
// switch-over page Glowfin talks to Harbor itself and Seerr can stop:
//
//   - asking makes a real Harbor request by the person signed in to Glowfin
//     (X-Api-User is their Harbor id), so Harbor's own rules apply: Ben
//     approves, Kids can't ask, quiet hours, who asked, turn-down notes;
//   - the Requests lists, approve, turn down and cancel are Harbor's asks;
//   - browsing, search and title pages read TMDB through Harbor, with each
//     title marked the way Harbor's Library and asks have it.
//
// The door's key lives in Harbor's config folder (requests-door-key). Only
// Tower can read it: Glowfin's helper hands it to Jellyfin Enhanced on the
// switch and puts Seerr's own address and key back on Put it back.
package requestsdoor

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/HolyArrs/holyarrs/app/backend/internal/accounts"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

// Prefix is where the door answers.
const Prefix = "/seerr/api/v1"

// KeyFile holds the door's key in Harbor's config folder.
const KeyFile = "requests-door-key"

// Door answers Seerr's API from Harbor.
type Door struct {
	Store     *database.Store
	ConfigDir string
	// TMDB reads one TMDB path as TMDB answers it.
	TMDB func(ctx context.Context, path string, q url.Values) ([]byte, error)
	// Scores reads IMDb and Rotten Tomatoes scores; nil answers "No ratings".
	Scores ScoreReader
	// Inner is Harbor's route chain below sign-in (set once the router is).
	Inner func() http.Handler
	// People, Caller and Join are the accounts side.
	People func(ctx context.Context) ([]accounts.DoorPerson, error)
	Caller func(ctx context.Context, id int64) (webserver.Caller, error)
	Join   func(ctx context.Context, jellyfinID, name string, kid bool) (int64, error)

	kmu sync.Mutex
	key string
}

// Key is the door's key, made on first use.
func (d *Door) Key() string {
	d.kmu.Lock()
	defer d.kmu.Unlock()
	if d.key != "" {
		return d.key
	}
	if d.ConfigDir == "" {
		return ""
	}
	file := filepath.Join(d.ConfigDir, KeyFile)
	if b, err := os.ReadFile(file); err == nil && len(strings.TrimSpace(string(b))) >= 32 {
		d.key = strings.TrimSpace(string(b))
		return d.key
	}
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return ""
	}
	k := hex.EncodeToString(buf)
	if err := os.WriteFile(file+".tmp", []byte(k+"\n"), 0o600); err != nil {
		log.Printf("requests door: key: %v", err)
		return ""
	}
	if err := os.Rename(file+".tmp", file); err != nil {
		return ""
	}
	d.key = k
	return k
}

// Gate answers the door's addresses and passes everything else on.
func (d *Door) Gate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if d == nil || (r.URL.Path != Prefix && !strings.HasPrefix(r.URL.Path, Prefix+"/")) {
			next.ServeHTTP(w, r)
			return
		}
		d.serve(w, r)
	})
}

// req is one call to the door.
type req struct {
	w    http.ResponseWriter
	r    *http.Request
	ctx  context.Context
	path string // after Prefix, no trailing slash
	q    url.Values
	who  webserver.Caller
	// asked is the person X-Api-User named (0: none, so the owner).
	asked int64
}

func (d *Door) serve(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, Prefix), "/")
	q := &req{w: w, r: r, ctx: r.Context(), path: p, q: r.URL.Query()}
	// Seerr answers these two without a key.
	switch p {
	case "/status":
		writeJSON(w, 200, map[string]any{"version": "2.7.3", "commitTag": "harbor", "updateAvailable": false, "commitsBehind": 0, "restartRequired": false})
		return
	case "/settings/public":
		writeJSON(w, 200, publicSettings())
		return
	}
	key := d.Key()
	got := r.Header.Get("X-Api-Key")
	if key == "" || subtle.ConstantTimeCompare([]byte(got), []byte(key)) != 1 {
		writeJSON(w, 403, map[string]any{"message": "You do not have permission to access this endpoint"})
		return
	}
	if v := strings.TrimSpace(r.Header.Get("X-Api-User")); v != "" {
		q.asked, _ = strconv.ParseInt(v, 10, 64)
	}
	who, err := d.Caller(q.ctx, q.asked)
	if err != nil {
		writeJSON(w, 403, map[string]any{"message": "That person can't use Harbor"})
		return
	}
	q.who = who
	d.route(q)
}

// call runs one of Harbor's own routes as the person, the way its own
// pages would, and returns the status and body.
func (d *Door) call(q *req, method, path string, body any) (int, []byte) {
	return d.callAs(q.ctx, q.who, q.r, method, path, body)
}

func (d *Door) callAs(ctx context.Context, who webserver.Caller, r *http.Request, method, path string, body any) (int, []byte) {
	if d.Inner == nil || d.Inner() == nil {
		return http.StatusServiceUnavailable, nil
	}
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	in := httptest.NewRequestWithContext(webserver.ContextWith(ctx, who), method, path, rd)
	if r != nil {
		in.RemoteAddr, in.Host = r.RemoteAddr, r.Host
	}
	if body != nil {
		in.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	d.Inner().ServeHTTP(rec, in)
	return rec.Code, rec.Body.Bytes()
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// fail answers the way Seerr does: {"message": ...}.
func fail(q *req, code int, msg string) {
	writeJSON(q.w, code, map[string]any{"message": msg})
}

// harborError is Harbor's own refusal words, when it gave any.
func harborError(b []byte, or string) string {
	var e struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(b, &e) == nil && e.Error != "" {
		return e.Error
	}
	return or
}

func publicSettings() map[string]any {
	return map[string]any{
		"initialized": true, "applicationTitle": "Harbor", "applicationUrl": "", "hideAvailable": false,
		"localLogin": false, "mediaServerLogin": true, "movie4kEnabled": false, "series4kEnabled": false,
		"discoverRegion": "", "streamingRegion": "US", "originalLanguage": "", "mediaServerType": 2,
		"partialRequestsEnabled": true, "enableSpecialEpisodes": true, "cacheImages": false,
		"vapidPublic": "", "enablePushRegistration": false, "locale": "en", "emailEnabled": false,
		"userEmailRequired": false, "newPlexLogin": false, "youtubeUrl": "", "jellyfinForgotPasswordUrl": "",
	}
}
