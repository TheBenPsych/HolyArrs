package requestsdoor

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/HolyArrs/holyarrs/app/backend/internal/accounts"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

// Seerr's permission flags the door hands out.
const (
	permAdmin          = 2
	permManageRequests = 16
	permRequest        = 32
	permAutoApprove    = 128 | 256 | 512
	permRequestMovie   = 262144
	permRequestTV      = 524288
)

// seerrPerms is what Seerr would say a Harbor person may do: Ben (the
// owner) and admins run everything, Kids may not ask, everyone else asks
// and Ben approves.
func seerrPerms(p accounts.DoorPerson) int {
	switch {
	case p.Role == webserver.RoleOwner || p.Role == webserver.RoleAdmin:
		return permAdmin
	case p.Kid:
		return 0
	}
	n := permRequest | permRequestMovie | permRequestTV
	if slices.Contains(p.Perms, webserver.PermAutoApprove) {
		n |= permAutoApprove
	}
	if slices.Contains(p.Perms, webserver.PermApprove) {
		n |= permManageRequests
	}
	return n
}

func seerrUser(p accounts.DoorPerson) map[string]any {
	t := 2 // a local account
	if p.JellyfinID != "" {
		t = 3 // a Jellyfin account
	}
	return map[string]any{
		"id": p.ID, "displayName": p.Name, "username": p.Name, "jellyfinUsername": p.Name, "jellyfinUserId": p.JellyfinID,
		"email": "", "userType": t, "permissions": seerrPerms(p), "avatar": "", "createdAt": p.Created, "updatedAt": p.Created,
		"requestCount": 0, "movieQuotaLimit": nil, "movieQuotaDays": nil, "tvQuotaLimit": nil, "tvQuotaDays": nil,
		"settings": map[string]any{"locale": "en", "region": "", "originalLanguage": ""},
	}
}

// people reads everyone, by id.
func (d *Door) people(q *req) (map[int64]accounts.DoorPerson, []accounts.DoorPerson) {
	list, err := d.People(q.ctx)
	if err != nil {
		return map[int64]accounts.DoorPerson{}, nil
	}
	by := make(map[int64]accounts.DoorPerson, len(list))
	for _, p := range list {
		by[p.ID] = p
	}
	return by, list
}

// whoUser is the Seerr user for a Harbor id, with a bare one for anyone
// gone.
func whoUser(by map[int64]accounts.DoorPerson, id int64, name string) map[string]any {
	if p, ok := by[id]; ok {
		return seerrUser(p)
	}
	return map[string]any{"id": id, "displayName": name, "username": name, "permissions": 0, "userType": 2, "avatar": ""}
}

func (d *Door) me(q *req) {
	by, _ := d.people(q)
	writeJSON(q.w, 200, whoUser(by, q.who.UserID, q.who.Name))
}

func (d *Door) users(q *req) {
	_, list := d.people(q)
	take, _ := strconv.Atoi(q.q.Get("take"))
	skip, _ := strconv.Atoi(q.q.Get("skip"))
	if take <= 0 {
		take = 10
	}
	words := strings.ToLower(strings.TrimSpace(q.q.Get("q")))
	all := []any{}
	for _, p := range list {
		if words != "" && !strings.Contains(strings.ToLower(p.Name), words) {
			continue
		}
		all = append(all, seerrUser(p))
	}
	total := len(all)
	all = all[min(max(skip, 0), total):]
	all = all[:min(len(all), take)]
	writeJSON(q.w, 200, map[string]any{"pageInfo": pageInfo(total, take, skip/take+1), "results": all})
}

func (d *Door) user(q *req, id string) {
	by, _ := d.people(q)
	n, _ := strconv.ParseInt(id, 10, 64)
	p, ok := by[n]
	if !ok {
		fail(q, http.StatusNotFound, "No such person")
		return
	}
	writeJSON(q.w, 200, seerrUser(p))
}

func (d *Door) userMore(q *req, s []string) {
	n, _ := strconv.ParseInt(s[1], 10, 64)
	switch s[2] {
	case "quota":
		free := map[string]any{"days": 7, "limit": 0, "used": 0, "remaining": 0, "restricted": false}
		writeJSON(q.w, 200, map[string]any{"movie": free, "tv": free})
	case "settings/main":
		by, _ := d.people(q)
		name := ""
		if p, ok := by[n]; ok {
			name = p.Name
		}
		writeJSON(q.w, 200, map[string]any{"username": name, "locale": "en", "discoverRegion": "", "streamingRegion": "US", "originalLanguage": "",
			"watchlistSyncMovies": false, "watchlistSyncTv": false})
	case "requests":
		q.q.Set("requestedBy", s[1])
		d.listRequests(q)
	case "watchlist":
		writeJSON(q.w, 200, map[string]any{"page": 1, "totalPages": 1, "totalResults": 0, "results": []any{}})
	default:
		writeJSON(q.w, 200, map[string]any{})
	}
}

// importUsers links Glowfin's profiles to Harbor people. Seerr reads the
// names from Jellyfin; Harbor takes them from "people" (Glowfin's helper
// sends them). An id without a name is left alone, so nobody joins as a
// nameless stranger.
func (d *Door) importUsers(q *req) {
	if q.who.Role != webserver.RoleOwner && q.who.Role != webserver.RoleAdmin {
		fail(q, http.StatusForbidden, "Only Ben can bring people in")
		return
	}
	var body struct {
		IDs    []string `json:"jellyfinUserIds"`
		People []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Kid  bool   `json:"kid"`
		} `json:"people"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(q.w, q.r.Body, 1<<20)).Decode(&body); err != nil {
		fail(q, http.StatusBadRequest, "Send {\"jellyfinUserIds\": [...]}")
		return
	}
	named := map[string]struct {
		name string
		kid  bool
	}{}
	for _, p := range body.People {
		named[accounts.NormJellyfinID(p.ID)] = struct {
			name string
			kid  bool
		}{strings.TrimSpace(p.Name), p.Kid}
		body.IDs = append(body.IDs, p.ID)
	}
	by, list := d.people(q)
	linked := map[string]int64{}
	for _, p := range list {
		if p.JellyfinID != "" {
			linked[p.JellyfinID] = p.ID
		}
	}
	out := []any{}
	done := map[string]bool{}
	for _, raw := range body.IDs {
		jf := accounts.NormJellyfinID(raw)
		if jf == "" || done[jf] {
			continue
		}
		done[jf] = true
		if id, ok := linked[jf]; ok {
			out = append(out, whoUser(by, id, ""))
			continue
		}
		n, ok := named[jf]
		if !ok || n.name == "" {
			continue
		}
		id, err := d.Join(q.ctx, jf, n.name, n.kid)
		if err != nil {
			continue
		}
		by, _ = d.people(q)
		out = append(out, whoUser(by, id, n.name))
	}
	writeJSON(q.w, 201, out)
}
