package database

import (
	"context"
	"database/sql"
)

// Harbor once took a HolyArrs change early that added the main migration
// 0160_source_flaresolverr.sql (a FlareSolverr address per Source). HolyArrs
// never shipped it and later used number 160 for its own
// 0160_plugin_download_types.sql. A Harbor that ran the early step has row
// 160 under the old name, so the real 160 would be skipped; this drops that
// row first so HolyArrs's 160 onward run. Its rebuild of the sources table
// also drops the old, now unused, flaresolverr_url column. A database that
// never had the early step is not touched.
var harborRetired = map[int]string{160: "0160_source_flaresolverr.sql"}

func harborFixMigrations(w *writer, label string) error {
	if label != "main" {
		return nil
	}
	return w.doUncapped(context.Background(), func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'schema_migrations'`).Scan(&n); err != nil || n == 0 {
			return err
		}
		for v, name := range harborRetired {
			if _, err := tx.Exec(`DELETE FROM schema_migrations WHERE version = ? AND name = ?`, v, name); err != nil {
				return err
			}
		}
		return nil
	})
}
