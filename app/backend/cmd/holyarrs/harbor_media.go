package main

import (
	"context"
	"net/http"
	"sync"
	"time"

	harbormedia "github.com/HolyArrs/holyarrs/app/backend/harbor/media"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/downloads"
	"github.com/HolyArrs/holyarrs/app/backend/internal/importer"
	"github.com/HolyArrs/holyarrs/app/backend/internal/library"
	"github.com/HolyArrs/holyarrs/app/backend/internal/sources"
)

// Harbor only (not part of HolyArrs): music, books, audiobooks and manga
// extras (harbor/media): the Books place, audiobook checks, single songs and
// playlists through Glowfin's helper, following, Drop folders and the
// switch-over check with its nightly pretend asks.
var (
	harborMediaOnce sync.Once
	harborMediaSvc  *harbormedia.Service
)

func (a *handlers) harborMediaRoutes(m *http.ServeMux) {
	harborMediaOnce.Do(func() {
		svc := &harbormedia.Service{Store: a.s.Store, Vault: a.s.Secrets, ConfigDir: a.s.ConfigDir, Queue: a.s.Queue}
		if sr := a.s.Search; sr != nil {
			svc.CheckResult = sr.CheckResult
		}
		if mg := harborMangaSvc; mg != nil {
			svc.MangaDir = mg.Lib.Library
			svc.MangaSearch = mg.SearchCount
			svc.MangaFollowing = mg.FollowingTitles
			svc.MangaUnfollow = func(title string) error {
				_, err := mg.Unfollow(title)
				return err
			}
			harbormedia.MangaNews = func(since time.Time) []harbormedia.NewsItem {
				out := []harbormedia.NewsItem{}
				for _, c := range mg.NewChapters(since) {
					line := "Chapter " + c.Chapter
					if c.Count > 1 {
						line = "Chapters up to " + c.Chapter
					}
					if c.Source != "" {
						line += " · from " + c.Source
					}
					out = append(out, harbormedia.NewsItem{Kind: "manga", Name: c.Title, Title: c.Title, Line: line, Here: true, At: c.At.UTC().Format(time.RFC3339)})
				}
				return out
			}
		}
		im := &importer.Importer{Store: a.s.Store, SavePath: a.s.SavePath, Live: a.s.Live}
		svc.Arrivals = harbormedia.ArrivalDeps{AnimeMap: a.s.AnimeMap, ImportByHand: im.ImportByHand}
		if lib := a.s.Library; lib != nil {
			svc.Library = lib
			svc.Arrivals.RemoveMovie = func(ctx context.Context, id int64) error {
				_, err := lib.Remove(ctx, id, library.RemoveChoice{DeleteFiles: true}, true, database.System)
				return err
			}
		}
		a.s.Store.OnEvent(svc.OnEvent)
		if subs := a.s.Subtitles; subs != nil {
			svc.Subtitles = harbormedia.SubtitleDeps{TurnDown: subs.TurnDown, Search: func(ctx context.Context, id int64) error { return subs.Queue(ctx, id, nil) }}
		}
		if dm := a.s.Downloads; dm != nil {
			svc.ForgetDownloader = dm.Forget
			svc.Front = func(ctx context.Context, id int64, hashes []string) error {
				return dm.ControlTorrentClient(ctx, id, true, func(e downloads.Engine) error {
					t, ok := e.(downloads.TorrentBulk)
					if !ok {
						return downloads.ErrNotSupported
					}
					return t.Bulk(ctx, downloads.BulkTop, hashes)
				})
			}
		}
		harborMediaSvc = svc
		// The switch-over gate: Harbor only gets the kinds it is in charge of.
		sources.HarborInCharge = svc.InChargeOfKind
		sources.HarborSince = svc.SinceOfKind
		go svc.Run(context.Background())
	})
	harborMediaSvc.Routes(m)
}
