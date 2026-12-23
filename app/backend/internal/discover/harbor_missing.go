package discover

// Harbor: the Missing page (redesign 3, part 2; Ben approved batch 3 on
// 2026-11-30). One list for every kind, in three tabs:
//
//   - missing: out already, followed, and not here (or the download failed)
//   - specials: the same, for Season 0 (Ben 2026-12-15: story specials are
//     hunted on every show, so they crowded out the real missing episodes)
//   - better:  here, but below the quality rule, so Harbor still upgrades it
//   - waiting: followed, but not out yet
//
// Each row is one title with what is missing ("S2 E9, E10", "Homework"),
// when it came out, when Harbor last looked and why that look found nothing.
// It only reads; nothing here changes anything.

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

// HarborMissingRow is one title on the Missing page.
type HarborMissingRow struct {
	TitleID int64  `json:"title_id"`
	Tab     string `json:"tab"`
	// What is missing, in plain words: "S2 E9, E10", "Specials 3, 4", "Homework (1997)".
	What  string `json:"what"`
	Count int    `json:"count"`
	// The earliest air or release date among the missing items, when known.
	AiredAt string `json:"aired_at,omitempty"`
	// When Harbor last looked for any of them, and when it looks next.
	LastLook string `json:"last_look,omitempty"`
	NextLook string `json:"next_look,omitempty"`
	// Why the last look found nothing, as HolyArrs wrote it.
	Reason string `json:"reason,omitempty"`
	Failed bool   `json:"failed,omitempty"`
}

// harborMissingItem is one slot row from the database.
type harborMissingItem struct {
	titleID  int64
	itemKind string
	season   int
	episode  int
	hasNums  bool
	name     string
	partName string
	partDate string
	airDate  string
	searched string
	state    string
	reason   string
	nextTry  string
}

func harborTab(state string) string {
	switch state {
	case "wanted", "failed", "stalled":
		return "missing"
	case "better_wanted":
		return "better"
	case "not_out_yet":
		return "waiting"
	}
	return ""
}

// harborEpisodeWords joins episode numbers by season: "S2 E9, E10 · S3 E1".
func harborEpisodeWords(its []harborMissingItem) string {
	bySeason := map[int][]int{}
	seasons := []int{}
	for _, it := range its {
		if _, ok := bySeason[it.season]; !ok {
			seasons = append(seasons, it.season)
		}
		bySeason[it.season] = append(bySeason[it.season], it.episode)
	}
	sort.Ints(seasons)
	parts := []string{}
	for _, s := range seasons {
		eps := bySeason[s]
		sort.Ints(eps)
		words := make([]string, 0, len(eps))
		for i, e := range eps {
			if i == 4 && len(eps) > 5 {
				words = append(words, fmt.Sprintf("and %d more", len(eps)-4))
				break
			}
			if s == 0 {
				words = append(words, fmt.Sprintf("%d", e))
			} else {
				words = append(words, fmt.Sprintf("E%d", e))
			}
		}
		if s == 0 {
			parts = append(parts, "Specials "+strings.Join(words, ", "))
		} else {
			parts = append(parts, fmt.Sprintf("S%d %s", s, strings.Join(words, ", ")))
		}
	}
	if len(parts) > 3 {
		return strings.Join(parts[:3], " · ") + fmt.Sprintf(" · %d more seasons", len(parts)-3)
	}
	return strings.Join(parts, " · ")
}

