package parts

// Harbor's subtitle manager (internal/subtitles/harbor_subs.go) belongs to the
// subtitles part. Kept in its own file so HolyArrs's tables merge cleanly.
func init() {
	for _, r := range []string{
		"GET /api/v1/harbor/subtitles", "GET /api/v1/harbor/subtitles/title/{id}",
		"POST /api/v1/harbor/subtitles/choices", "POST /api/v1/harbor/subtitles/preview", "POST /api/v1/harbor/subtitles/choose",
		"POST /api/v1/harbor/subtitles/{id}/voices", "POST /api/v1/harbor/subtitles/{id}/undo-timing",
	} {
		routeOwners[r] = subtitles
	}
	jobOwners["harbor_subtitle_timing"] = subtitles
	screenOwners["/subtitles"] = subtitles
}
