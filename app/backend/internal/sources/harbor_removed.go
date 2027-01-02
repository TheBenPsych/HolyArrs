package sources

// A search site that a person removed stays removed (Ben 2027-01-02: RuTracker
// and 1337x were removed on 2026-12-27 and came back). Prowlarr puts every
// site it has into Angler again a few times a day, and an import can too. So
// the name of a removed Prowlarr site is kept, and those two leave it out.
// Connecting Prowlarr again in Settings brings them all back, as it does for
// Jackett. A site somebody adds by hand is never touched.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"slices"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
)

const harborRemovedGroup, harborRemovedKey = "links", "harbor_removed_sites"

// harborRemovedFirst are the two Ben had removed before Angler kept names.
var harborRemovedFirst = []string{"rutracker.org", "1337x"}

// harborSite is a site's name without what Prowlarr and the apps add to it.
func harborSite(name string) string {
	n := strings.ToLower(strings.TrimSpace(name))
	for _, end := range []string{" (shows)", " (movies)", " (music)", " (prowlarr)"} {
		n = strings.TrimSpace(strings.TrimSuffix(n, end))
	}
	return n
}

// harborSites are the names Prowlarr knows a Source by; none when it did not
// come from Prowlarr.
func harborSites(src domain.Source) []string {
	var out []string
	add := func(name string) {
		if n := harborSite(name); n != "" && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	for _, side := range []string{"sonarr", "radarr", "lidarr"} {
		var sent struct {
			Name string `json:"name"`
		}
		if json.Unmarshal([]byte(src.Extra["old_app_"+side]), &sent) == nil {
			add(sent.Name)
		}
	}
	if len(out) == 0 && strings.Contains(strings.ToLower(src.Name), "(prowlarr)") {
		add(src.Name)
	}
	return out
}

func harborRemovedList(ctx context.Context, q database.Querier) (names []string, kept bool, err error) {
	var v string
	err = q.QueryRowContext(ctx, "SELECT value FROM settings WHERE grp = ? AND key = ?", harborRemovedGroup, harborRemovedKey).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err == nil {
		err = json.Unmarshal([]byte(v), &names)
	}
	return names, err == nil, err
}

func harborSaveRemoved(ctx context.Context, s *database.Store, change func(names []string) []string) error {
	return s.Write(ctx, func(tx *sql.Tx) error {
		names, _, err := harborRemovedList(ctx, tx)
		if err != nil {
			return err
		}
		names = change(names)
		slices.Sort(names)
		names = slices.Compact(names)
		if names == nil {
			names = []string{}
		}
		b, _ := json.Marshal(names)
		who, _ := json.Marshal(domain.System)
		at, by := database.FormatTime(time.Now()), string(who)
		_, err = tx.ExecContext(ctx, `INSERT INTO settings (grp, key, value, created_at, created_by, updated_at, updated_by) VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (grp, key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at, updated_by = excluded.updated_by`,
			harborRemovedGroup, harborRemovedKey, string(b), at, by, at, by)
		return err
	})
}

// HarborRemoved says that a person removed the Prowlarr site of this name.
func HarborRemoved(ctx context.Context, q database.Querier, name string) bool {
	names, _, err := harborRemovedList(ctx, q)
	return err == nil && slices.Contains(names, harborSite(name))
}

// harborKeepRemoved remembers a Source a person is removing.
func harborKeepRemoved(ctx context.Context, s *database.Store, id int64) {
	var src domain.Source
	if database.Get(ctx, s.Read(), "sources", id, &src) != nil {
		return
	}
	if gone := harborSites(src); len(gone) > 0 {
		if err := harborSaveRemoved(ctx, s, func(names []string) []string { return append(names, gone...) }); err != nil {
			log.Printf("harbor: couldn't remember that %s was removed: %v", src.Name, err)
		}
	}
}

// harborForgetRemoved lets Prowlarr bring every site again.
func harborForgetRemoved(ctx context.Context, s *database.Store) {
	if names, _, err := harborRemovedList(ctx, s.Read()); err == nil && len(names) == 0 {
		return
	}
	if err := harborSaveRemoved(ctx, s, func([]string) []string { return nil }); err != nil {
		log.Printf("harbor: couldn't forget the removed search sites: %v", err)
	}
}

// HarborDropRemoved takes the first two out again, once. The names are kept
// after that, so later starts find them and do nothing.
func HarborDropRemoved(ctx context.Context, s *database.Store) error {
	if _, kept, err := harborRemovedList(ctx, s.Read()); err != nil || kept {
		return err
	}
	srcs, err := database.Select[domain.Source](ctx, s.Read(), "sources", "json_extract(extra, '$.old_app') IS NOT NULL ORDER BY id")
	if err != nil {
		return err
	}
	for _, src := range srcs {
		if !slices.ContainsFunc(harborSites(src), func(n string) bool { return slices.Contains(harborRemovedFirst, n) }) {
			continue
		}
		if err := Remove(ctx, s, src.ID); err != nil {
			return err
		}
		log.Printf("harbor: removed the search site %s again", src.Name)
	}
	return harborSaveRemoved(ctx, s, func(names []string) []string { return append(names, harborRemovedFirst...) })
}
