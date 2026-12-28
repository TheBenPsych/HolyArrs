package subtitles

import (
	"context"
	"database/sql"
	"log"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
)

// TurnOffClosedSites turns off subtitle sites that have shut down for good, so
// searches don't wait for them and nobody is warned about them. Anime Tosho
// stopped in 2026 (animetosho.org/about/shutdown). A copy of it at another
// address is left alone, and nothing is removed.
func TurnOffClosedSites(ctx context.Context, store *database.Store) error {
	return store.Write(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE subtitle_sites SET state = 'disabled', pause_reason = NULL, paused_until = NULL, updated_at = ?
			WHERE kind = 'animetosho' AND state != 'disabled' AND (url LIKE 'https://feed.animetosho.org%' OR url LIKE 'https://animetosho.org%')`, database.FormatTime(now()))
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err == nil && n > 0 {
			log.Printf("subtitles: Anime Tosho has shut down, so it is turned off now")
		}
		return nil
	})
}
