package accounts

// Harbor only (not part of HolyArrs): the people side of the Requests door
// (harbor/requestsdoor, checklist line 17, Ben's pick 2026-12-01: Glowfin
// talks to Harbor directly). Glowfin's Requests pages ask as the person
// signed in to Glowfin; the door finds that person here by their Jellyfin
// account and acts as them, so every ask lands as their own Harbor request
// and Harbor's rules (Ben approves, Kids can't ask) apply.

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

// DoorPerson is one person as the Requests door lists them.
type DoorPerson struct {
	ID         int64
	Name       string
	Role       string // owner, admin, member
	Kid        bool   // has an age limit
	Active     bool
	JellyfinID string // without dashes, lower case; "" when not linked
	Created    string
	Perms      []webserver.Perm
}

// NormJellyfinID is a Jellyfin user id without dashes, in lower case, as
// Seerr and Jellyfin's own API both write it.
func NormJellyfinID(id string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(id), "-", ""))
}

// DoorPeople lists everyone who is not turned off for good: active people,
// and people an import brought over who have not signed in yet.
func (a *Auth) DoorPeople(ctx context.Context) ([]DoorPerson, error) {
	rows, err := a.s.Read().QueryContext(ctx, `SELECT u.id, u.name, u.role, u.state, u.perms, u.max_rating, u.created_at,
		COALESCE((SELECT l.external_id FROM user_links l WHERE l.user_id = u.id AND l.provider = ? ORDER BY l.created_at LIMIT 1), '')
		FROM users u ORDER BY u.id`, ProviderJellyfin)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DoorPerson{}
	for rows.Next() {
		var p DoorPerson
		var state, perms, maxRating, jf string
		if err := rows.Scan(&p.ID, &p.Name, &p.Role, &state, &perms, &maxRating, &p.Created, &jf); err != nil {
			return nil, err
		}
		p.Active, p.Kid, p.JellyfinID, p.Perms = state == "active", maxRating != "", NormJellyfinID(jf), parsePerms(perms)
		if state != "active" && jf == "" {
			continue // turned off and never linked: not a Glowfin profile
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// DoorCaller is who the door acts as: person id, or the owner for 0. A
// person an import brought over who never signed in is turned on here,
// the way their first Jellyfin sign-in would (Glowfin already proved the
// Jellyfin account).
func (a *Auth) DoorCaller(ctx context.Context, id int64) (webserver.Caller, error) {
	var who webserver.Caller
	if id == 0 {
		owner, _, ok := a.owner(ctx)
		if !ok {
			return who, errors.New("Harbor has no owner yet")
		}
		id = owner
	}
	perms, err := activeCaller(ctx, a.s.Read(), id, &who)
	if errors.Is(err, sql.ErrNoRows) {
		var ext, name string
		if a.s.Read().QueryRowContext(ctx, "SELECT external_id, external_name FROM user_links WHERE user_id = ? AND provider = ? LIMIT 1",
			id, ProviderJellyfin).Scan(&ext, &name) == nil {
			if _, _, jerr := a.linkedUser(ctx, ProviderJellyfin, ext, name, false, false, nil); jerr == nil {
				perms, err = activeCaller(ctx, a.s.Read(), id, &who)
			}
		}
	}
	if err != nil {
		return webserver.Caller{}, err
	}
	a.fill(&who, perms)
	who.Via = "api_key"
	who.Scopes = []string{webserver.ScopeAll}
	who.MustTwoFactor = false
	return who, nil
}

// DoorJoin links a Glowfin (Jellyfin) profile to its Harbor person and
// returns them. An existing link wins; then a person of the same name with
// no Jellyfin link yet (so Ben stays the owner); else a new member joins
// (a Kid joins with Kid limits). name may not be empty.
func (a *Auth) DoorJoin(ctx context.Context, jellyfinID, name string, kid bool) (int64, error) {
	jf := NormJellyfinID(jellyfinID)
	name = strings.TrimSpace(name)
	if jf == "" || name == "" {
		return 0, errors.New("a Jellyfin id and a name are needed")
	}
	db := a.s.Read()
	// Links may have been saved with dashes; compare without them.
	var id int64
	err := db.QueryRowContext(ctx, `SELECT user_id FROM user_links WHERE provider = ? AND lower(replace(external_id, '-', '')) = ? LIMIT 1`,
		ProviderJellyfin, jf).Scan(&id)
	if err == nil {
		var ext string
		_ = db.QueryRowContext(ctx, `SELECT external_id FROM user_links WHERE provider = ? AND user_id = ? LIMIT 1`, ProviderJellyfin, id).Scan(&ext)
		got, _, lerr := a.linkedUser(ctx, ProviderJellyfin, ext, name, true, kid, nil)
		if lerr != nil {
			return id, nil // linked but turned off: list them, asking will say why
		}
		return got, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	var same int64
	err = db.QueryRowContext(ctx, `SELECT u.id FROM users u WHERE u.name = ? COLLATE NOCASE AND u.state = 'active'
		AND NOT EXISTS (SELECT 1 FROM user_links l WHERE l.user_id = u.id AND l.provider = ?)`, name, ProviderJellyfin).Scan(&same)
	if err == nil {
		werr := a.s.WriteCore(ctx, func(tx *sql.Tx) error {
			return insertUserLink(ctx, tx, same, ProviderJellyfin, jf, truncate(name, 200), database.FormatTime(a.now()))
		})
		return same, werr
	}
	got, _, err := a.linkedUser(ctx, ProviderJellyfin, jf, name, true, kid, nil)
	return got, err
}
