package requestsdoor

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/HolyArrs/holyarrs/app/backend/internal/accounts"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

// Seerr's request states.
const (
	reqPending   = 1
	reqApproved  = 2
	reqDeclined  = 3
	reqFailed    = 4
	reqCompleted = 5
)

// ask is a Harbor request as its own API sends it (the parts the door uses).
type ask struct {
	ID      int64  `json:"id"`
	Kind    string `json:"kind"`
	TMDBID  string `json:"tmdb_id"`
	Seasons []int  `json:"seasons"`
	FourK   bool   `json:"four_k"`
	Name    string `json:"name"`
	State   string `json:"state"`
	TitleID *int64 `json:"title_id"`
	AskedBy struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	} `json:"asked_by"`
	AskedAt   string `json:"asked_at"`
	DecidedBy *struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	} `json:"decided_by"`
	DecidedAt   *string `json:"decided_at"`
	Note        string  `json:"note"`
	Problem     string  `json:"problem"`
	Adding      bool    `json:"adding"`
	AvailableAt *string `json:"available_at"`
}

func (a ask) failed() bool {
	return a.State == "approved" && !a.Adding && (a.TitleID == nil || a.Problem != "")
}

func (a ask) seerrStatus() int {
	switch a.State {
	case "asked":
		return reqPending
	case "turned_down":
		return reqDeclined
	case "available":
		return reqCompleted
	}
	if a.failed() {
		return reqFailed
	}
	return reqApproved
}

func (a ask) mediaKind() string {
	if a.Kind == "show" {
		return "tv"
	}
	return a.Kind
}

// request turns a Harbor ask into a Seerr request.
func (d *Door) request(a ask, by map[int64]accounts.DoorPerson, media map[mkey]*mediaRow) map[string]any {
	k := mkey{a.mediaKind(), a.TMDBID}
	tmdb, _ := strconv.ParseInt(a.TMDBID, 10, 64)
	mi := media[k].info(k)
	if mi == nil {
		mi = map[string]any{"id": 0, "tmdbId": tmdb, "mediaType": k.kind, "status": mediaUnknown, "status4k": mediaUnknown, "seasons": []any{}, "requests": []any{}}
	}
	if a.State == "available" {
		mi["status"] = mediaAvailable
	}
	seasons := []any{}
	for _, n := range a.Seasons {
		seasons = append(seasons, map[string]any{"id": n, "seasonNumber": n, "status": a.seerrStatus()})
	}
	updated := a.AskedAt
	if a.DecidedAt != nil {
		updated = *a.DecidedAt
	}
	out := map[string]any{
		"id": a.ID, "status": a.seerrStatus(), "media": mi, "createdAt": a.AskedAt, "updatedAt": updated,
		"requestedBy": whoUser(by, a.AskedBy.ID, a.AskedBy.Name), "modifiedBy": nil, "is4k": a.FourK,
		"serverId": 0, "profileId": 0, "rootFolder": "", "type": k.kind, "seasons": seasons, "seasonCount": len(a.Seasons),
		// Harbor's own words, for Glowfin's "why".
		"harborName": a.Name, "harborNote": a.Note, "harborProblem": a.Problem,
	}
	if a.DecidedBy != nil {
		out["modifiedBy"] = whoUser(by, a.DecidedBy.ID, a.DecidedBy.Name)
	}
	return out
}

// asks reads every ask the person may see (all of them for Ben).
func (d *Door) asks(q *req) ([]ask, bool) {
	all := []ask{}
	for off := 0; off < 20000; off += 500 {
		code, b := d.call(q, http.MethodGet, "/api/v1/asks?limit=500&offset="+strconv.Itoa(off), nil)
		if code != 200 {
			fail(q, http.StatusBadGateway, harborError(b, "Angler couldn't list requests"))
			return nil, false
		}
		var out struct {
			Asks  []ask `json:"asks"`
			Total int   `json:"total"`
		}
		if json.Unmarshal(b, &out) != nil {
			fail(q, http.StatusBadGateway, "Angler sent an odd list")
			return nil, false
		}
		for _, a := range out.Asks {
			if a.Kind == "movie" || a.Kind == "show" {
				all = append(all, a)
			}
		}
		if off+len(out.Asks) >= out.Total || len(out.Asks) == 0 {
			break
		}
	}
	return all, true
}

