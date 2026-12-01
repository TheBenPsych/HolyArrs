package health

// Harbor only (not part of HolyArrs): two small Home pieces Ben picked on
// 2026-11-30 that were left for the leftovers round.
//
//   - The six Home tiles are chosen in Settings (Appearance) and kept here,
//     so every computer and phone shows the same six.
//   - "New seasons Harbor added for you": seasons a refresh found on a show
//     Harbor already follows, and started getting by itself because the show
//     takes new seasons. Undo on Home stops that season (the season switch on
//     the show page, PUT /titles/{id}/seasons/{n}).

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

const harborGroup, harborTilesKey = "harbor", "home_tiles"

// harborTileIDs are the tiles Home knows (lib/harbor/home.ts TILE_NAMES).
var harborTileIDs = map[string]bool{
	"cpu": true, "arc": true, "memory": true, "watching": true, "space": true,
	"power": true, "busy": true, "speed": true, "coming": true, "waiting": true,
}

// cleanTiles keeps six known, different tiles, or nil.
func cleanTiles(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, t := range in {
		if harborTileIDs[t] && !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	if len(out) != 6 {
		return nil
	}
	return out
}

func (h *Handlers) harborGetTiles(w http.ResponseWriter, r *http.Request) {
	var tiles []string
	if raw, found, err := database.SettingFound(r.Context(), h.Store.Read(), harborGroup, harborTilesKey); err == nil && found {
		_ = json.Unmarshal([]byte(raw), &tiles)
	}
	webserver.WriteJSON(w, http.StatusOK, map[string]any{"tiles": cleanTiles(tiles)})
}

func (h *Handlers) harborPutTiles(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Tiles []string `json:"tiles"`
	}
	if !webserver.Decode(w, r, &in, `send {"tiles": [six of cpu, arc, memory, watching, space, power, busy, speed, coming, waiting]}, or {"tiles": []} for the usual six`) {
		return
	}
	tiles := cleanTiles(in.Tiles)
	if len(in.Tiles) > 0 && tiles == nil {
		webserver.Fail(w, http.StatusBadRequest, "Pick exactly six different tiles.")
		return
	}
	raw := "[]"
	if tiles != nil {
		b, _ := json.Marshal(tiles)
		raw = string(b)
	}
	ctx := r.Context()
	if err := h.Store.Write(ctx, func(tx *sql.Tx) error {
		return database.PutSetting(tx, harborGroup, harborTilesKey, raw, webserver.Actor(ctx), time.Now())
	}); err != nil {
		webserver.Internal(w, "harbor tiles", err)
		return
	}
	webserver.WriteJSON(w, http.StatusOK, map[string]any{"tiles": tiles})
}

// HarborNewSeason is one season Harbor started getting by itself.
type HarborNewSeason struct {
	TitleID int64  `json:"title_id"`
	Name    string `json:"name"`
	Art     string `json:"art,omitempty"`
	Season  int    `json:"season"`
	Label   string `json:"label"`
	AddedAt string `json:"added_at"`
}

// newSeasonDays is how long a season stays on the card.
const newSeasonDays = 14

func (h *Handlers) harborNewSeasons(w http.ResponseWriter, r *http.Request) {
	now := h.Engine.now()
	from := database.FormatTime(now.Add(-newSeasonDays * 24 * time.Hour))
	// A season counts when it was found at least a day after the show was
	// added (so a show added today with all its seasons is not "new seasons"),
	// it is a real season (not Specials), and it is still being got.
	rows, err := h.Store.Read().QueryContext(r.Context(), `
		SELECT t.id, t.name, COALESCE(t.artwork, '[]'), p.number, p.name, p.created_at, t.created_at
		FROM parts p JOIN titles t ON t.id = p.title_id
		WHERE p.kind = 'season' AND p.number > 0 AND p.keep_up_to_date = 1 AND p.dropped_at IS NULL
		  AND t.kind = 'show' AND t.state != 'removed' AND p.created_at >= ?
		ORDER BY p.created_at DESC LIMIT 60`, from)
	if err != nil {
		webserver.Internal(w, "harbor new seasons", err)
		return
	}
	defer rows.Close()
	out := []HarborNewSeason{}
	for rows.Next() {
		var s HarborNewSeason
		var art, partAt, titleAt string
		if err := rows.Scan(&s.TitleID, &s.Name, &art, &s.Season, &s.Label, &partAt, &titleAt); err != nil {
			webserver.Internal(w, "harbor new seasons", err)
			return
		}
		if !foundLater(titleAt, partAt) {
			continue
		}
		var arts []string
		if json.Unmarshal([]byte(art), &arts) == nil && len(arts) > 0 {
			s.Art = arts[0]
		}
		s.AddedAt = partAt
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		webserver.Internal(w, "harbor new seasons", err)
		return
	}
	webserver.WriteJSON(w, http.StatusOK, map[string]any{"seasons": out})
}

// foundLater says whether a season was found at least a day after its show
// was added.
func foundLater(titleAt, partAt string) bool {
	t, err1 := time.Parse(database.TimeLayout, titleAt)
	p, err2 := time.Parse(database.TimeLayout, partAt)
	if err1 != nil || err2 != nil {
		return false
	}
	return p.Sub(t) >= 24*time.Hour
}
