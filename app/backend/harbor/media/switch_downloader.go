package media

// qBittorrent during the practice week: it is often linked but paused, so
// Harbor sends nothing new while the old apps still download. A paused
// qBittorrent that works counts as connected, and moving Radarr or Sonarr
// turns it back on, so Harbor can download from that moment.

import (
	"context"
	"log"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/downloads"
)

// downloaderCheck is the "qBittorrent connected to Harbor" check.
func (s *Service) downloaderCheck(ctx context.Context) SwitchCheck {
	c := SwitchCheck{Name: "qBittorrent connected to Harbor", Must: true, Link: "/settings/downloaders"}
	switch {
	case s.count(ctx, "SELECT count(*) FROM downloaders WHERE state = 'ok'") > 0:
		c.OK, c.Line = true, "Harbor can hand downloads to qBittorrent."
	case s.count(ctx, "SELECT count(*) FROM downloaders WHERE state = 'paused'") > 0:
		c.OK, c.Line = true, "qBittorrent is linked and paused, so Harbor sends nothing while it only watches. Move turns it back on."
	default:
		c.Line = "Type qBittorrent's password once in Settings › Downloading › Downloaders, then switch it on."
	}
	return c
}

// resumeDownloaders turns paused downloaders back on when Harbor takes over
// downloading movies or shows.
func (s *Service) resumeDownloaders(ctx context.Context) {
	if s.Store == nil {
		return
	}
	ds, err := database.Select[domain.Downloader](ctx, s.Store.Read(), "downloaders", "state = 'paused'")
	if err != nil {
		return
	}
	for _, d := range ds {
		if _, err := downloads.SetPaused(ctx, s.Store, d.ID, false, domain.Actor{Kind: "system"}); err != nil {
			log.Printf("harbor switch: couldn't turn %s back on: %v", d.Name, err)
		}
	}
}