func (d *Door) requests(q *req, list []ask) []any {
	by, _ := d.people(q)
	keys := make([]mkey, 0, len(list))
	for _, a := range list {
		keys = append(keys, mkey{a.mediaKind(), a.TMDBID})
	}
	media := d.lookup(q.ctx, keys)
	out := make([]any, 0, len(list))
	for _, a := range list {
		out = append(out, d.request(a, by, media))
	}
	return out
}

// keep says whether an ask passes Seerr's list filter.
func keep(a ask, filter string) bool {
	switch filter {
	case "pending":
		return a.State == "asked"
	case "approved", "processing":
		return a.State == "approved" && !a.failed()
	case "available", "completed":
		return a.State == "available"
	case "unavailable":
		return a.State == "asked" || a.State == "approved"
	case "failed":
		return a.failed()
	case "declined":
		return a.State == "turned_down"
	case "deleted":
		return false
	}
	return true
}

func (d *Door) listRequests(q *req) {
	list, ok := d.asks(q)
	if !ok {
		return
	}
	filter := q.q.Get("filter")
	by := int64(0)
	if v := q.q.Get("requestedBy"); v != "" {
		by, _ = strconv.ParseInt(v, 10, 64)
	}
	kind := q.q.Get("mediaType")
	kept := list[:0]
	for _, a := range list {
		if !keep(a, filter) || (by != 0 && a.AskedBy.ID != by) || (kind != "" && kind != "all" && a.mediaKind() != kind) {
			continue
		}
		kept = append(kept, a)
	}
	changed := func(a ask) string {
		if a.DecidedAt != nil {
			return *a.DecidedAt
		}
		return a.AskedAt
	}
	switch q.q.Get("sort") {
	case "modified", "updated":
		sort.SliceStable(kept, func(i, j int) bool { return changed(kept[i]) > changed(kept[j]) })
	default:
		sort.SliceStable(kept, func(i, j int) bool { return kept[i].AskedAt > kept[j].AskedAt })
	}
	if q.q.Get("sortDirection") == "asc" {
		for i, j := 0, len(kept)-1; i < j; i, j = i+1, j-1 {
			kept[i], kept[j] = kept[j], kept[i]
		}
	}
	take, _ := strconv.Atoi(q.q.Get("take"))
	skip, _ := strconv.Atoi(q.q.Get("skip"))
	if take <= 0 {
		take = 10
	}
	total := len(kept)
	kept = kept[min(max(skip, 0), total):]
	kept = kept[:min(len(kept), take)]
	writeJSON(q.w, 200, map[string]any{"pageInfo": pageInfo(total, take, skip/take+1), "results": d.requests(q, kept)})
}

func (d *Door) countRequests(q *req) {
	list, ok := d.asks(q)
	if !ok {
		return
	}
	c := map[string]int{"total": len(list), "movie": 0, "tv": 0, "pending": 0, "approved": 0, "declined": 0, "processing": 0, "available": 0, "completed": 0, "failed": 0}
	for _, a := range list {
		c[a.mediaKind()]++
		switch {
		case a.State == "asked":
			c["pending"]++
		case a.State == "turned_down":
			c["declined"]++
		case a.State == "available":
			c["available"]++
			c["completed"]++
		case a.failed():
			c["failed"]++
		default:
			c["approved"]++
			c["processing"]++
		}
	}
	writeJSON(q.w, 200, c)
}

// mayDecide says whether the person approves other people's asks.
func mayDecide(who webserver.Caller) bool {
	return who.Role == webserver.RoleOwner || who.Has(webserver.PermApprove)
}

