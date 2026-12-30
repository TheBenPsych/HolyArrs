package migrate

import (
	"log/slog"
	"strings"

	"github.com/HolyArrs/holyarrs/app/backend/internal/library"
)

// Harbor: an old app can hold a title that is also on its own exclusions
// list, because someone added it again after removing it. The title wins.
// Without this the first import keeps the title off for good, and the old
// app can never move (King of the Hill, 2026-12-29).

const harborExcluded = "imported from the old app's exclusions"

// harborUnexclude takes a title the old app still has off the Never-add
// list. Only entries an import put there: one a person made here stays.
func (r *run) harborUnexclude(t *TitlePlan) {
	if r.dry {
		return
	}
	ids := map[string]string{}
	switch t.Kind {
	case "movie":
		ids["tmdb"] = strings.TrimPrefix(t.ID, "tmdb:")
	case "show":
		for _, k := range []string{"tvdb", "tmdb", "imdb"} {
			ids[k] = t.IDs[k]
		}
	case "artist":
		ids["musicbrainz"] = strings.TrimPrefix(t.ID, "mbid:")
	}
	for k, v := range ids {
		if v == "" {
			continue
		}
		id := r.id("SELECT id FROM never_add WHERE kind = ? AND reason = ? AND json_extract(source_ids, '$."+k+"') = ?", t.Kind, harborExcluded, v)
		if id == 0 {
			continue
		}
		if err := library.RemoveNeverAdd(r.ctx, r.m.Store, id); err != nil {
			slog.Warn("harbor: couldn't take a title off the Never-add list", "id", id, "error", err)
		}
	}
}

// harborHere says the excluded title is in the Library, so it isn't put on
// the Never-add list beside itself.
func (r *run) harborHere(n *NeverAddPlan) bool {
	db := r.m.Store.Read()
	var id int64
	switch n.Kind {
	case "movie":
		id, _ = library.TitleByTMDB(r.ctx, db, n.IDs["tmdb"])
	case "show":
		id, _ = library.ShowByIDs(r.ctx, db, n.IDs)
	case "artist":
		id, _ = library.ArtistByMBID(r.ctx, db, n.IDs["musicbrainz"])
	}
	return id != 0
}
