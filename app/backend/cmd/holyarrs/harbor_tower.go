package main

import (
	"context"
	"log"
	"net/http"
	"sync"
	"time"

	harbortower "github.com/HolyArrs/holyarrs/app/backend/harbor/tower"
	"github.com/HolyArrs/holyarrs/app/backend/internal/accounts"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/secrets"
	"github.com/HolyArrs/holyarrs/app/backend/internal/health"
	"github.com/HolyArrs/holyarrs/app/backend/internal/importer"
)

// Harbor only (not part of HolyArrs): the Tower page (harbor/tower): drives,
// apps with Restart, Tower's jobs, each tile's last day, game servers from
// AMP and the nightly internet speed check.
var (
	harborTowerOnce sync.Once
	harborTowerSvc  *harbortower.Service
)

// harborTower is the one Tower service. The first caller hands it the store,
// the vault and Harbor's config folder.
func harborTower(store *database.Store, vault *secrets.Vault, configDir string) *harbortower.Service {
	harborTowerOnce.Do(func() {
		harborTowerSvc = &harbortower.Service{Store: store, Vault: vault, ConfigDir: configDir, HealthDir: harbortower.HealthDirFromEnv()}
		if store != nil {
			harborTowerSvc.SetFreeSpace(func(ctx context.Context) (int64, int64) { return mediaSpace(ctx, store) })
		}
		// A slow or failed nightly internet check, a stopped app, a failed update and
		// Glowfin not reachable away from home show on Home and the Tower page.
		health.HarborExtraAlerts = func() []health.HarborAlert {
			var out []health.HarborAlert
			if title, text := harborTowerSvc.SlowInternet(); title != "" {
				out = append(out, health.HarborAlert{Key: "internet", Level: "amber", Kind: "outside", Title: title, Text: text, Button: "Open Tower", Href: "/tower"})
			}
			// An app that stopped (with Start or Restart), an update that went wrong, and Glowfin not reachable away from home.
			for _, a := range harborTowerSvc.Alerts() {
				out = append(out, health.HarborAlert{Key: a.Key, Level: a.Level, Kind: a.Kind, Title: a.Title, Text: a.Text, Button: a.Button, Href: a.Href, Do: a.Do})
			}
			// A copy the arrival check turned down (Harbor finds another by itself).
			out = append(out, arrivalAlerts(store)...)
			// Problems that keep repeating (Tower > Issues).
			out = append(out, harborIssueAlerts()...)
			return out
		}
	})
	return harborTowerSvc
}

// harborTowerRoutes registers the Tower page routes.
func (a *handlers) harborTowerRoutes(m *http.ServeMux) {
	harborTower(a.s.Store, a.s.Secrets, a.s.ConfigDir).Routes(m)
}

// mediaSpace is the free and total bytes of the disks the Library folders are
// on, each disk counted once.
func mediaSpace(ctx context.Context, store *database.Store) (int64, int64) {
	rows, err := store.Read().QueryContext(ctx, `SELECT path FROM library_folders`)
	if err != nil {
		return 0, 0
	}
	defer rows.Close()
	type disk struct{ free, total int64 }
	seen := map[disk]bool{}
	var free, total int64
	for rows.Next() {
		var p string
		if rows.Scan(&p) != nil {
			continue
		}
		f, t := importer.FreeSpace(p), importer.DiskSize(p)
		if f < 0 || t <= 0 || seen[disk{f, t}] {
			continue
		}
		seen[disk{f, t}] = true
		free += f
		total += t
	}
	return free, total
}

// harborGlowfinKeyLoop keeps the key Glowfin's helper reads (glowfin-key in
// the config folder) working: at start and every hour, so it is made soon
// after the owner signs up for the first time.
func harborGlowfinKeyLoop(ctx context.Context, store *database.Store, configDir string) {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		if err := accounts.HarborGlowfinKey(ctx, store, configDir); err != nil {
			log.Printf("harbor: Glowfin key: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