// harborMissingRows groups slot rows into one row per title and tab. Pure.
func harborMissingRows(items []harborMissingItem) []HarborMissingRow {
	type key struct {
		id  int64
		tab string
	}
	groups := map[key][]harborMissingItem{}
	order := []key{}
	for _, it := range items {
		tab := harborTab(it.state)
		if tab == "" {
			continue
		}
		if tab == "missing" && it.itemKind == "episode" && it.hasNums && it.season == 0 {
			tab = "specials"
		}
		k := key{it.titleID, tab}
		if _, ok := groups[k]; !ok {
			order = append(order, k)
		}
		groups[k] = append(groups[k], it)
	}
	out := make([]HarborMissingRow, 0, len(order))
	for _, k := range order {
		its := groups[k]
		row := HarborMissingRow{TitleID: k.id, Tab: k.tab}
		eps := []harborMissingItem{}
		albums := []string{}
		seenAlbum := map[string]bool{}
		for _, it := range its {
			if it.itemKind == "episode" && it.hasNums {
				eps = append(eps, it)
			}
			if it.itemKind == "track" && it.partName != "" && !seenAlbum[it.partName] {
				seenAlbum[it.partName] = true
				name := it.partName
				if len(it.partDate) >= 4 {
					name += " (" + it.partDate[:4] + ")"
				}
				albums = append(albums, name)
			}
			at := it.airDate
			if at == "" {
				at = it.partDate
			}
			if at != "" && (row.AiredAt == "" || at < row.AiredAt) {
				row.AiredAt = at
			}
			if it.searched > row.LastLook {
				row.LastLook = it.searched
			}
			if it.nextTry != "" && (row.NextLook == "" || it.nextTry < row.NextLook) {
				row.NextLook = it.nextTry
			}
			if it.reason != "" && row.Reason == "" {
				row.Reason = it.reason
			}
			if it.state == "failed" || it.state == "stalled" {
				row.Failed = true
			}
		}
		switch {
		case len(eps) > 0:
			row.What = harborEpisodeWords(eps)
			row.Count = len(eps)
		case len(albums) > 0:
			if len(albums) > 3 {
				row.What = strings.Join(albums[:3], ", ") + fmt.Sprintf(" and %d more", len(albums)-3)
			} else {
				row.What = strings.Join(albums, ", ")
			}
			row.Count = len(albums)
		default:
			row.Count = 1
		}
		out = append(out, row)
	}
	// Newest out first: what came out most recently is most likely to turn up.
	sort.SliceStable(out, func(i, j int) bool { return out[i].AiredAt > out[j].AiredAt })
	return out
}

// harborBetterMost is how many better copies the page lists at most. What is
// missing, special or not out yet is always listed in full: they used to
// share one limit, and thousands of better copies pushed the newest titles
// out of the list (issue check 2026-12-23, pick 7).
const harborBetterMost = 20000

func (h *Handlers) harborMissing(w http.ResponseWriter, r *http.Request) {
	items, err := harborMissingItems(r.Context(), h.Store.Read(), "'wanted', 'failed', 'stalled', 'not_out_yet'", 0)
	if err != nil {
		webserver.Internal(w, "discover", err)
		return
	}
	better, err := harborMissingItems(r.Context(), h.Store.Read(), "'better_wanted'", harborBetterMost+1)
	if err != nil {
		webserver.Internal(w, "discover", err)
		return
	}
	cut := len(better) > harborBetterMost
	if cut {
		better = better[:harborBetterMost]
	}
	webserver.WriteJSON(w, http.StatusOK, map[string]any{"rows": harborMissingRows(append(items, better...)), "better_cut": cut})
}

// harborMissingItems reads the followed slots in these states, the newest
// titles first (most 0 = all of them).
func harborMissingItems(ctx context.Context, db *sql.DB, states string, most int) ([]harborMissingItem, error) {
	limit := ""
	if most > 0 {
		limit = fmt.Sprintf(" LIMIT %d", most)
	}
	rows, err := db.QueryContext(ctx, `SELECT t.id, i.kind, COALESCE(i.numbers, '{}'), COALESCE(i.name, ''),
			COALESCE(p.name, ''), COALESCE(p.release_date, ''), COALESCE(i.air_date, ''), COALESCE(i.last_searched_at, ''),
			s.state, COALESCE(s.last_reason, ''), COALESCE(s.next_try_at, '')
		FROM slots s
		JOIN items i ON i.id = s.item_id
		JOIN titles t ON t.id = i.title_id
		JOIN versions v ON v.id = s.version_id
		LEFT JOIN parts p ON p.id = i.part_id
		WHERE s.state IN (`+states+`)
			AND t.state != 'removed' AND t.keep_up_to_date = 1
			AND i.keep_up_to_date = 1 AND COALESCE(s.keep_up_to_date, v.keep_up_to_date) = 1
			AND COALESCE(p.keep_up_to_date, 1) = 1
		ORDER BY t.id DESC`+limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []harborMissingItem{}
	for rows.Next() {
		var it harborMissingItem
		var nums string
		if err := rows.Scan(&it.titleID, &it.itemKind, &nums, &it.name, &it.partName, &it.partDate, &it.airDate, &it.searched, &it.state, &it.reason, &it.nextTry); err != nil {
			return nil, err
		}
		var n struct {
			Season  *int `json:"season"`
			Episode *int `json:"episode"`
		}
		if json.Unmarshal([]byte(nums), &n) == nil && n.Season != nil && n.Episode != nil {
			it.season, it.episode, it.hasNums = *n.Season, *n.Episode, true
		}
		items = append(items, it)
	}
	return items, rows.Err()
}
