package metadata

// Harbor only (not part of HolyArrs): TMDB answers as TMDB gives them, for
// Harbor's Requests door (harbor/requestsdoor), which turns them into the
// shapes Glowfin's Requests pages read.

import (
	"context"
	"net/url"
)

// RawTMDB reads one TMDB path with q through the provider's chosen TMDB
// (the metadata server or an own key), cached like every other lookup.
func RawTMDB(ctx context.Context, p Provider, path string, q url.Values) ([]byte, error) {
	if sw, ok := p.(*Switch); ok {
		p = sw.pick(ctx)
	}
	t, ok := p.(*TMDB)
	if !ok || t == nil {
		return nil, ErrNoAccess
	}
	return t.get(ctx, path, q)
}
