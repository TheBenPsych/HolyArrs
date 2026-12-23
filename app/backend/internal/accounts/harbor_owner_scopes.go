package accounts

import (
	"strings"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

// Harbor's manga pages, the switch-over and the practice week belong to the
// owner. They were already closed to everyone else by not being listed; this
// says so out loud. Kept in its own file so HolyArrs's tables merge cleanly.
func init() {
	for _, r := range []string{
		"GET /api/v1/harbor/manga", "POST /api/v1/harbor/manga/tidy",
		"GET /api/v1/harbor/manga/search", "POST /api/v1/harbor/manga/get", "POST /api/v1/harbor/manga/check",
		"DELETE /api/v1/harbor/manga/follow", "GET /api/v1/harbor/manga/sites", "PUT /api/v1/harbor/manga/sites",
		"GET /api/v1/harbor/manga/cover", "GET /api/v1/harbor/manga/shelf-cover", "GET /api/v1/harbor/manga/queue",
		"GET /api/v1/harbor/practice", "POST /api/v1/harbor/practice/run",
		"GET /api/v1/harbor/link", "POST /api/v1/harbor/front", "POST /api/v1/harbor/subtitles/better",
		"GET /api/v1/harbor/switch", "POST /api/v1/harbor/switch/{app}/move", "POST /api/v1/harbor/switch/{app}/back",
	} {
		RoutePerms[r] = webserver.NeedOwner
		if strings.HasPrefix(r, "GET ") {
			RouteScopes[r] = webserver.ScopeAdmin
		}
	}
}
