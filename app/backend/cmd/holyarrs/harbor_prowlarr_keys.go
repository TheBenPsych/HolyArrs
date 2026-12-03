package main

// Harbor only: when Prowlarr is linked, the Sonarr, Radarr and Lidarr sides
// usually already have the key Harbor made for Glowfin's helper
// (arr-key-<side> in the config folder). Prowlarr gets that same key, so
// nobody has to find it by hand or replace it (which would cut Glowfin off).

import (
	"context"

	"github.com/HolyArrs/holyarrs/app/backend/internal/accounts"
)

// HarborKey is the side's working key when Harbor made it, or "".
func (o oldApps) HarborKey(ctx context.Context, side string) string {
	if o.a.s.ConfigDir == "" {
		return ""
	}
	k, err := accounts.HarborArrKey(ctx, o.a.s.Store, o.a.s.ConfigDir, side)
	if err != nil {
		return ""
	}
	return k
}
