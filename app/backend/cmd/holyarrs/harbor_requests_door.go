package main

import (
	"context"
	"net/http"
	"net/url"
	"sync"

	harbormedia "github.com/HolyArrs/holyarrs/app/backend/harbor/media"
	"github.com/HolyArrs/holyarrs/app/backend/harbor/requestsdoor"
	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

// Harbor only (not part of HolyArrs): the Requests door, where Glowfin's
// Requests pages talk to Harbor directly (harbor/requestsdoor).
var (
	harborDoorOnce sync.Once
	harborDoor     *requestsdoor.Door
)

// requestsDoorGate answers /seerr/api/v1/... in front of everything else;
// the door checks its own key and acts as the person Glowfin names.
func (a *handlers) requestsDoorGate(next http.Handler) http.Handler {
	if a.s.Auth == nil {
		return next
	}
	harborDoorOnce.Do(func() {
		auth := a.s.Auth
		harborDoor = &requestsdoor.Door{
			Store:     a.s.Store,
			ConfigDir: a.s.ConfigDir,
			TMDB: func(ctx context.Context, path string, q url.Values) ([]byte, error) {
				return metadata.RawTMDB(ctx, a.s.Metadata, path, q)
			},
			Inner:  func() http.Handler { return a.ai.Inner },
			Scores: a.doorScores,
			People: auth.DoorPeople,
			Caller: auth.DoorCaller,
			Join:   auth.DoorJoin,
		}
		go harborDoor.Key() // made at start, so Glowfin's helper finds it
		harbormedia.DoorCheck = func(ctx context.Context) error {
			_, err := harborDoor.TMDB(ctx, "/genre/movie/list", url.Values{"language": {"en-US"}})
			return err
		}
	})
	return harborDoor.Gate(next)
}

// doorScores reads a title's scores for the Requests door with Harbor's own
// OMDb reader (the owner's key); none when it is off or has no answer.
func (a *handlers) doorScores(ctx context.Context, imdbID string) (requestsdoor.Scores, bool) {
	if a.s.Library == nil || a.s.Library.OMDb == nil {
		return requestsdoor.Scores{}, false
	}
	sc, err := a.s.Library.OMDb.Scores(ctx, imdbID)
	if err != nil {
		return requestsdoor.Scores{}, false
	}
	return requestsdoor.Scores{IMDb: sc.IMDbRating, RottenTomatoes: sc.RottenTomatoes}, true
}
