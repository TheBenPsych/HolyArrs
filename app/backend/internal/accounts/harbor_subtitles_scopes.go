package accounts

import "github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"

// Harbor's subtitle manager routes (internal/subtitles/harbor_subs.go), kept
// in their own file so HolyArrs's route tables merge cleanly each week.
func init() {
	for _, r := range []string{"GET /api/v1/harbor/subtitles", "GET /api/v1/harbor/subtitles/title/{id}"} {
		RoutePerms[r] = webserver.PermManageLibrary
		RouteScopes[r] = webserver.ScopeRead
		ReadRoutes[r] = true
	}
	for _, r := range []string{
		"POST /api/v1/harbor/subtitles/choices", "POST /api/v1/harbor/subtitles/preview", "POST /api/v1/harbor/subtitles/choose",
		"POST /api/v1/harbor/subtitles/{id}/voices", "POST /api/v1/harbor/subtitles/{id}/undo-timing",
	} {
		RoutePerms[r] = webserver.PermManageLibrary
	}
}
