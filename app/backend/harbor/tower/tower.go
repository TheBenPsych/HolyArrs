// Package tower is Harbor's Tower page (redesign 3, part 5): drives, apps
// with a Restart button, Tower's own nightly jobs, the last day (or week or
// month) of each tile, game servers from AMP, and a nightly internet speed
// check.
//
// Where everything comes from:
//   - Tower's health files. Glowfin's benflix-health.sh runs on Tower itself
//     and writes them every minute into appdata/benflix-health, which the
//     installer hands to Harbor read-only at /towerhealth. tower.json holds
//     the drives, the apps, the update count and Tower's own jobs; the black
//     box (blackbox-<day>.jsonl) a reading every 10 seconds.
//   - Harbor's own pulse log (harbor-pulse.jsonl in Harbor's config folder),
//     a line every 5 minutes, so the tiles can show a month and so Watching
//     and Space have a past at all.
//   - AMP's web API for game servers, with Harbor's own AMP account.
//
// Harbor never changes Tower by itself. The only things it asks Tower to do
// are what a person presses: Restart, Start or Stop on an app (written as a
// small "ask" file in Harbor's config folder; benflix-health.sh does it
// within a minute) and Start or Stop on a game server (through AMP). Nothing
// here updates any app: Ben presses Update in Unraid himself.
package tower

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/secrets"
)

// Service serves the Tower page routes.
type Service struct {
	Store *database.Store
	Vault *secrets.Vault
	// ConfigDir is Harbor's own config folder (the pulse log, speed checks and
	// app asks live there).
	ConfigDir string
	// HealthDir is Tower's health folder, read-only ("" when there is none).
	HealthDir string
	// Now is the clock (nil means time.Now).
	Now func() time.Time

	mu       sync.Mutex
	watching func(ctx context.Context) int
	free     func(ctx context.Context) (free, total int64)
	speedMu  sync.Mutex
	pulseMu  sync.Mutex
	ampMu    sync.Mutex
	ampToken string
	ampAt    time.Time
	sparkAt  time.Time
	sparkVal map[string][]Point
	outMu    sync.Mutex
	outside  outsideState
}

// HealthDirFromEnv is where Tower's health files are, or "".
func HealthDirFromEnv() string {
	if d := os.Getenv("HARBOR_TOWERHEALTH_DIR"); d != "" {
		return d
	}
	if fi, err := os.Stat("/towerhealth"); err == nil && fi.IsDir() {
		return "/towerhealth"
	}
	return ""
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// SetWatching hands over how many people are playing something right now.
func (s *Service) SetWatching(f func(ctx context.Context) int) {
	s.mu.Lock()
	s.watching = f
	s.mu.Unlock()
}

// SetFreeSpace hands over the free and total bytes of the media folders.
func (s *Service) SetFreeSpace(f func(ctx context.Context) (free, total int64)) {
	s.mu.Lock()
	s.free = f
	s.mu.Unlock()
}

func (s *Service) watchingNow(ctx context.Context) (int, bool) {
	s.mu.Lock()
	f := s.watching
	s.mu.Unlock()
	if f == nil {
		return 0, false
	}
	n := f(ctx)
	return n, n >= 0
}

func (s *Service) spaceNow(ctx context.Context) (int64, int64, bool) {
	s.mu.Lock()
	f := s.free
	s.mu.Unlock()
	if f == nil {
		return 0, 0, false
	}
	free, total := f(ctx)
	return free, total, total > 0
}

func (s *Service) path(name string) string {
	if s.ConfigDir == "" {
		return ""
	}
	return filepath.Join(s.ConfigDir, name)
}

// Routes registers the Tower page routes.
func (s *Service) Routes(m *http.ServeMux) {
	m.HandleFunc("GET /api/v1/harbor/tower/page", s.page)
	m.HandleFunc("GET /api/v1/harbor/tower/day", s.day)
	m.HandleFunc("POST /api/v1/harbor/tower/apps/{name}/{action}", s.askApp)
	m.HandleFunc("GET /api/v1/harbor/tower/failing", s.failing)
	m.HandleFunc("POST /api/v1/harbor/tower/failing/{disk}/copy", s.copyDisk)
	m.HandleFunc("GET /api/v1/harbor/tower/games", s.games)
	m.HandleFunc("POST /api/v1/harbor/tower/games/{id}/{action}", s.gameAction)
	m.HandleFunc("GET /api/v1/harbor/tower/amp", s.getAMP)
	m.HandleFunc("PUT /api/v1/harbor/tower/amp", s.putAMP)
	m.HandleFunc("GET /api/v1/harbor/tower/speed", s.getSpeed)
	m.HandleFunc("POST /api/v1/harbor/tower/speed/run", s.runSpeed)
}

// Run keeps the pulse log and the nightly speed check going until ctx ends.
func (s *Service) Run(ctx context.Context) {
	go s.speedLoop(ctx)
	go s.outsideLoop(ctx)
	go s.driveMapLoop(ctx) // fixer 15: which drive each title is on
	t := time.NewTicker(pulseEvery)
	defer t.Stop()
	first := time.NewTimer(time.Minute)
	defer first.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-first.C:
		case <-t.C:
		}
		s.notePulse(ctx)
	}
}
