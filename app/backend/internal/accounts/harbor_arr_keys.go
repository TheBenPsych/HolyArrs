package accounts

// Harbor only (not part of HolyArrs): the keys Glowfin's helper uses to talk
// to Harbor's Radarr, Sonarr and Lidarr look-alike addresses (fixer pick 2,
// "Connect Glowfin to Harbor"). Like glowfin-key, each key is written to a
// file in Harbor's config folder (arr-key-radarr and so on), which only
// Tower can read, and Harbor hands it to the helper through the link
// answer. Nobody copies a key by hand.

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
)

// ErrArrKeyTaken says the side already has a key made by a person (for
// Prowlarr, say), which Harbor won't replace by itself.
var ErrArrKeyTaken = errors.New("this side already has a key someone made in Settings")

// HarborArrKey makes sure configDir/arr-key-<side> holds the side's
// working key and returns it. A side with a key Harbor didn't make is left
// alone (ErrArrKeyTaken).
func HarborArrKey(ctx context.Context, s *database.Store, configDir, side string) (string, error) {
	if s == nil || configDir == "" {
		return "", errors.New("no config folder")
	}
	if ArrSide("/"+side+"/") != side {
		return "", ErrNoArrSide
	}
	file := filepath.Join(configDir, "arr-key-"+side)
	var hash string
	err := s.Read().QueryRowContext(ctx, "SELECT hash FROM compat_keys WHERE side = ?", side).Scan(&hash)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	if b, rerr := os.ReadFile(file); rerr == nil {
		if k := strings.TrimSpace(string(b)); k != "" && hash == sum(k) {
			return k, nil
		}
	}
	if hash != "" {
		return "", ErrArrKeyTaken
	}
	var owner int64
	if err := s.Read().QueryRowContext(ctx, "SELECT id FROM users WHERE role = 'owner' AND state = 'active' ORDER BY id LIMIT 1").Scan(&owner); err != nil {
		return "", errors.New("Harbor has no owner yet")
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	k := hex.EncodeToString(b)
	by, _ := json.Marshal(domain.System)
	now := database.FormatTime(time.Now())
	err = s.WriteCore(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO compat_keys(side, created_at, created_by, owner_user_id, hash, hint) VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT (side) DO NOTHING`, side, now, string(by), owner, sum(k), k[len(k)-4:])
		return err
	})
	if err != nil {
		return "", err
	}
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, []byte(k+"\n"), 0o600); err != nil {
		return "", err
	}
	return k, os.Rename(tmp, file)
}
