package accounts

// Harbor only (not part of HolyArrs): a key for Glowfin (redesign 3, part 6;
// Ben's pick 2026-11-30: Harbor on the TV inside Glowfin's Server page).
//
// Glowfin's helper runs on Tower next to Harbor. So that it can read Home's
// Tower line, tiles, requests and downloads, and approve or turn down a
// request from the TV remote, Harbor makes one API key for the owner,
// labelled "Glowfin (made by Harbor)", and writes it to glowfin-key in its
// own config folder. Only Tower can read that folder. The helper reads the
// file; nobody has to copy a key by hand. A missing or unknown file makes a
// new key and removes the old one.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

// HarborGlowfinKeyFile is the key's file name in Harbor's config folder.
const HarborGlowfinKeyFile = "glowfin-key"

const harborGlowfinLabel = "Glowfin (made by Harbor)"

// HarborGlowfinKey makes sure configDir/glowfin-key holds a working key.
// It does nothing until there is an owner; call it again later (hourly).
func HarborGlowfinKey(ctx context.Context, s *database.Store, configDir string) error {
	if s == nil || configDir == "" {
		return nil
	}
	file := filepath.Join(configDir, HarborGlowfinKeyFile)
	var owner int64
	err := s.Read().QueryRowContext(ctx, "SELECT id FROM users WHERE role = 'owner' AND state = 'active' ORDER BY id LIMIT 1").Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if b, err := os.ReadFile(file); err == nil {
		k := strings.TrimSpace(string(b))
		var n int
		if strings.HasPrefix(k, keyPrefix) && s.Read().QueryRowContext(ctx,
			"SELECT count(*) FROM api_keys WHERE hash = ? AND owner_user_id = ?", sum(k), owner).Scan(&n) == nil && n == 1 {
			return nil // still good
		}
	}
	k := keyPrefix + token(32)
	scopes, _ := json.Marshal([]string{webserver.ScopeAll})
	now := database.FormatTime(time.Now())
	actor, _ := json.Marshal(domain.System)
	err = s.WriteCore(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM api_keys WHERE label = ? AND owner_user_id = ?", harborGlowfinLabel, owner); err != nil {
			return err
		}
		_, err := insertKey(ctx, tx, now, string(actor), owner, harborGlowfinLabel, string(scopes), "", sum(k), k[len(k)-4:])
		return err
	})
	if err != nil {
		return err
	}
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, []byte(k+"\n"), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}