// seasonList reads Seerr's seasons: [1, 2] or "all".
func seasonList(raw json.RawMessage) ([]int, bool) {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" || s == `"all"` {
		return nil, true
	}
	var list []int
	if json.Unmarshal(raw, &list) == nil {
		return list, true
	}
	var objs []struct {
		SeasonNumber int `json:"seasonNumber"`
	}
	if json.Unmarshal(raw, &objs) == nil {
		list = nil
		for _, o := range objs {
			list = append(list, o.SeasonNumber)
		}
		return list, true
	}
	return nil, false
}

func (d *Door) makeRequest(q *req) {
	var body struct {
		MediaType string          `json:"mediaType"`
		MediaID   json.Number     `json:"mediaId"`
		Seasons   json.RawMessage `json:"seasons"`
		Is4K      bool            `json:"is4k"`
		UserID    int64           `json:"userId"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(q.w, q.r.Body, 1<<20))
	dec.UseNumber()
	if err := dec.Decode(&body); err != nil {
		fail(q, http.StatusBadRequest, "Send {\"mediaType\": \"movie\" or \"tv\", \"mediaId\": <TMDB number>}")
		return
	}
	d.ask(q, body.MediaType, body.MediaID.String(), body.Seasons, body.Is4K, body.UserID)
}

// makeSeasons is Jellyfin Enhanced's own "ask for these seasons" shape.
func (d *Door) makeSeasons(q *req, tmdb string) {
	var body struct {
		Seasons json.RawMessage `json:"seasons"`
		UserID  int64           `json:"userId"`
	}
	_ = json.NewDecoder(http.MaxBytesReader(q.w, q.r.Body, 1<<20)).Decode(&body)
	d.ask(q, "tv", tmdb, body.Seasons, false, body.UserID)
}

func (d *Door) ask(q *req, mediaType, tmdb string, rawSeasons json.RawMessage, fourK bool, forID int64) {
	n, err := strconv.ParseInt(tmdb, 10, 64)
	if err != nil || n <= 0 || (mediaType != "movie" && mediaType != "tv") {
		fail(q, http.StatusBadRequest, "Send {\"mediaType\": \"movie\" or \"tv\", \"mediaId\": <TMDB number>}")
		return
	}
	who := q.who
	// "Request for" someone else: Ben asks as them, and the ask is theirs.
	if forID != 0 && forID != who.UserID {
		if !mayDecide(who) {
			fail(q, http.StatusForbidden, "Only Ben can ask for someone else")
			return
		}
		other, err := d.Caller(q.ctx, forID)
		if err != nil {
			fail(q, http.StatusBadRequest, "That person can't ask in Angler")
			return
		}
		who = other
	}
	in := map[string]any{"id": "tmdb:" + strconv.FormatInt(n, 10), "kind": harborKind(mediaType), "four_k": fourK}
	if mediaType == "tv" {
		seasons, ok := seasonList(rawSeasons)
		if !ok {
			fail(q, http.StatusBadRequest, "seasons must be a list of numbers or \"all\"")
			return
		}
		if len(seasons) > 0 {
			in["seasons"] = seasons
		}
	}
	code, b := d.callAs(q.ctx, who, q.r, http.MethodPost, "/api/v1/asks", in)
	if code != http.StatusCreated && code != http.StatusOK {
		// Already in the Library: Seerr says the title exists.
		msg := harborError(b, "Angler couldn't take that request")
		if code == http.StatusConflict {
			fail(q, http.StatusConflict, msg)
			return
		}
		fail(q, code, msg)
		return
	}
	var out struct {
		Ask ask `json:"ask"`
	}
	if json.Unmarshal(b, &out) != nil || out.Ask.ID == 0 {
		fail(q, http.StatusBadGateway, "Angler sent an odd answer")
		return
	}
	writeJSON(q.w, http.StatusCreated, d.requests(q, []ask{out.Ask})[0])
}

// one reads one ask the person may see.
func (d *Door) one(q *req, id string) (ask, int) {
	code, b := d.call(q, http.MethodGet, "/api/v1/asks/"+id, nil)
	if code != 200 {
		return ask{}, code
	}
	var a ask
	if json.Unmarshal(b, &a) != nil {
		return ask{}, http.StatusBadGateway
	}
	return a, 200
}

func (d *Door) sendOne(q *req, id string, code int) {
	a, got := d.one(q, id)
	if got != 200 {
		fail(q, got, "Request not found")
		return
	}
	writeJSON(q.w, code, d.requests(q, []ask{a})[0])
}

func (d *Door) oneRequest(q *req, id string) {
	switch q.r.Method {
	case http.MethodGet:
		d.sendOne(q, id, 200)
	case http.MethodPut:
		// Seasons added in an edit are asked for; the rest of an edit
		// (quality, folder) is Harbor's own choice and stays as it is.
		if !d.addSeasons(q, id) {
			return
		}
		d.sendOne(q, id, 200)
	case http.MethodDelete:
		code, b := d.call(q, http.MethodDelete, "/api/v1/asks/"+id, nil)
		if code >= 300 && mayDecide(q.who) {
			n, _ := strconv.ParseInt(id, 10, 64)
			code, b = d.call(q, http.MethodPost, "/api/v1/asks/remove", map[string]any{"ids": []int64{n}})
		}
		if code >= 300 {
			fail(q, code, harborError(b, "Angler couldn't remove that request"))
			return
		}
		q.w.WriteHeader(http.StatusNoContent)
	default:
		fail(q, http.StatusMethodNotAllowed, "Not allowed")
	}
}

func (d *Door) decide(q *req, id, what string) {
	switch what {
	case "retry":
		if !mayDecide(q.who) {
			fail(q, http.StatusForbidden, "Only Ben tries requests again")
			return
		}
		if !d.retry(q, id) {
			return
		}
	case "approve":
		if !mayDecide(q.who) {
			fail(q, http.StatusForbidden, "Only Ben approves requests")
			return
		}
		code, b := d.call(q, http.MethodPost, "/api/v1/asks/"+id+"/approve", map[string]any{})
		// Approving one that already had a yes is fine.
		if code >= 300 && code != http.StatusConflict {
			fail(q, code, harborError(b, "Angler couldn't approve that request"))
			return
		}
	case "decline":
		if !mayDecide(q.who) {
			fail(q, http.StatusForbidden, "Only Ben turns requests down")
			return
		}
		var body struct {
			Reason string `json:"reason"`
		}
		if q.r.ContentLength != 0 {
			_ = json.NewDecoder(http.MaxBytesReader(q.w, q.r.Body, 1<<16)).Decode(&body)
		}
		note := strings.TrimSpace(body.Reason)
		if len(note) > 280 {
			note = note[:280]
		}
		code, b := d.call(q, http.MethodPost, "/api/v1/asks/"+id+"/turn-down", map[string]any{"note": note})
		if code >= 300 {
			fail(q, code, harborError(b, "Angler couldn't turn that request down"))
			return
		}
	}
	d.sendOne(q, id, 200)
}

// titleRequests are the asks for one title the person may see, for the
// title page's "who asked".
func (d *Door) titleRequests(q *req, kind, tmdb string) []any {
	if d.Store == nil {
		return []any{}
	}
	rows, err := d.Store.Read().QueryContext(q.ctx, "SELECT id FROM asks WHERE kind = ? AND tmdb_id = ? AND four_k = 0 ORDER BY asked_at DESC LIMIT 20", harborKind(kind), tmdb)
	if err != nil {
		return []any{}
	}
	ids := []string{}
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			ids = append(ids, strconv.FormatInt(id, 10))
		}
	}
	rows.Close()
	list := []ask{}
	for _, id := range ids {
		if a, code := d.one(q, id); code == 200 {
			list = append(list, a)
		}
	}
	out := d.requests(q, list)
	for _, r := range out {
		// mediaInfo inside each request would repeat the page's own.
		delete(r.(map[string]any), "media")
	}
	return out
}
