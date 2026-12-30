package migrate

import "context"

// Harbor: two limits of the first import that got in the way of the
// switch-over (2026-12-30).

// harborLimit lifts the cap for the long lists. At 2,000 the rest of Seerr's
// 2,421 requests never came over, however often the import ran, because the
// first 2,000 took the room again each time.
func harborLimit(group string, limit int) int {
	if group == GroupRequests || group == GroupTurnedDown {
		return MaxPlanTitles
	}
	return limit
}

// harborSelf says the app at src is Harbor itself. Seerr sends movies here
// once Radarr has moved, and its settings then name Harbor as "Radarr":
// reading that brings Harbor's own rules in a second time.
func harborSelf(ctx context.Context, src Source) bool {
	c, err := arrReader{kind: src.Kind}.client(src)
	if err != nil {
		return false
	}
	var st struct {
		Author string `json:"packageAuthor"`
	}
	return c.getJSON(ctx, "/api/v3/system/status", nil, &st) == nil && st.Author == "HolyArrs"
}
