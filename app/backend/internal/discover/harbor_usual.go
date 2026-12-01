package discover

// Harbor: "when Harbor usually gets it" for the Calendar (redesign 3,
// part 4; Ben approved batch 5 on 2026-11-30).
//
// For each show asked about, it looks at the last episodes Harbor brought in
// and how long after their air time each one arrived. The middle of those
// waits is the show's usual wait, so the Calendar can say "Gets it at 9 PM"
// next to an episode that has not aired yet. Untimed episodes (only the day
// is known) are measured from the start of their air day in UTC, which is
// exactly where the Calendar places them too, so the sum lands right.
//
// Only reads; nothing here changes anything.

import (
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

// HarborUsual is one title's usual wait from air time to arrival.
type HarborUsual struct {
	TitleID int64 `json:"title_id"`
	// Minutes from the episode's air time (or the start of its air day in
	// UTC when only the day is known) to when it arrived.
	DelayMin int `json:"delay_min"`
	// How many episodes the wait is worked out from.
	Samples int `json:"samples"`
}

// harborUsualSample is one episode that arrived: its air anchor and when it came.
type harborUsualSample struct {
	titleID int64
	anchor  time.Time
	arrived time.Time
}

const (
	// harborUsualMin is the fewest arrivals that make a pattern.
	harborUsualMin = 2
	// harborUsualKeep is how many recent arrivals per title count.
	harborUsualKeep = 12
	// Waits outside this window are old seasons fetched later or early
	// leaks, not the show's weekly pattern.
	harborUsualFloor = -12 * time.Hour
	harborUsualCeil  = 14 * 24 * time.Hour
)

// harborUsualTimes works out each title's usual wait. Samples come newest
// first; only the newest harborUsualKeep in range count. Pure.
func harborUsualTimes(samples []harborUsualSample) []HarborUsual {
	waits := map[int64][]time.Duration{}
	order := []int64{}
	for _, s := range samples {
		d := s.arrived.Sub(s.anchor)
		if d < harborUsualFloor || d > harborUsualCeil {
			continue
		}
		if _, ok := waits[s.titleID]; !ok {
			order = append(order, s.titleID)
		}
		if len(waits[s.titleID]) < harborUsualKeep {
			waits[s.titleID] = append(waits[s.titleID], d)
		}
	}
	out := make([]HarborUsual, 0, len(order))
	for _, id := range order {
		w := waits[id]
		if len(w) < harborUsualMin {
			continue
		}
		sort.Slice(w, func(i, j int) bool { return w[i] < w[j] })
		mid := w[len(w)/2]
		if len(w)%2 == 0 {
			mid = (w[len(w)/2-1] + w[len(w)/2]) / 2
		}
		out = append(out, HarborUsual{TitleID: id, DelayMin: int(mid / time.Minute), Samples: len(w)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].TitleID < out[j].TitleID })
	return out
}

// harborAirAnchor is the time an episode's wait is measured from: its air
// time when known, else the start of its air day in UTC.
func harborAirAnchor(airDate, airDay string, timed bool) (time.Time, bool) {
	if timed && airDate != "" {
		if t, err := time.Parse(time.RFC3339Nano, airDate); err == nil {
			return t.UTC(), true
		}
	}
	if len(airDay) >= 10 {
		if t, err := time.Parse("2006-01-02", airDay[:10]); err == nil {
			return t, true
		}
	}
	if airDate != "" {
		// Untimed air_date is the end of the day: step back into it.
		if t, err := time.Parse(time.RFC3339Nano, airDate); err == nil {
			d := t.UTC().Add(-time.Second)
			return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC), true
		}
	}
	return time.Time{}, false
}

func (h *Handlers) harborUsual(w http.ResponseWriter, r *http.Request) {
	ids := []int64{}
	for _, s := range strings.Split(r.URL.Query().Get("titles"), ",") {
		if id, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64); err == nil && id > 0 {
			ids = append(ids, id)
		}
		if len(ids) >= 300 {
			break
		}
	}
	if len(ids) == 0 {
		webserver.WriteJSON(w, http.StatusOK, map[string]any{"times": []HarborUsual{}})
		return
	}
	marks := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	// The newest arrivals of these titles, from the History database.
	evs, err := h.Store.ReadEvents().QueryContext(r.Context(), `SELECT title_id, slot_id, at FROM events
		WHERE kind IN ('import_done', 'import_partly_done') AND slot_id IS NOT NULL AND title_id IN (`+marks+`)
		ORDER BY at DESC LIMIT 5000`, args...)
	if err != nil {
		webserver.Internal(w, "discover", err)
		return
	}
	type arrival struct {
		titleID int64
		at      time.Time
	}
	bySlot := map[int64]arrival{}
	slots := []int64{}
	for evs.Next() {
		var tid, sid int64
		var at string
		if err := evs.Scan(&tid, &sid, &at); err != nil {
			_ = evs.Close()
			webserver.Internal(w, "discover", err)
			return
		}
		t, err := time.Parse(time.RFC3339Nano, at)
		if err != nil {
			continue
		}
		// Newest first: keep the first (newest) arrival of each slot only if
		// an older one is not there; an upgrade later must not move the wait.
		if _, seen := bySlot[sid]; !seen {
			slots = append(slots, sid)
		}
		bySlot[sid] = arrival{tid, t} // older rows overwrite: the first time it came
	}
	if err := evs.Close(); err != nil {
		webserver.Internal(w, "discover", err)
		return
	}
	samples := []harborUsualSample{}
	for start := 0; start < len(slots); start += 500 {
		end := min(start+500, len(slots))
		part := slots[start:end]
		m := strings.TrimSuffix(strings.Repeat("?,", len(part)), ",")
		a := make([]any, len(part))
		for i, s := range part {
			a[i] = s
		}
		rows, err := h.Store.Read().QueryContext(r.Context(), `SELECT s.id, COALESCE(i.air_date, ''), COALESCE(i.air_day, ''), i.air_timed
			FROM slots s JOIN items i ON i.id = s.item_id
			WHERE i.kind = 'episode' AND s.id IN (`+m+`)`, a...)
		if err != nil {
			webserver.Internal(w, "discover", err)
			return
		}
		anchors := map[int64]time.Time{}
		for rows.Next() {
			var sid int64
			var airDate, airDay string
			var timed bool
			if err := rows.Scan(&sid, &airDate, &airDay, &timed); err != nil {
				_ = rows.Close()
				webserver.Internal(w, "discover", err)
				return
			}
			if t, ok := harborAirAnchor(airDate, airDay, timed); ok {
				anchors[sid] = t
			}
		}
		if err := rows.Close(); err != nil {
			webserver.Internal(w, "discover", err)
			return
		}
		for _, sid := range part {
			if an, ok := anchors[sid]; ok {
				a := bySlot[sid]
				samples = append(samples, harborUsualSample{titleID: a.titleID, anchor: an, arrived: a.at})
			}
		}
	}
	// Newest arrivals first, so each title keeps its latest pattern.
	sort.SliceStable(samples, func(i, j int) bool { return samples[i].arrived.After(samples[j].arrived) })
	webserver.WriteJSON(w, http.StatusOK, map[string]any{"times": harborUsualTimes(samples)})
}
