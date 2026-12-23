package parts

// Harbor's own pages (Tower, Issues, Manga, the switch-over) have no part to
// turn off, so they are always on. Kept in its own file so HolyArrs's tables
// merge cleanly.
func init() {
	for _, r := range []string{
		"GET /api/v1/harbor/drops",
		"POST /api/v1/harbor/drops/tell",
		"GET /api/v1/harbor/following",
		"POST /api/v1/harbor/following/artist",
		"POST /api/v1/harbor/following/manga",
		"GET /api/v1/harbor/following/news",
		"POST /api/v1/harbor/following/undo-album",
		"POST /api/v1/harbor/front",
		"GET /api/v1/harbor/issues",
		"POST /api/v1/harbor/issues/hide",
		"POST /api/v1/harbor/issues/page",
		"GET /api/v1/harbor/link",
		"GET /api/v1/harbor/manga",
		"POST /api/v1/harbor/manga/check",
		"GET /api/v1/harbor/manga/coming",
		"GET /api/v1/harbor/manga/cover",
		"DELETE /api/v1/harbor/manga/follow",
		"POST /api/v1/harbor/manga/get",
		"GET /api/v1/harbor/manga/queue",
		"GET /api/v1/harbor/manga/search",
		"GET /api/v1/harbor/manga/series",
		"GET /api/v1/harbor/manga/shelf-cover",
		"GET /api/v1/harbor/manga/sites",
		"PUT /api/v1/harbor/manga/sites",
		"POST /api/v1/harbor/manga/tidy",
		"GET /api/v1/harbor/media/{rest...}",
		"POST /api/v1/harbor/media/{rest...}",
		"GET /api/v1/harbor/practice",
		"POST /api/v1/harbor/practice/run",
		"GET /api/v1/harbor/stats",
		"POST /api/v1/harbor/subtitles/better",
		"GET /api/v1/harbor/switch",
		"POST /api/v1/harbor/switch/{app}/back",
		"POST /api/v1/harbor/switch/{app}/move",
		"GET /api/v1/harbor/switchover",
		"POST /api/v1/harbor/switchover/run",
		"GET /api/v1/harbor/tower/amp",
		"PUT /api/v1/harbor/tower/amp",
		"POST /api/v1/harbor/tower/apps/{name}/{action}",
		"GET /api/v1/harbor/tower/day",
		"GET /api/v1/harbor/tower/failing",
		"POST /api/v1/harbor/tower/failing/{disk}/copy",
		"GET /api/v1/harbor/tower/games",
		"POST /api/v1/harbor/tower/games/{id}/{action}",
		"GET /api/v1/harbor/tower/page",
		"GET /api/v1/harbor/tower/speed",
		"POST /api/v1/harbor/tower/speed/run",
	} {
		routeOwners[r] = Core
	}
}
