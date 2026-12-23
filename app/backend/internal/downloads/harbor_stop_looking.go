package downloads

import (
	"context"
	"encoding/json"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/library"
)

// stopLooking is the second half of "Stop looking" on Harbor's Downloads
// page: once the download is gone, its movie is no longer followed. The page
// used to ask for this in a call of its own, and closing the page in between
// left Harbor looking for the movie again (issue check 2026-12-23, pick 6).
// Shows and artists stay followed: only this one copy was turned down.
func (a *Web) stopLooking(ctx context.Context, d domain.Download, by domain.Actor) error {
	if a.Library == nil {
		return nil
	}
	// The page may already be closed: what was asked is still finished.
	ctx = context.WithoutCancel(ctx)
	slots, err := json.Marshal(d.SlotIDs)
	if err != nil {
		return err
	}
	rows, err := a.Store.Read().QueryContext(ctx, `SELECT DISTINCT t.id FROM titles t
		JOIN items i ON i.title_id = t.id JOIN slots s ON s.item_id = i.id
		WHERE s.id IN (SELECT value FROM json_each(?)) AND t.kind = 'movie' AND t.state != 'removed'`, string(slots))
	if err != nil {
		return err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	off := false
	for _, id := range ids {
		if _, err := a.Library.Edit(ctx, id, library.TitleChange{KeepUpToDate: &off}, false, by); err != nil {
			return err
		}
	}
	return nil
}
