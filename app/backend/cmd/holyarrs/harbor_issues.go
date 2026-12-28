package main

import (
	"context"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	harborissues "github.com/HolyArrs/holyarrs/app/backend/harbor/issues"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/jobs"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/logs"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/outbound"
	"github.com/HolyArrs/holyarrs/app/backend/internal/health"
)

// Harbor only (not part of HolyArrs): the Issues and Stats tabs on the Tower
// page (harbor/issues, Ben said yes to all 8 pieces on 2026-12-17).
var (
	harborIssuesOnce sync.Once
	harborIssuesSvc  atomic.Pointer[harborissues.Service]
)

// harborJobNames are plain names for jobs that have no schedule of their own.
var harborJobNames = map[string]string{
	"adopt_library":          "Bringing in folders you added",
	"scan_library_folder":    "Looking for folders you added",
	"harbor_subtitle_timing": "Fixing subtitle timing",
}

// harborIssues is the one Issues service. The first caller hands it the
// store and the config folder and starts the counting.
func harborIssues(store *database.Store, configDir string) *harborissues.Service {
	harborIssuesOnce.Do(func() {
		s := &harborissues.Service{Dir: configDir, Version: version}
		s.JobLabel = func(kind string) string {
			if info, ok := health.ScheduleInfos[kind]; ok {
				return info.Label
			}
			return harborJobNames[kind]
		}
		if store != nil {
			s.Rested = func() []string { return restedSources(store) }
			s.Downloads = func(since time.Time) harborissues.Funnel { return downloadFunnel(store, since) }
		}
		outbound.HarborWatch(s.Site)
		logs.HarborWatch(s.Log)
		jobs.HarborWatch(s.Job)
		harborIssuesSvc.Store(s)
	})
	return harborIssuesSvc.Load()
}

// harborIssuesRoutes registers the Issues and Stats routes.
func (a *handlers) harborIssuesRoutes(m *http.ServeMux) {
	harborIssues(a.s.Store, a.s.ConfigDir).Routes(m)
}

// harborIssueAlerts are the open issues as Home lines (kind "harbor").
func harborIssueAlerts() []health.HarborAlert {
	s := harborIssuesSvc.Load()
	if s == nil {
		return nil
	}
	var out []health.HarborAlert
	for _, l := range s.HomeLines() {
		out = append(out, health.HarborAlert{Key: "harbor:" + l.Key, Level: "amber", Kind: "harbor", Title: l.Title, Text: l.Text, Button: "See issue", Href: "/tower?tab=issues"})
	}
	return out
}

// restedSources are the search sites Harbor rested because they kept failing.
func restedSources(store *database.Store) []string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	rows, err := store.Read().QueryContext(ctx, `SELECT name FROM sources WHERE state = 'paused'
		AND (paused_until IS NULL OR paused_until > ?) ORDER BY name`, database.FormatTime(time.Now()))
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if rows.Scan(&n) == nil && n != "" {
			out = append(out, n)
		}
	}
	return out
}

// downloadFunnel counts what happened to downloads since a time (History).
func downloadFunnel(store *database.Store, since time.Time) harborissues.Funnel {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var f harborissues.Funnel
	rows, err := store.ReadEvents().QueryContext(ctx, `SELECT kind, count(*) FROM events WHERE at >= ? AND kind IN
		('download_sent', 'download_finished', 'download_failed', 'import_done', 'import_partly_done', 'import_rejected') GROUP BY kind`, database.FormatTime(since))
	if err != nil {
		return f
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		var n int64
		if rows.Scan(&k, &n) != nil {
			continue
		}
		switch k {
		case "download_sent":
			f.Sent += n
		case "download_finished":
			f.Finished += n
		case "download_failed":
			f.Failed += n
		case "import_done", "import_partly_done":
			f.Imported += n
		case "import_rejected":
			f.Refused += n
		}
	}
	return f
}
