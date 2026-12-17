package requestsdoor

import (
	"context"
	"net/http"
)

// Scores are one title's IMDb and Rotten Tomatoes scores; nil for none.
type Scores struct {
	IMDb           *float64
	RottenTomatoes *int
}

// ScoreReader reads the scores of an IMDb id ("tt..."), false for none.
type ScoreReader func(ctx context.Context, imdbID string) (Scores, bool)

// ratings answers Seerr's /movie|tv/{id}/ratings and /ratingscombined from
// Harbor's own score reader (gap check round 2, Ben 2026-12-17: the door
// used to answer "No ratings" always, so Glowfin's score icons were empty).
func (d *Door) ratings(q *req, kind, id, which string) {
	if d.Scores == nil {
		fail(q, http.StatusNotFound, "No ratings")
		return
	}
	_, raw, ok := d.tmdbQuiet(q, "/"+kind+"/"+id+"/external_ids", nil)
	imdb, _ := raw["imdb_id"].(string)
	if !ok || imdb == "" {
		fail(q, http.StatusNotFound, "No ratings")
		return
	}
	sc, ok := d.Scores(q.ctx, imdb)
	if !ok || (sc.IMDb == nil && sc.RottenTomatoes == nil) {
		fail(q, http.StatusNotFound, "No ratings")
		return
	}
	var rt map[string]any
	if sc.RottenTomatoes != nil {
		word := "Rotten"
		if *sc.RottenTomatoes >= 60 {
			word = "Fresh"
		}
		rt = map[string]any{"title": "", "url": "", "criticsScore": *sc.RottenTomatoes, "criticsRating": word}
	}
	if which == "ratings" {
		if rt == nil {
			fail(q, http.StatusNotFound, "No ratings")
			return
		}
		writeJSON(q.w, 200, rt)
		return
	}
	out := map[string]any{}
	if rt != nil {
		out["rt"] = rt
	}
	if sc.IMDb != nil {
		out["imdb"] = map[string]any{"title": "", "url": "https://www.imdb.com/title/" + imdb, "criticsScore": *sc.IMDb}
	}
	writeJSON(q.w, 200, out)
}
