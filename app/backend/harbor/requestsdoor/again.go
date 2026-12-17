package requestsdoor

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
)

// Gap check round 2 (Ben 2026-12-17): "Try again" and edits used to answer
// "done" while nothing happened.

// retry is Seerr's "retry" on a request. A waiting one is approved. One
// whose title is in Harbor gets a fresh search. One whose title never got
// added is asked for and approved again, which adds it. It answers false
// after writing the failure itself.
func (d *Door) retry(q *req, id string) bool {
	a, got := d.one(q, id)
	if got != 200 {
		fail(q, got, "Request not found")
		return false
	}
	switch {
	case a.State == "asked":
		code, b := d.call(q, http.MethodPost, "/api/v1/asks/"+id+"/approve", map[string]any{})
		if code >= 300 && code != http.StatusConflict {
			fail(q, code, harborError(b, "Harbor couldn't approve that request"))
			return false
		}
	case a.TitleID != nil && a.Problem == "":
		code, b := d.call(q, http.MethodPost, "/api/v1/titles/"+strconv.FormatInt(*a.TitleID, 10)+"/search", map[string]any{})
		if code >= 300 {
			fail(q, code, harborError(b, "Harbor couldn't start a new search for that"))
			return false
		}
	case a.State == "approved":
		// The title never arrived, or was deleted since: add it again.
		in := map[string]any{"id": "tmdb:" + a.TMDBID, "kind": a.Kind, "four_k": a.FourK}
		if len(a.Seasons) > 0 {
			in["seasons"] = a.Seasons
		}
		who := q.who
		if d.Caller != nil && a.AskedBy.ID != 0 {
			if other, err := d.Caller(q.ctx, a.AskedBy.ID); err == nil {
				who = other
			}
		}
		code, b := d.callAs(q.ctx, who, q.r, http.MethodPost, "/api/v1/asks", in)
		if code != http.StatusCreated && code != http.StatusOK && code != http.StatusConflict {
			fail(q, code, harborError(b, "Harbor couldn't try that request again"))
			return false
		}
		var out struct {
			Ask ask `json:"ask"`
		}
		if json.Unmarshal(b, &out) == nil && out.Ask.ID != 0 && out.Ask.State == "asked" {
			nid := strconv.FormatInt(out.Ask.ID, 10)
			if code, b := d.call(q, http.MethodPost, "/api/v1/asks/"+nid+"/approve", map[string]any{}); code >= 300 && code != http.StatusConflict {
				fail(q, code, harborError(b, "Harbor couldn't approve that request"))
				return false
			}
		}
	default:
		fail(q, http.StatusConflict, "That request is finished or turned down, so there is nothing to try again")
		return false
	}
	return true
}

// addSeasons asks for the seasons an edit (PUT /request/{id}) adds to a
// show's request. An edit that adds none changes nothing. It answers false
// after writing the failure itself.
func (d *Door) addSeasons(q *req, id string) bool {
	var body struct {
		Seasons json.RawMessage `json:"seasons"`
	}
	if q.r.ContentLength != 0 {
		_ = json.NewDecoder(http.MaxBytesReader(q.w, q.r.Body, 1<<20)).Decode(&body)
	}
	want, ok := seasonList(body.Seasons)
	if !ok || len(want) == 0 {
		return true
	}
	a, got := d.one(q, id)
	if got != 200 {
		fail(q, got, "Request not found")
		return false
	}
	// No season list on the ask means the whole show.
	if a.mediaKind() != "tv" || len(a.Seasons) == 0 {
		return true
	}
	var more []int
	for _, n := range want {
		if !slices.Contains(a.Seasons, n) && !slices.Contains(more, n) {
			more = append(more, n)
		}
	}
	if len(more) == 0 {
		return true
	}
	who := q.who
	if mayDecide(q.who) && d.Caller != nil && a.AskedBy.ID != 0 && a.AskedBy.ID != q.who.UserID {
		if other, err := d.Caller(q.ctx, a.AskedBy.ID); err == nil {
			who = other
		}
	}
	in := map[string]any{"id": "tmdb:" + a.TMDBID, "kind": a.Kind, "four_k": a.FourK, "seasons": more}
	code, b := d.callAs(q.ctx, who, q.r, http.MethodPost, "/api/v1/asks", in)
	if code != http.StatusCreated && code != http.StatusOK {
		fail(q, code, harborError(b, "Harbor couldn't add those seasons to the request"))
		return false
	}
	return true
}
