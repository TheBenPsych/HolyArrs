package arrapi

// Harbor only (not part of HolyArrs): the Lidarr calls Glowfin's music
// helper makes, answered from Harbor's own music Library, so the helper can
// talk to Harbor instead of Lidarr once Lidarr moves on the switch-over page
// (Ben 2026-12-03: "Let Harbor take over music").
//
// Lidarr's words map onto Harbor's records like this:
//   - artist     = a Title of kind artist (its main Version gives the folder)
//   - album      = a Part of kind album; monitored = kept up to date
//   - track      = an Item of kind track; hasFile = its main Slot has a file
//   - trackfile  = a File that fills a track's Slot
//   - metadata profile = which album kinds a new artist includes
//
// Deleting a track file moves it to Harbor's holding folder (Recently
// deleted can bring it back), as the Bad copy fixers do for movies and
// shows. Settings Lidarr keeps that Harbor has no place for (naming, tag
// writing) are kept as sent and answered back, and change nothing.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/jobs"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/library"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

// lidarrMusicRoutes adds the music calls to the Lidarr side.
func (h *handler) lidarrMusicRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /artist", h.listArtists)
	mux.HandleFunc("GET /artist/lookup", h.lookupArtists)
	mux.HandleFunc("GET /artist/{id}", h.getArtist)
	mux.HandleFunc("POST /artist", h.addArtistLidarr)
	mux.HandleFunc("PUT /artist", h.putArtist)
	mux.HandleFunc("PUT /artist/{id}", h.putArtist)
	mux.HandleFunc("GET /album", h.listAlbums)
	mux.HandleFunc("GET /album/lookup", h.lookupAlbums)
	mux.HandleFunc("GET /album/{id}", h.getAlbum)
	mux.HandleFunc("POST /album", h.addAlbum)
	mux.HandleFunc("PUT /album/monitor", h.monitorAlbums)
	mux.HandleFunc("PUT /album", h.putAlbum)
	mux.HandleFunc("PUT /album/{id}", h.putAlbum)
	mux.HandleFunc("GET /track", h.listTracks)
	mux.HandleFunc("GET /track/{id}", h.getTrack)
	mux.HandleFunc("GET /trackfile", h.listTrackFiles)
	mux.HandleFunc("GET /trackfile/{id}", h.getTrackFile)
	mux.HandleFunc("DELETE /trackfile/bulk", h.deleteTrackFiles)
	mux.HandleFunc("DELETE /trackfile/{id}", h.deleteTrackFile)
	mux.HandleFunc("GET /queue", h.queue)
	mux.HandleFunc("GET /release", h.releases)
	mux.HandleFunc("POST /command", h.command)
	mux.HandleFunc("GET /command", h.listCommands)
	mux.HandleFunc("GET /command/{id}", h.getCommand)
	mux.HandleFunc("GET /history", h.history)
	mux.HandleFunc("GET /history/artist", h.artistHistory)
	mux.HandleFunc("POST /history/failed/{id}", h.markFailed)
	mux.HandleFunc("GET /qualityprofile", h.musicProfiles)
	mux.HandleFunc("GET /qualityprofile/schema", h.musicProfileSchema)
	mux.HandleFunc("GET /qualityprofile/{id}", h.musicProfile)
	mux.HandleFunc("POST /qualityprofile", h.saveMusicProfile)
	mux.HandleFunc("PUT /qualityprofile/{id}", h.saveMusicProfile)
	mux.HandleFunc("GET /metadataprofile", h.metadataProfiles)
	mux.HandleFunc("GET /metadataprofile/schema", h.metadataProfileSchema)
	mux.HandleFunc("GET /metadataprofile/{id}", h.metadataProfile)
	mux.HandleFunc("POST /metadataprofile", h.saveMetadataProfile)
	mux.HandleFunc("PUT /metadataprofile/{id}", h.saveMetadataProfile)
	mux.HandleFunc("GET /rootfolder", h.rootFolders)
	mux.HandleFunc("POST /rootfolder", h.addRootFolder)
	mux.HandleFunc("GET /config/naming", h.keptConfig("naming", lidarrNaming))
	mux.HandleFunc("PUT /config/naming", h.putKeptConfig("naming"))
	mux.HandleFunc("PUT /config/naming/{id}", h.putKeptConfig("naming"))
	mux.HandleFunc("GET /config/metadataprovider", h.keptConfig("metadata_provider", lidarrTagWriting))
	mux.HandleFunc("PUT /config/metadataprovider", h.putKeptConfig("metadata_provider"))
	mux.HandleFunc("PUT /config/metadataprovider/{id}", h.putKeptConfig("metadata_provider"))
	mux.HandleFunc("GET /downloadclient", h.harborDownloadClients)
	mux.HandleFunc("GET /tag", h.listTags)
	mux.HandleFunc("GET /diskspace", h.diskSpace)
}

// ---------------------------------------------------------------- shapes

type lidStats struct {
	AlbumCount      int     `json:"albumCount,omitempty"`
	TrackFileCount  int     `json:"trackFileCount"`
	TrackCount      int     `json:"trackCount"`
	TotalTrackCount int     `json:"totalTrackCount"`
	SizeOnDisk      int64   `json:"sizeOnDisk"`
	PercentOfTracks float64 `json:"percentOfTracks"`
}

func (s *lidStats) add(o lidStats) {
	s.TrackFileCount += o.TrackFileCount
	s.TrackCount += o.TrackCount
	s.TotalTrackCount += o.TotalTrackCount
	s.SizeOnDisk += o.SizeOnDisk
	s.PercentOfTracks = percent(s.TrackFileCount, s.TrackCount)
}

type lidArtist struct {
	ID                int64         `json:"id,omitempty"`
	ArtistName        string        `json:"artistName"`
	ForeignArtistID   string        `json:"foreignArtistId"`
	SortName          string        `json:"sortName,omitempty"`
	CleanName         string        `json:"cleanName"`
	Status            string        `json:"status"`
	Ended             bool          `json:"ended"`
	Overview          string        `json:"overview,omitempty"`
	ArtistType        string        `json:"artistType,omitempty"`
	Disambiguation    string        `json:"disambiguation,omitempty"`
	Images            []image       `json:"images"`
	Links             []any         `json:"links"`
	Path              string        `json:"path,omitempty"`
	RootFolderPath    string        `json:"rootFolderPath,omitempty"`
	Folder            string        `json:"folder,omitempty"`
	QualityProfileID  int64         `json:"qualityProfileId"`
	MetadataProfileID int64         `json:"metadataProfileId"`
	Monitored         bool          `json:"monitored"`
	MonitorNewItems   string        `json:"monitorNewItems"`
	Genres            []string      `json:"genres"`
	Tags              []int64       `json:"tags"`
	Added             utc           `json:"added"`
	Ratings           seriesRatings `json:"ratings"`
	Statistics        *lidStats     `json:"statistics,omitempty"`
}

type lidAlbum struct {
	ID             int64         `json:"id,omitempty"`
	Title          string        `json:"title"`
	Disambiguation string        `json:"disambiguation"`
	Overview       string        `json:"overview"`
	ArtistID       int64         `json:"artistId"`
	ForeignAlbumID string        `json:"foreignAlbumId"`
	Monitored      bool          `json:"monitored"`
	AnyReleaseOk   bool          `json:"anyReleaseOk"`
	ProfileID      int64         `json:"profileId"`
	Duration       int           `json:"duration"`
	AlbumType      string        `json:"albumType"`
	SecondaryTypes []string      `json:"secondaryTypes"`
	MediumCount    int           `json:"mediumCount"`
	Ratings        seriesRatings `json:"ratings"`
	ReleaseDate    *utc          `json:"releaseDate,omitempty"`
	Releases       []any         `json:"releases"`
	Genres         []string      `json:"genres"`
	Media          []any         `json:"media"`
	Artist         *lidArtist    `json:"artist,omitempty"`
	Images         []image       `json:"images"`
	Links          []any         `json:"links"`
	Statistics     *lidStats     `json:"statistics,omitempty"`
	Grabbed        bool          `json:"grabbed"`
}

type lidTrack struct {
	ID                  int64         `json:"id"`
	ArtistID            int64         `json:"artistId"`
	AlbumID             int64         `json:"albumId"`
	ForeignTrackID      string        `json:"foreignTrackId"`
	ForeignRecordingID  string        `json:"foreignRecordingId"`
	TrackFileID         int64         `json:"trackFileId"`
	Explicit            bool          `json:"explicit"`
	AbsoluteTrackNumber int           `json:"absoluteTrackNumber"`
	TrackNumber         string        `json:"trackNumber"`
	Title               string        `json:"title"`
	Duration            int           `json:"duration"`
	MediumNumber        int           `json:"mediumNumber"`
	HasFile             bool          `json:"hasFile"`
	Monitored           bool          `json:"monitored"`
	Ratings             seriesRatings `json:"ratings"`
}

type lidTrackFile struct {
	ID                  int64          `json:"id"`
	ArtistID            int64          `json:"artistId"`
	AlbumID             int64          `json:"albumId"`
	Path                string         `json:"path"`
	Size                int64          `json:"size"`
	DateAdded           utc            `json:"dateAdded"`
	SceneName           string         `json:"sceneName,omitempty"`
	ReleaseGroup        string         `json:"releaseGroup,omitempty"`
	Quality             map[string]any `json:"quality"`
	QualityWeight       int            `json:"qualityWeight"`
	MediaInfo           map[string]any `json:"mediaInfo"`
	QualityCutoffNotMet bool           `json:"qualityCutoffNotMet"`
}

// Lidarr's album kinds and release statuses, by the ids it gives them.
var (
	lidPrimaryKinds   = []string{"Album", "EP", "Single", "Broadcast", "Other"}
	lidSecondaryKinds = []string{"Studio", "Compilation", "Soundtrack", "Spokenword", "Interview", "Audiobook", "Live", "Remix",
		"DJ-mix", "Mixtape/Street", "Demo", "Audio drama", "Field recording"}
	lidStatuses = []string{"Official", "Promotion", "Bootleg", "Pseudo-Release"}
)

// lidKind writes a Harbor album kind ("ep", "dj-mix") the way Lidarr does.
func lidKind(k string, table []string) string {
	for _, n := range table {
		if strings.EqualFold(n, k) {
			return n
		}
	}
	if k == "" {
		return table[0]
	}
	return strings.ToUpper(k[:1]) + k[1:]
}

// musicQualities are Lidarr's quality ids for the qualities Harbor names.
var musicQualities = []wireQuality{{ID: 0, Name: "Unknown"}, {ID: 1, Name: "MP3-192"}, {ID: 2, Name: "MP3-VBR-V0"}, {ID: 3, Name: "MP3-256"},
	{ID: 4, Name: "MP3-320"}, {ID: 6, Name: "FLAC"}, {ID: 7, Name: "ALAC"}, {ID: 10, Name: "AAC-256"}, {ID: 11, Name: "AAC-320"},
	{ID: 13, Name: "WAV"}, {ID: 14, Name: "OGG Vorbis Q10"}, {ID: 21, Name: "FLAC 24bit"}}

// musicQuality names a file or release the Lidarr way from what its name
// and facts say: FLAC, MP3-320 and so on.
func musicQuality(name, codec string, bitrate float64) map[string]any {
	low := strings.ToLower(name + " " + codec)
	q := "Unknown"
	switch {
	case strings.Contains(low, "24bit") || strings.Contains(low, "24-bit") || strings.Contains(low, "24 bit"):
		q = "FLAC 24bit"
	case strings.Contains(low, "flac"):
		q = "FLAC"
	case strings.Contains(low, "alac"):
		q = "ALAC"
	case strings.Contains(low, "wav"):
		q = "WAV"
	case strings.Contains(low, "v0"):
		q = "MP3-VBR-V0"
	case strings.Contains(low, "320") || strings.Contains(low, "mp3") && bitrate >= 300000:
		q = "MP3-320"
	case strings.Contains(low, "256") || strings.Contains(low, "mp3") && bitrate >= 240000:
		q = "MP3-256"
	case strings.Contains(low, "mp3"):
		q = "MP3-192"
	case strings.Contains(low, "aac") || strings.Contains(low, "m4a"):
		q = "AAC-256"
	case strings.Contains(low, "ogg") || strings.Contains(low, "vorbis"):
		q = "OGG Vorbis Q10"
	}
	wq := musicQualities[0]
	for _, x := range musicQualities {
		if x.Name == q {
			wq = x
		}
	}
	return map[string]any{"quality": map[string]any{"id": wq.ID, "name": wq.Name}, "revision": map[string]any{"version": 1, "real": 0, "isRepack": false}}
}

// ---------------------------------------------------------------- reading

// needLibrary answers 503 when the Library is not wired in.
func (h *handler) needLibrary(w http.ResponseWriter) bool {
	if h.Library == nil {
		message(w, http.StatusServiceUnavailable, "Harbor's music Library is not ready yet")
		return false
	}
	return true
}

// trackStats counts tracks, tracks with a file and their size per album,
// for the artists in titleIDs (all when nil), in one grouped query.
func (h *handler) trackStats(ctx context.Context, titleIDs []int64) (map[int64]lidStats, error) {
	where := ""
	if titleIDs != nil {
		if len(titleIDs) == 0 {
			return map[int64]lidStats{}, nil
		}
		where = " AND i.title_id IN " + idList(titleIDs)
	}
	out := map[int64]lidStats{}
	err := eachRow(ctx, h.Store.Read(), `SELECT COALESCE(i.part_id, 0), count(*), sum(i.keep_up_to_date), count(f.id), COALESCE(sum(f.size), 0)
		FROM items i JOIN titles t ON t.id = i.title_id
		LEFT JOIN versions v ON v.title_id = i.title_id AND v.is_main = 1
		LEFT JOIN slots s ON s.item_id = i.id AND s.version_id = v.id
		LEFT JOIN files f ON f.id = s.file_id AND f.state = 'present'
		WHERE i.kind = 'track' AND i.dropped_at IS NULL AND t.kind = 'artist' AND t.state != 'removed'`+where+` GROUP BY i.part_id`,
		func(rs *sql.Rows) error {
			var part int64
			var s lidStats
			var kept int
			if err := rs.Scan(&part, &s.TotalTrackCount, &kept, &s.TrackFileCount, &s.SizeOnDisk); err != nil {
				return err
			}
			// Lidarr's trackCount is the tracks it watches, plus any it has.
			s.TrackCount = max(kept, s.TrackFileCount)
			if s.TrackCount == 0 {
				s.TrackCount = s.TotalTrackCount
			}
			s.PercentOfTracks = percent(s.TrackFileCount, s.TrackCount)
			out[part] = s
			return nil
		})
	return out, err
}

// albumParts reads the albums of the artists in titleIDs.
func (h *handler) albumParts(ctx context.Context, where string, args ...any) ([]mediafiles.Part, error) {
	return database.Select[mediafiles.Part](ctx, h.Store.Read(), "parts",
		"kind = 'album' AND dropped_at IS NULL AND title_id IN (SELECT id FROM titles WHERE kind = 'artist' AND state != 'removed') AND "+where+
			" ORDER BY title_id, release_date, id", args...)
}

// loadArtists reads the artists that match where, with their counts.
func (h *handler) loadArtists(ctx context.Context, where string, args ...any) ([]lidArtist, error) {
	db := h.Store.Read()
	ts, err := database.Select[mediafiles.Title](ctx, db, "titles", "kind = 'artist' AND state != 'removed' AND "+where+" ORDER BY sort_name, id", args...)
	if err != nil || len(ts) == 0 {
		return []lidArtist{}, err
	}
	ids := make([]int64, len(ts))
	for i, t := range ts {
		ids[i] = t.ID
	}
	mains, err := h.mainVersions(ctx, ids)
	if err != nil {
		return nil, err
	}
	folders, err := h.folders(ctx)
	if err != nil {
		return nil, err
	}
	stats, err := h.trackStats(ctx, ids)
	if err != nil {
		return nil, err
	}
	parts, err := h.albumParts(ctx, "title_id IN "+idList(ids))
	if err != nil {
		return nil, err
	}
	perArtist := map[int64]*lidStats{}
	for _, p := range parts {
		s := perArtist[p.TitleID]
		if s == nil {
			s = &lidStats{}
			perArtist[p.TitleID] = s
		}
		if p.Included {
			s.AlbumCount++
		}
		s.add(stats[p.ID])
	}
	tags, err := tagsOf(ctx, db, ids)
	if err != nil {
		return nil, err
	}
	out := make([]lidArtist, 0, len(ts))
	for _, t := range ts {
		a := h.artistOf(ctx, t, mains[t.ID], folders)
		st := lidStats{}
		if s := perArtist[t.ID]; s != nil {
			st = *s
		}
		a.Statistics = &st
		if l := tags[t.ID]; l != nil {
			a.Tags = l
		}
		out = append(out, a)
	}
	return out, nil
}

func (h *handler) artistOf(ctx context.Context, t mediafiles.Title, v mediafiles.Version, folders map[int64]mediafiles.LibraryFolder) lidArtist {
	a := lidArtist{ID: t.ID, ArtistName: t.Name, ForeignArtistID: t.SourceIDs["musicbrainz"], SortName: t.SortName, CleanName: cleanTitle(t.Name),
		Status: "continuing", Ended: t.Status == "ended", Images: h.libraryImages(ctx, t), Links: []any{}, QualityProfileID: v.PickRulesID,
		MetadataProfileID: 1, Monitored: t.KeepUpToDate, MonitorNewItems: "all", Genres: nonNil(t.Genres), Tags: []int64{}, Added: utc(t.CreatedAt)}
	if a.Ended {
		a.Status = "ended"
	}
	if t.NewPartsPolicy == "none" {
		a.MonitorNewItems = "none"
	} else if t.NewPartsPolicy == "future_only" {
		a.MonitorNewItems = "new"
	}
	if t.Overview != nil {
		a.Overview = *t.Overview
	}
	if t.ArtistType != nil {
		a.ArtistType = *t.ArtistType
	}
	if t.Disambiguation != nil {
		a.Disambiguation = *t.Disambiguation
	}
	if t.Score != nil {
		a.Ratings.Value = *t.Score
	}
	a.Ratings.Votes = t.Votes
	if f, ok := folders[v.LibraryFolderID]; ok {
		a.RootFolderPath = f.Path
		a.Path = filepath.Join(f.Path, v.FolderName)
	}
	return a
}

// loadAlbums reads the albums that match where (on the parts table),
// each with its artist and counts.
func (h *handler) loadAlbums(ctx context.Context, where string, args ...any) ([]lidAlbum, error) {
	parts, err := h.albumParts(ctx, where, args...)
	if err != nil || len(parts) == 0 {
		return []lidAlbum{}, err
	}
	var ids []int64
	for _, p := range parts {
		if !slices.Contains(ids, p.TitleID) {
			ids = append(ids, p.TitleID)
		}
	}
	artists, err := h.loadArtists(ctx, "id IN "+idList(ids))
	if err != nil {
		return nil, err
	}
	byID := map[int64]lidArtist{}
	for _, a := range artists {
		a.Statistics = nil
		byID[a.ID] = a
	}
	stats, err := h.trackStats(ctx, ids)
	if err != nil {
		return nil, err
	}
	discs := map[int64]int{}
	err = eachRow(ctx, h.Store.Read(), `SELECT part_id, max(COALESCE(json_extract(numbers, '$.disc'), 1)), COALESCE(sum(length_ms), 0) FROM items
		WHERE kind = 'track' AND dropped_at IS NULL AND title_id IN `+idList(ids)+` GROUP BY part_id`, func(rs *sql.Rows) error {
		var part sql.NullInt64
		var n int
		var ms int64
		if err := rs.Scan(&part, &n, &ms); err != nil {
			return err
		}
		discs[part.Int64] = n
		discs[-part.Int64] = int(ms)
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := make([]lidAlbum, 0, len(parts))
	for _, p := range parts {
		a := albumOf(p)
		if ar, ok := byID[p.TitleID]; ok {
			a.Artist = &ar
			a.ProfileID = ar.QualityProfileID
		}
		st := stats[p.ID]
		a.Statistics = &st
		a.MediumCount, a.Duration = max(1, discs[p.ID]), discs[-p.ID]
		out = append(out, a)
	}
	return out, nil
}

func albumOf(p mediafiles.Part) lidAlbum {
	a := lidAlbum{ID: p.ID, Title: p.Name, ArtistID: p.TitleID, ForeignAlbumID: p.SourceIDs["musicbrainz"], Monitored: p.KeepUpToDate && p.Included,
		AnyReleaseOk: true, SecondaryTypes: []string{}, Releases: []any{}, Genres: []string{}, Media: []any{}, Images: []image{}, Links: []any{},
		ReleaseDate: utcPtr(p.ReleaseDate)}
	if p.ReleaseType != nil {
		a.AlbumType = lidKind(*p.ReleaseType, lidPrimaryKinds)
	} else {
		a.AlbumType = "Album"
	}
	for _, s := range p.SecondaryTypes {
		a.SecondaryTypes = append(a.SecondaryTypes, lidKind(s, lidSecondaryKinds))
	}
	if p.Disambiguation != nil {
		a.Disambiguation = *p.Disambiguation
	}
	return a
}

// loadTracks reads the tracks that match where (on items i), in album and
// track order, with their file in the main Version.
func (h *handler) loadTracks(ctx context.Context, where string, args ...any) ([]lidTrack, error) {
	out := []lidTrack{}
	abs := map[int64]int{}
	err := eachRow(ctx, h.Store.Read(), `SELECT i.id, i.title_id, COALESCE(i.part_id, 0), i.numbers, COALESCE(i.name, ''), COALESCE(i.length_ms, 0),
		COALESCE(i.recording_id, ''), COALESCE(json_extract(i.source_ids, '$.musicbrainz'), ''), i.keep_up_to_date, COALESCE(f.id, 0)
		FROM items i JOIN titles t ON t.id = i.title_id
		LEFT JOIN versions v ON v.title_id = i.title_id AND v.is_main = 1
		LEFT JOIN slots s ON s.item_id = i.id AND s.version_id = v.id
		LEFT JOIN files f ON f.id = s.file_id AND f.state = 'present'
		WHERE i.kind = 'track' AND i.dropped_at IS NULL AND t.kind = 'artist' AND t.state != 'removed' AND `+where+`
		ORDER BY i.part_id, COALESCE(json_extract(i.numbers, '$.disc'), 1), json_extract(i.numbers, '$.track'), i.id`, func(rs *sql.Rows) error {
		var t lidTrack
		var nums string
		var ms int
		if err := rs.Scan(&t.ID, &t.ArtistID, &t.AlbumID, &nums, &t.Title, &ms, &t.ForeignRecordingID, &t.ForeignTrackID, &t.Monitored, &t.TrackFileID); err != nil {
			return err
		}
		var n mediafiles.Numbers
		_ = json.Unmarshal([]byte(nums), &n)
		t.MediumNumber, t.TrackNumber = max(1, library.Deref(n.Disc)), strconv.Itoa(library.Deref(n.Track))
		t.Duration, t.HasFile = ms, t.TrackFileID > 0
		abs[t.AlbumID]++
		t.AbsoluteTrackNumber = abs[t.AlbumID]
		out = append(out, t)
		return nil
	}, args...)
	return out, err
}

// loadTrackFiles reads the files filling the tracks that match where (on
// items i), one row per file.
func (h *handler) loadTrackFiles(ctx context.Context, where string, args ...any) ([]lidTrackFile, error) {
	out := []lidTrackFile{}
	err := eachRow(ctx, h.Store.Read(), `SELECT f.id, v.title_id, COALESCE(min(i.part_id), 0), f.relative_path, lf.path, f.size, f.added_at, f.quality, f.media_info,
		COALESCE(f.release_name, ''), COALESCE(f.release_group, '')
		FROM files f JOIN versions v ON v.id = f.version_id JOIN titles t ON t.id = v.title_id JOIN library_folders lf ON lf.id = v.library_folder_id
		JOIN slots s ON s.file_id = f.id JOIN items i ON i.id = s.item_id
		WHERE t.kind = 'artist' AND t.state != 'removed' AND f.state = 'present' AND f.role = 'main' AND i.kind = 'track' AND `+where+`
		GROUP BY f.id ORDER BY min(i.part_id), f.relative_path`, func(rs *sql.Rows) error {
		var tf lidTrackFile
		var rel, root, added, quality, info string
		if err := rs.Scan(&tf.ID, &tf.ArtistID, &tf.AlbumID, &rel, &root, &tf.Size, &added, &quality, &info, &tf.SceneName, &tf.ReleaseGroup); err != nil {
			return err
		}
		tf.Path = filepath.Join(root, filepath.FromSlash(rel))
		if at := parseTime(&added); at != nil {
			tf.DateAdded = utc(*at)
		} else if at, err := time.Parse(time.RFC3339, added); err == nil {
			tf.DateAdded = utc(at)
		}
		var q mediafiles.Quality
		_ = json.Unmarshal([]byte(quality), &q)
		mi := map[string]any{}
		_ = json.Unmarshal([]byte(info), &mi)
		codec, _ := mi["audio_codec"].(string)
		if q.Audio != "" {
			codec = q.Audio
		}
		bitrate, _ := mi["bitrate"].(float64)
		tf.Quality = musicQuality(path.Ext(rel), codec, bitrate)
		tf.MediaInfo = map[string]any{"audioCodec": codec, "audioBitRate": bitrate, "audioChannels": mi["audio_channels"]}
		out = append(out, tf)
		return nil
	}, args...)
	return out, err
}

// ---------------------------------------------------------------- artists

func (h *handler) listArtists(w http.ResponseWriter, r *http.Request) {
	where, args := "1=1", []any{}
	if v := query(r, "mbId"); v != "" {
		where, args = "json_extract(source_ids, '$.musicbrainz') = ?", []any{strings.ToLower(v)}
	}
	out, err := h.loadArtists(r.Context(), where, args...)
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *handler) oneArtist(ctx context.Context, id int64) (lidArtist, bool, error) {
	out, err := h.loadArtists(ctx, "id = ?", id)
	if err != nil || len(out) == 0 {
		return lidArtist{}, false, err
	}
	return out[0], true, nil
}

func (h *handler) getArtist(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	a, found, err := h.oneArtist(r.Context(), id)
	switch {
	case err != nil:
		internalError(w, err)
	case !found:
		notFound(w)
	default:
		writeJSON(w, http.StatusOK, a)
	}
}

// lidarrID reads "lidarr:<mbid>" or "mbid:<mbid>" terms. ok is false for a
// name.
func lidarrID(term string) (string, bool) {
	kind, v, has := strings.Cut(strings.TrimSpace(term), ":")
	kind = strings.ToLower(strings.TrimSpace(kind))
	if !has || (kind != "lidarr" && kind != "mbid" && kind != "musicbrainz") {
		return "", false
	}
	return strings.ToLower(strings.TrimSpace(v)), true
}

// musicLookupError answers a failed outside lookup: busy (try later) when
// MusicBrainz is slow or a name is still being searched.
func musicLookupError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, library.ErrSearchFilling), errors.Is(err, metadata.ErrMusicBusy):
		message(w, http.StatusServiceUnavailable, "the music list is busy, try again in a minute")
	case errors.Is(err, library.ErrNoMusicSource):
		message(w, http.StatusServiceUnavailable, "Harbor has no music list (MusicBrainz) set up")
	default:
		internalError(w, err)
	}
}

func lookupArtistOf(a metadata.Artist) lidArtist {
	out := lidArtist{ArtistName: a.Name, ForeignArtistID: a.MBID, SortName: a.SortName, CleanName: cleanTitle(a.Name), Status: "continuing",
		Ended: a.Status == "ended", ArtistType: a.Type, Disambiguation: a.Disambiguation, Images: []image{}, Links: []any{}, Monitored: true,
		MonitorNewItems: "all", Genres: []string{}, Tags: []int64{}, Added: zeroDate, Folder: sanitizeFolder(a.Name, 0)}
	if out.Ended {
		out.Status = "ended"
	}
	return out
}

func (h *handler) lookupArtists(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	term := strings.TrimSpace(query(r, "term"))
	out := []lidArtist{}
	if term == "" || !h.needLibrary(w) {
		if term == "" {
			writeJSON(w, http.StatusOK, out)
		}
		return
	}
	if mbid, ok := lidarrID(term); ok {
		term = "mbid:" + mbid
	}
	list, err := h.Library.LookupArtists(ctx, term)
	if err != nil {
		musicLookupError(w, err)
		return
	}
	for _, a := range list {
		id, err := library.ArtistByMBID(ctx, h.Store.Read(), a.MBID)
		if err != nil {
			internalError(w, err)
			return
		}
		if id != 0 {
			if mine, found, err := h.oneArtist(ctx, id); err != nil {
				internalError(w, err)
				return
			} else if found {
				out = append(out, mine)
				continue
			}
		}
		out = append(out, lookupArtistOf(a))
	}
	writeJSON(w, http.StatusOK, out)
}

// artistIn is what POST and PUT /artist read.
type artistIn struct {
	ID                int64  `json:"id"`
	ForeignArtistID   string `json:"foreignArtistId"`
	Monitored         *bool  `json:"monitored"`
	MonitorNewItems   string `json:"monitorNewItems"`
	QualityProfileID  int64  `json:"qualityProfileId"`
	MetadataProfileID int64  `json:"metadataProfileId"`
	RootFolderPath    string `json:"rootFolderPath"`
	AddOptions        struct {
		Monitor                string `json:"monitor"`
		SearchForMissingAlbums bool   `json:"searchForMissingAlbums"`
	} `json:"addOptions"`
}

// addOptionsOf turns Lidarr's add choices into Harbor's.
func (h *handler) addOptionsOf(ctx context.Context, in artistIn) (library.ArtistAddOptions, *failure) {
	o := library.ArtistAddOptions{KeepUpToDate: in.Monitored, Albums: library.AlbumsNone, NewAlbums: "none", SearchAfter: in.AddOptions.SearchForMissingAlbums}
	switch strings.ToLower(in.AddOptions.Monitor) {
	case "all", "existing":
		o.Albums = library.AlbumsAll
	case "future":
		o.Albums = library.AlbumsFuture
	case "missing":
		o.Albums = library.AlbumsMissing
	case "latest":
		o.Albums = library.AlbumsLatest
	case "first":
		o.Albums = library.AlbumsFirst
	}
	switch strings.ToLower(in.MonitorNewItems) {
	case "all":
		o.NewAlbums = "all"
	case "new":
		o.NewAlbums = "new"
	}
	if in.RootFolderPath != "" {
		id, ok := h.folderByPath(ctx, in.RootFolderPath, 0)
		if !ok {
			return o, &failure{PropertyName: "RootFolderPath", ErrorMessage: "that is not one of Harbor's music folders", AttemptedValue: in.RootFolderPath}
		}
		o.LibraryFolderID = id
	}
	if in.QualityProfileID > 0 {
		var pr mediafiles.PickRules
		if database.Get(ctx, h.Store.Read(), "pick_rules", in.QualityProfileID, &pr) == nil && mediafiles.IsMusicRules(pr.Body) {
			o.PickRulesID = pr.ID
		}
	}
	mp := h.metadataProfileByID(ctx, in.MetadataProfileID)
	o.AlbumTypes, o.SecondaryTypes, o.ReleaseStatuses = mp.kinds()
	return o, nil
}

// addArtistLidarr adds an artist by its MusicBrainz id. An artist already
// in the Library answers as it is.
func (h *handler) addArtistLidarr(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var in artistIn
	if !decode(w, r, &in) || !h.needLibrary(w) {
		return
	}
	mbid := strings.ToLower(strings.TrimSpace(in.ForeignArtistID))
	if !metadata.ValidMBID(mbid) {
		refuse(w, failure{PropertyName: "ForeignArtistId", ErrorMessage: "send the artist's MusicBrainz id", AttemptedValue: in.ForeignArtistID})
		return
	}
	id, err := library.ArtistByMBID(ctx, h.Store.Read(), mbid)
	if err != nil {
		internalError(w, err)
		return
	}
	if id == 0 {
		o, bad := h.addOptionsOf(ctx, in)
		if bad != nil {
			refuse(w, *bad)
			return
		}
		var dup *library.ArtistAlreadyAddedError
		id, _, err = h.Library.AddArtist(ctx, "mbid:"+mbid, o, actor(r))
		if errors.As(err, &dup) {
			id, err = dup.TitleID, nil
		}
		if err != nil {
			h.addError(w, err)
			return
		}
	}
	a, found, err := h.oneArtist(ctx, id)
	if err != nil || !found {
		internalError(w, errors.Join(err, database.ErrNotFound))
		return
	}
	w.Header().Set("Location", "/lidarr/api/v1/artist/"+itoa(id))
	writeJSON(w, http.StatusCreated, a)
}

// addError answers a failed add in Lidarr's words.
func (h *handler) addError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, library.ErrArtistNeverAdd):
		refuse(w, failure{PropertyName: "ForeignArtistId", ErrorMessage: "this artist is on Harbor's never-add list"})
	case errors.Is(err, metadata.ErrArtistNotFound), errors.Is(err, library.ErrBadArtistID):
		refuse(w, failure{PropertyName: "ForeignArtistId", ErrorMessage: "the music list (MusicBrainz) doesn't know this artist"})
	case errors.Is(err, library.ErrNoMusicFolder):
		refuse(w, failure{PropertyName: "RootFolderPath", ErrorMessage: "Harbor has no music folder yet"})
	default:
		var fe *library.FolderError
		if errors.As(err, &fe) {
			refuse(w, failure{PropertyName: "RootFolderPath", ErrorMessage: "Harbor's music folder can't be used right now"})
			return
		}
		musicLookupError(w, err)
	}
}

// putArtist changes whether an artist is kept up to date.
func (h *handler) putArtist(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var in artistIn
	if !decode(w, r, &in) || !h.needLibrary(w) {
		return
	}
	id := in.ID
	if r.PathValue("id") != "" {
		var ok bool
		if id, ok = pathID(w, r); !ok {
			return
		}
	}
	t, err := h.title(ctx, id, "artist")
	if err != nil {
		internalError(w, err)
		return
	}
	if in.Monitored != nil && *in.Monitored != t.KeepUpToDate {
		if _, err := h.Library.Edit(ctx, t.ID, library.TitleChange{KeepUpToDate: in.Monitored}, false, actor(r)); err != nil {
			internalError(w, err)
			return
		}
	}
	a, _, err := h.oneArtist(ctx, t.ID)
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, a)
}

// ---------------------------------------------------------------- albums

func (h *handler) listAlbums(w http.ResponseWriter, r *http.Request) {
	where, args := "1=1", []any{}
	switch {
	case query(r, "artistId") != "":
		where, args = "title_id = ?", []any{atoi64(query(r, "artistId"))}
	case query(r, "foreignAlbumId") != "":
		where, args = "json_extract(source_ids, '$.musicbrainz') = ?", []any{strings.ToLower(query(r, "foreignAlbumId"))}
	case len(idsParam(r, "albumIds")) > 0:
		where = "id IN " + idList(idsParam(r, "albumIds"))
	}
	out, err := h.loadAlbums(r.Context(), where, args...)
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *handler) oneAlbum(ctx context.Context, id int64) (lidAlbum, bool, error) {
	out, err := h.loadAlbums(ctx, "id = ?", id)
	if err != nil || len(out) == 0 {
		return lidAlbum{}, false, err
	}
	return out[0], true, nil
}

func (h *handler) getAlbum(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	a, found, err := h.oneAlbum(r.Context(), id)
	switch {
	case err != nil:
		internalError(w, err)
	case !found:
		notFound(w)
	default:
		writeJSON(w, http.StatusOK, a)
	}
}

// lookupAlbumOf is an album not in the Library, as a lookup answers it.
func lookupAlbumOf(al metadata.Album, ar metadata.Artist) lidAlbum {
	a := lidAlbum{Title: al.Name, Disambiguation: al.Disambiguation, ForeignAlbumID: al.MBID, Monitored: true, AnyReleaseOk: true,
		AlbumType: lidKind(al.PrimaryType, lidPrimaryKinds), SecondaryTypes: []string{}, Releases: []any{}, Genres: []string{}, Media: []any{},
		Images: []image{}, Links: []any{}}
	for _, s := range al.SecondaryTypes {
		a.SecondaryTypes = append(a.SecondaryTypes, lidKind(s, lidSecondaryKinds))
	}
	if d := releaseDay(al.ReleaseDate); d != nil {
		a.ReleaseDate = utcPtr(d)
	}
	art := lookupArtistOf(ar)
	a.Artist = &art
	return a
}

// releaseDay reads MusicBrainz's YYYY, YYYY-MM or YYYY-MM-DD.
func releaseDay(s string) *time.Time {
	for _, layout := range []string{"2006-01-02", "2006-01", "2006"} {
		if t, err := time.Parse(layout, s); err == nil {
			return &t
		}
	}
	return nil
}

// foldWords is a name in lower case with only letters and digits, for
// telling whether a search term holds an artist's or album's name.
func foldWords(s string) string {
	var b strings.Builder
	space := false
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r > 127 {
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			b.WriteRune(r)
			space = false
		} else {
			space = true
		}
	}
	return b.String()
}

// lookupAlbums finds albums by "lidarr:<release group id>", or by a term
// holding the artist's and album's names ("Artist Album"). An album already
// in the Library comes back with its id.
func (h *handler) lookupAlbums(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	term := strings.TrimSpace(query(r, "term"))
	out := []lidAlbum{}
	if term == "" {
		writeJSON(w, http.StatusOK, out)
		return
	}
	if !h.needLibrary(w) {
		return
	}
	if h.Library.Artists == nil {
		musicLookupError(w, library.ErrNoMusicSource)
		return
	}
	if mbid, ok := lidarrID(term); ok {
		if !metadata.ValidMBID(mbid) {
			writeJSON(w, http.StatusOK, out)
			return
		}
		mine, err := h.loadAlbums(ctx, "json_extract(source_ids, '$.musicbrainz') = ?", mbid)
		if err != nil {
			internalError(w, err)
			return
		}
		if len(mine) > 0 {
			writeJSON(w, http.StatusOK, mine[:1])
			return
		}
		f, ok := h.Library.Artists.(metadata.AlbumArtistFinder)
		if !ok {
			writeJSON(w, http.StatusOK, out)
			return
		}
		artistID, err := f.AlbumArtist(ctx, mbid)
		if errors.Is(err, metadata.ErrArtistNotFound) {
			writeJSON(w, http.StatusOK, out)
			return
		}
		if err != nil {
			musicLookupError(w, err)
			return
		}
		ar, err := h.Library.Artists.Artist(ctx, artistID)
		if errors.Is(err, metadata.ErrArtistNotFound) {
			writeJSON(w, http.StatusOK, out)
			return
		}
		if err != nil {
			musicLookupError(w, err)
			return
		}
		for _, al := range ar.Albums {
			if strings.EqualFold(al.MBID, mbid) {
				out = append(out, lookupAlbumOf(al, ar))
			}
		}
		writeJSON(w, http.StatusOK, out)
		return
	}
	// By name: the artists the term names, then their albums the term names.
	whole := foldWords(term)
	people, err := h.Library.LookupArtists(ctx, term)
	if err != nil {
		musicLookupError(w, err)
		return
	}
	looked := 0
	for _, p := range people {
		name := foldWords(p.Name)
		if name == "" || !strings.Contains(whole, name) || looked >= 2 {
			continue
		}
		looked++
		rest := strings.TrimSpace(strings.Replace(whole, name, " ", 1))
		ar, err := h.Library.Artists.Artist(ctx, p.MBID)
		if err != nil {
			continue
		}
		for _, al := range ar.Albums {
			an := foldWords(al.Name)
			if an == "" || !strings.Contains(rest, an) && !strings.Contains(whole, an) {
				continue
			}
			mine, err := h.loadAlbums(ctx, "json_extract(source_ids, '$.musicbrainz') = ?", strings.ToLower(al.MBID))
			if err != nil {
				internalError(w, err)
				return
			}
			if len(mine) > 0 {
				out = append(out, mine[0])
				continue
			}
			out = append(out, lookupAlbumOf(al, ar))
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// albumIn is what POST and PUT /album read.
type albumIn struct {
	ID             int64    `json:"id"`
	ForeignAlbumID string   `json:"foreignAlbumId"`
	ArtistID       int64    `json:"artistId"`
	Monitored      *bool    `json:"monitored"`
	AlbumType      string   `json:"albumType"`
	SecondaryTypes []string `json:"secondaryTypes"`
	Artist         artistIn `json:"artist"`
	AddOptions     struct {
		SearchForNewAlbum bool `json:"searchForNewAlbum"`
	} `json:"addOptions"`
}

// albumPart finds an artist's album by its MusicBrainz id.
func (h *handler) albumPart(ctx context.Context, titleID int64, mbid string) (mediafiles.Part, bool, error) {
	ps, err := h.albumParts(ctx, "title_id = ? AND json_extract(source_ids, '$.musicbrainz') = ?", titleID, mbid)
	if err != nil || len(ps) == 0 {
		return mediafiles.Part{}, false, err
	}
	return ps[0], true, nil
}

// keepAlbum switches Keep up to date for an album. An album the artist's
// kinds leave out is taken in first, as approving a request does.
func (h *handler) keepAlbum(ctx context.Context, p mediafiles.Part, keep bool, by domain.Actor) error {
	if keep == (p.KeepUpToDate && p.Included) {
		return nil
	}
	if keep && !p.Included {
		return h.Library.IncludeAlbums(ctx, p.TitleID, []int64{p.ID}, by)
	}
	_, err := h.Library.SetAlbum(ctx, p.ID, &keep, 0, by)
	return err
}

// addAlbum adds one album: its artist first when needed (with no other
// album kept), then the album itself, kept up to date when monitored.
func (h *handler) addAlbum(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var in albumIn
	if !decode(w, r, &in) || !h.needLibrary(w) {
		return
	}
	mbid := strings.ToLower(strings.TrimSpace(in.ForeignAlbumID))
	if !metadata.ValidMBID(mbid) {
		refuse(w, failure{PropertyName: "ForeignAlbumId", ErrorMessage: "send the album's MusicBrainz id", AttemptedValue: in.ForeignAlbumID})
		return
	}
	db := h.Store.Read()
	titleID := int64(0)
	if in.ArtistID > 0 {
		if t, err := h.title(ctx, in.ArtistID, "artist"); err == nil {
			titleID = t.ID
		}
	}
	artistMBID := strings.ToLower(strings.TrimSpace(in.Artist.ForeignArtistID))
	if titleID == 0 && !metadata.ValidMBID(artistMBID) {
		if f, ok := h.Library.Artists.(metadata.AlbumArtistFinder); ok {
			if id, err := f.AlbumArtist(ctx, mbid); err == nil {
				artistMBID = strings.ToLower(id)
			}
		}
	}
	if titleID == 0 && metadata.ValidMBID(artistMBID) {
		id, err := library.ArtistByMBID(ctx, db, artistMBID)
		if err != nil {
			internalError(w, err)
			return
		}
		titleID = id
	}
	by := actor(r)
	if titleID == 0 {
		if !metadata.ValidMBID(artistMBID) {
			refuse(w, failure{PropertyName: "Artist", ErrorMessage: "send the album's artist with its MusicBrainz id"})
			return
		}
		in.Artist.ForeignArtistID = artistMBID
		o, bad := h.addOptionsOf(ctx, in.Artist)
		if bad != nil {
			refuse(w, *bad)
			return
		}
		// The asked album's own kinds are taken in, so it is included from
		// the start and gets its tracks with the add's first refresh.
		if !slices.Contains(o.AlbumTypes, strings.ToLower(in.AlbumType)) && slices.Contains(library.MainAlbumKinds, strings.ToLower(in.AlbumType)) {
			o.AlbumTypes = append(slices.Clone(o.AlbumTypes), strings.ToLower(in.AlbumType))
		}
		for _, s := range in.SecondaryTypes {
			s = strings.ToLower(s)
			if !slices.Contains(o.SecondaryTypes, s) && slices.Contains(library.ExtraAlbumKinds, s) {
				o.SecondaryTypes = append(slices.Clone(o.SecondaryTypes), s)
			}
		}
		if len(in.SecondaryTypes) == 0 && !slices.Contains(o.SecondaryTypes, "studio") {
			o.SecondaryTypes = append(slices.Clone(o.SecondaryTypes), "studio")
		}
		var dup *library.ArtistAlreadyAddedError
		id, _, err := h.Library.AddArtist(ctx, "mbid:"+artistMBID, o, by)
		if errors.As(err, &dup) {
			id, err = dup.TitleID, nil
		}
		if err != nil {
			h.addError(w, err)
			return
		}
		titleID = id
	}
	p, found, err := h.albumPart(ctx, titleID, mbid)
	if err != nil {
		internalError(w, err)
		return
	}
	if !found {
		refuse(w, failure{PropertyName: "ForeignAlbumId", ErrorMessage: "the music list (MusicBrainz) doesn't list this album for its artist", AttemptedValue: mbid})
		return
	}
	keep := in.Monitored == nil || *in.Monitored
	if err := h.keepAlbum(ctx, p, keep, by); err != nil {
		internalError(w, err)
		return
	}
	if keep && in.AddOptions.SearchForNewAlbum {
		if _, err := h.searchAlbums(ctx, []int64{p.ID}, by); err != nil {
			internalError(w, err)
			return
		}
	}
	a, _, err := h.oneAlbum(ctx, p.ID)
	if err != nil {
		internalError(w, err)
		return
	}
	w.Header().Set("Location", "/lidarr/api/v1/album/"+itoa(p.ID))
	writeJSON(w, http.StatusCreated, a)
}

// putAlbum changes whether one album is kept up to date.
func (h *handler) putAlbum(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var in albumIn
	if !decode(w, r, &in) || !h.needLibrary(w) {
		return
	}
	id := in.ID
	if r.PathValue("id") != "" {
		var ok bool
		if id, ok = pathID(w, r); !ok {
			return
		}
	}
	ps, err := h.albumParts(ctx, "id = ?", id)
	if err != nil {
		internalError(w, err)
		return
	}
	if len(ps) == 0 {
		notFound(w)
		return
	}
	if in.Monitored != nil {
		if err := h.keepAlbum(ctx, ps[0], *in.Monitored, actor(r)); err != nil {
			internalError(w, err)
			return
		}
	}
	a, _, err := h.oneAlbum(ctx, id)
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, a)
}

// monitorAlbums switches Keep up to date for several albums at once.
func (h *handler) monitorAlbums(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var in struct {
		AlbumIDs  []int64 `json:"albumIds"`
		Monitored bool    `json:"monitored"`
	}
	if !decode(w, r, &in) || !h.needLibrary(w) || !checkIDs(w, "AlbumIds", len(in.AlbumIDs)) {
		return
	}
	ps, err := h.albumParts(ctx, "id IN "+idList(in.AlbumIDs))
	if err != nil {
		internalError(w, err)
		return
	}
	for _, p := range ps {
		if err := h.keepAlbum(ctx, p, in.Monitored, actor(r)); err != nil {
			internalError(w, err)
			return
		}
	}
	out, err := h.loadAlbums(ctx, "id IN "+idList(in.AlbumIDs))
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, out)
}

// searchAlbums queues a hand search of each album in every Version of its
// artist. An album whose tracks are still being read (a just-added artist)
// is searched again a few minutes later, once they are there.
func (h *handler) searchAlbums(ctx context.Context, partIDs []int64, by domain.Actor) ([]int64, error) {
	var ids []int64
	if h.Queue == nil {
		return nil, nil
	}
	ps, err := h.albumParts(ctx, "id IN "+idList(partIDs))
	if err != nil {
		return nil, err
	}
	if len(ps) == 0 {
		return nil, database.ErrNotFound
	}
	db := h.Store.Read()
	for _, p := range ps {
		vs, err := database.Select[mediafiles.Version](ctx, db, "versions", "title_id = ? ORDER BY is_main DESC, id", p.TitleID)
		if err != nil {
			return nil, err
		}
		var tracks int
		if err := db.QueryRowContext(ctx, "SELECT count(*) FROM items WHERE part_id = ? AND kind = 'track' AND dropped_at IS NULL", p.ID).Scan(&tracks); err != nil {
			return nil, err
		}
		for _, v := range vs {
			params := map[string]any{"by_hand": true, "version_id": v.ID}
			id, _, err := h.Queue.Enqueue(ctx, jobs.KindSearchAlbum, &domain.Subject{Type: "part", ID: p.ID}, params, fmt.Sprintf("hand_search_album:%d:%d", p.ID, v.ID), by)
			if err != nil {
				return nil, err
			}
			ids = append(ids, id)
			if tracks == 0 {
				later := map[string]any{"by_hand": true, "version_id": v.ID}
				if _, _, err := h.Queue.EnqueueAt(ctx, jobs.KindSearchAlbum, &domain.Subject{Type: "part", ID: p.ID}, later,
					fmt.Sprintf("lidarr_late_search_album:%d:%d", p.ID, v.ID), by, h.now().Add(lateAlbumSearch)); err != nil {
					return nil, err
				}
			}
		}
	}
	return ids, nil
}

// lateAlbumSearch is how long after an add the album is searched again,
// when its tracks were not read yet at the first search.
const lateAlbumSearch = 4 * time.Minute

// ---------------------------------------------------------------- tracks and files

func (h *handler) listTracks(w http.ResponseWriter, r *http.Request) {
	var where string
	var args []any
	switch {
	case query(r, "albumId") != "":
		where, args = "i.part_id = ?", []any{atoi64(query(r, "albumId"))}
	case query(r, "artistId") != "":
		where, args = "i.title_id = ?", []any{atoi64(query(r, "artistId"))}
	case len(idsParam(r, "trackIds")) > 0:
		where = "i.id IN " + idList(idsParam(r, "trackIds"))
	case query(r, "albumReleaseId") != "":
		writeJSON(w, http.StatusOK, []lidTrack{})
		return
	default:
		message(w, http.StatusBadRequest, "send artistId, albumId or trackIds")
		return
	}
	out, err := h.loadTracks(r.Context(), where, args...)
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *handler) getTrack(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	out, err := h.loadTracks(r.Context(), "i.id = ?", id)
	switch {
	case err != nil:
		internalError(w, err)
	case len(out) == 0:
		notFound(w)
	default:
		writeJSON(w, http.StatusOK, out[0])
	}
}

func (h *handler) listTrackFiles(w http.ResponseWriter, r *http.Request) {
	var where string
	var args []any
	switch {
	case query(r, "albumId") != "":
		where, args = "f.id IN (SELECT s2.file_id FROM slots s2 JOIN items i2 ON i2.id = s2.item_id WHERE i2.part_id = ? AND s2.file_id IS NOT NULL)",
			[]any{atoi64(query(r, "albumId"))}
	case query(r, "artistId") != "":
		where, args = "v.title_id = ?", []any{atoi64(query(r, "artistId"))}
	case len(idsParam(r, "trackFileIds")) > 0:
		where = "f.id IN " + idList(idsParam(r, "trackFileIds"))
	default:
		message(w, http.StatusBadRequest, "send artistId, albumId or trackFileIds")
		return
	}
	out, err := h.loadTrackFiles(r.Context(), where, args...)
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *handler) getTrackFile(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	out, err := h.loadTrackFiles(r.Context(), "f.id = ?", id)
	switch {
	case err != nil:
		internalError(w, err)
	case len(out) == 0:
		notFound(w)
	default:
		writeJSON(w, http.StatusOK, out[0])
	}
}

// fileItems lists the items a file fills, with whether each is kept up to
// date, for one title kind (artist or show).
func (h *handler) fileItems(ctx context.Context, fileID int64, kind string) (int64, map[int64]bool, error) {
	tid, k, err := h.fileTitle(ctx, fileID)
	if err == nil && k != kind {
		err = sql.ErrNoRows
	}
	if err != nil {
		return 0, nil, err
	}
	items := map[int64]bool{}
	err = eachRow(ctx, h.Store.Read(), `SELECT DISTINCT i.id, i.keep_up_to_date FROM slots s JOIN items i ON i.id = s.item_id WHERE s.file_id = ?`,
		func(rs *sql.Rows) error {
			var id int64
			var keep bool
			if err := rs.Scan(&id, &keep); err != nil {
				return err
			}
			items[id] = keep
			return nil
		}, fileID)
	if err == nil && len(items) == 0 {
		err = sql.ErrNoRows
	}
	return tid, items, err
}

// removeTrackFile moves one track file to the holding folder. Its track
// stops being kept up to date, so it is not fetched again on its own; a
// hand search (Glowfin's "Delete and find again") still looks for it.
func (h *handler) removeTrackFile(ctx context.Context, fileID int64, by domain.Actor) error {
	if h.Library == nil {
		return errors.New("the Library is not ready")
	}
	tid, items, err := h.fileItems(ctx, fileID, "artist")
	if err != nil {
		return err
	}
	ids := make([]int64, 0, len(items))
	for id := range items {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	_, err = h.Library.RemoveEpisodes(ctx, tid, library.RemoveScope{TrackIDs: ids}, library.RemoveChoice{DeleteFiles: true}, true, by)
	return err
}

func (h *handler) deleteTrackFile(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	removeOutcome(w, h.removeTrackFile(r.Context(), id, actor(r)))
}

func (h *handler) deleteTrackFiles(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IDs []int64 `json:"trackFileIds"`
	}
	if !readJSONBody(w, r, &in) {
		return
	}
	var last error
	for _, id := range in.IDs {
		if err := h.removeTrackFile(r.Context(), id, actor(r)); err != nil && !errors.Is(err, sql.ErrNoRows) {
			last = err
		}
	}
	removeOutcome(w, last)
}

// ---------------------------------------------------------------- history

// artistHistory lists an artist's History rows, newest first, as Lidarr's
// /history/artist does (a plain list).
func (h *handler) artistHistory(w http.ResponseWriter, r *http.Request) {
	rows, err := h.historyRows(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	artist, album := atoi64(query(r, "artistId")), atoi64(query(r, "albumId"))
	ev := query(r, "eventType")
	rows = slices.DeleteFunc(rows, func(x historyRow) bool {
		return artist > 0 && x.ArtistID != artist || album > 0 && x.AlbumID != album ||
			ev != "" && !strings.EqualFold(x.EventType, ev) && ev != historyNumber(h.side, x.EventType)
	})
	h.fillHistory(r.Context(), rows) // HolyArrs 1.4 fills release names after filtering
	writeJSON(w, http.StatusOK, rows)
}

// itemAlbums maps track items to their album.
func itemAlbums(ctx context.Context, db *sql.DB, items []int64) (map[int64]int64, error) {
	out := map[int64]int64{}
	if len(items) == 0 {
		return out, nil
	}
	err := eachRow(ctx, db, "SELECT id, COALESCE(part_id, 0) FROM items WHERE id IN "+idList(items), func(rs *sql.Rows) error {
		var id, part int64
		if err := rs.Scan(&id, &part); err != nil {
			return err
		}
		out[id] = part
		return nil
	})
	return out, err
}

// ---------------------------------------------------------------- profiles

// musicProfileNames are the names apps gave Harbor's music Pick rules when
// they sent a quality profile, by Pick rules id.
func (h *handler) musicProfileNames(ctx context.Context) map[int64]string {
	names := map[string]string{}
	_, _ = readConfig(ctx, h.Store, h.side, "profile_names", &names)
	out := map[int64]string{}
	for k, v := range names {
		out[atoi64(k)] = v
	}
	return out
}

func (h *handler) musicRules(ctx context.Context) ([]mediafiles.PickRules, error) {
	ps, err := database.Select[mediafiles.PickRules](ctx, h.Store.Read(), "pick_rules", "1=1 ORDER BY id")
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(ps, func(p mediafiles.PickRules) bool { return !mediafiles.IsMusicRules(p.Body) }), nil
}

func musicProfileShape(id int64, name string) map[string]any {
	items := []map[string]any{}
	for _, q := range musicQualities {
		items = append(items, map[string]any{"quality": map[string]any{"id": q.ID, "name": q.Name}, "items": []any{}, "allowed": q.ID != 0})
	}
	return map[string]any{"id": id, "name": name, "upgradeAllowed": false, "cutoff": 4, "items": items,
		"minFormatScore": 0, "cutoffFormatScore": 0, "formatItems": []any{}}
}

// musicProfiles lists Harbor's music Pick rules as quality profiles.
func (h *handler) musicProfiles(w http.ResponseWriter, r *http.Request) {
	ps, err := h.musicRules(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	names := h.musicProfileNames(r.Context())
	out := []map[string]any{}
	for _, p := range ps {
		name := p.Name
		if n := names[p.ID]; n != "" {
			name = n
		}
		out = append(out, musicProfileShape(p.ID, name))
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *handler) musicProfile(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	ps, err := h.musicRules(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	names := h.musicProfileNames(r.Context())
	for _, p := range ps {
		if p.ID == id {
			name := p.Name
			if n := names[p.ID]; n != "" {
				name = n
			}
			writeJSON(w, http.StatusOK, musicProfileShape(p.ID, name))
			return
		}
	}
	notFound(w)
}

func (h *handler) musicProfileSchema(w http.ResponseWriter, _ *http.Request) {
	s := musicProfileShape(0, "")
	delete(s, "id")
	for _, it := range s["items"].([]map[string]any) {
		it["allowed"] = false
	}
	writeJSON(w, http.StatusOK, s)
}

// saveMusicProfile answers a quality profile an app sends. Harbor chooses
// music copies by its own music Pick rules, so the profile names the
// default music rules (or the ones it updates) and changes nothing else.
func (h *handler) saveMusicProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var in struct {
		Name string `json:"name"`
	}
	if !readJSONBody(w, r, &in) {
		return
	}
	ps, err := h.musicRules(ctx)
	if err != nil {
		internalError(w, err)
		return
	}
	if len(ps) == 0 {
		message(w, http.StatusConflict, "Harbor has no music Pick rules")
		return
	}
	target := ps[0]
	for _, p := range ps {
		if p.Name == mediafiles.MusicDefaultName {
			target = p
		}
	}
	if id := atoi64(r.PathValue("id")); id > 0 {
		found := false
		for _, p := range ps {
			if p.ID == id {
				target, found = p, true
			}
		}
		if !found {
			notFound(w)
			return
		}
	}
	name := strings.TrimSpace(in.Name)
	if name != "" && name != target.Name {
		names := map[string]string{}
		_, _ = readConfig(ctx, h.Store, h.side, "profile_names", &names)
		names[itoa(target.ID)] = name
		if err := saveConfig(ctx, h.Store, h.side, "profile_names", names, actor(r)); err != nil {
			internalError(w, err)
			return
		}
	}
	if name == "" {
		name = target.Name
	}
	code := http.StatusCreated
	if r.Method == http.MethodPut {
		code = http.StatusAccepted
	}
	writeJSON(w, code, musicProfileShape(target.ID, name))
}

// metaProfile is a Lidarr metadata profile: which album kinds and release
// statuses count.
type metaProfile struct {
	ID                  int64        `json:"id"`
	Name                string       `json:"name"`
	PrimaryAlbumTypes   []metaChoice `json:"primaryAlbumTypes"`
	SecondaryAlbumTypes []metaChoice `json:"secondaryAlbumTypes"`
	ReleaseStatuses     []metaChoice `json:"releaseStatuses"`
}

// metaChoice is one switch of a metadata profile. Lidarr names the inner
// object albumType for kinds and releaseStatus for statuses.
type metaChoice struct {
	AlbumType     *metaName `json:"albumType,omitempty"`
	ReleaseStatus *metaName `json:"releaseStatus,omitempty"`
	Allowed       bool      `json:"allowed"`
}

type metaName struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func (c metaChoice) name() string {
	if c.AlbumType != nil {
		return strings.ToLower(c.AlbumType.Name)
	}
	if c.ReleaseStatus != nil {
		return strings.ToLower(c.ReleaseStatus.Name)
	}
	return ""
}

// newMetaProfile builds a profile with the given kinds switched on.
func newMetaProfile(id int64, name string, primary, secondary, statuses []string) metaProfile {
	p := metaProfile{ID: id, Name: name, PrimaryAlbumTypes: []metaChoice{}, SecondaryAlbumTypes: []metaChoice{}, ReleaseStatuses: []metaChoice{}}
	on := func(list []string, n string) bool {
		return slices.ContainsFunc(list, func(x string) bool { return strings.EqualFold(x, n) })
	}
	for i, n := range lidPrimaryKinds {
		p.PrimaryAlbumTypes = append(p.PrimaryAlbumTypes, metaChoice{AlbumType: &metaName{ID: i, Name: n}, Allowed: on(primary, n)})
	}
	for i, n := range lidSecondaryKinds {
		p.SecondaryAlbumTypes = append(p.SecondaryAlbumTypes, metaChoice{AlbumType: &metaName{ID: i, Name: n}, Allowed: on(secondary, n)})
	}
	for i, n := range lidStatuses {
		p.ReleaseStatuses = append(p.ReleaseStatuses, metaChoice{ReleaseStatus: &metaName{ID: i, Name: n}, Allowed: on(statuses, n)})
	}
	return p
}

// kinds reads a profile's switches as Harbor's album kinds. A profile that
// switches nothing on gives nil, which means Harbor's music defaults.
func (p metaProfile) kinds() (primary, secondary, statuses []string) {
	pick := func(cs []metaChoice, allowed []string) []string {
		var out []string
		for _, c := range cs {
			if n := c.name(); c.Allowed && slices.Contains(allowed, n) {
				out = append(out, n)
			}
		}
		return out
	}
	return pick(p.PrimaryAlbumTypes, library.MainAlbumKinds), pick(p.SecondaryAlbumTypes, library.ExtraAlbumKinds), pick(p.ReleaseStatuses, library.PressingStatuses)
}

// metadataProfileList is the default profile (id 1, Harbor's music
// defaults) and those apps sent.
func (h *handler) metadataProfileList(ctx context.Context) []metaProfile {
	defs, err := library.ReadMusicDefaults(ctx, h.Store.Read())
	if err != nil {
		defs = library.DefaultMusic()
	}
	out := []metaProfile{newMetaProfile(1, "Standard", defs.AlbumTypes, defs.SecondaryTypes, defs.ReleaseStatuses)}
	var sent []metaProfile
	_, _ = readConfig(ctx, h.Store, h.side, "metadata_profiles", &sent)
	for _, p := range sent {
		if p.ID == 1 {
			out[0] = p
			continue
		}
		out = append(out, p)
	}
	return out
}

func (h *handler) metadataProfileByID(ctx context.Context, id int64) metaProfile {
	list := h.metadataProfileList(ctx)
	for _, p := range list {
		if p.ID == id {
			return p
		}
	}
	return list[0]
}

func (h *handler) metadataProfiles(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.metadataProfileList(r.Context()))
}

func (h *handler) metadataProfile(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	for _, p := range h.metadataProfileList(r.Context()) {
		if p.ID == id {
			writeJSON(w, http.StatusOK, p)
			return
		}
	}
	notFound(w)
}

func (h *handler) metadataProfileSchema(w http.ResponseWriter, _ *http.Request) {
	p := newMetaProfile(0, "", nil, nil, nil)
	writeJSON(w, http.StatusOK, map[string]any{"name": "", "primaryAlbumTypes": p.PrimaryAlbumTypes,
		"secondaryAlbumTypes": p.SecondaryAlbumTypes, "releaseStatuses": p.ReleaseStatuses})
}

// saveMetadataProfile keeps a profile an app sends. It decides which album
// kinds an artist added through this side includes.
func (h *handler) saveMetadataProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var in metaProfile
	if !readJSONBody(w, r, &in) {
		return
	}
	var sent []metaProfile
	_, _ = readConfig(ctx, h.Store, h.side, "metadata_profiles", &sent)
	if id := atoi64(r.PathValue("id")); id > 0 {
		in.ID = id
		if !slices.ContainsFunc(h.metadataProfileList(ctx), func(p metaProfile) bool { return p.ID == id }) {
			notFound(w)
			return
		}
	} else {
		in.ID = 2
		for _, p := range sent {
			in.ID = max(in.ID, p.ID+1)
		}
	}
	// Kept in Lidarr's full shape, so it lists back as sent.
	full := newMetaProfile(in.ID, in.Name, nil, nil, nil)
	for _, set := range []struct{ from, to []metaChoice }{{in.PrimaryAlbumTypes, full.PrimaryAlbumTypes},
		{in.SecondaryAlbumTypes, full.SecondaryAlbumTypes}, {in.ReleaseStatuses, full.ReleaseStatuses}} {
		for _, c := range set.from {
			for i := range set.to {
				if set.to[i].name() == c.name() {
					set.to[i].Allowed = c.Allowed
				}
			}
		}
	}
	sent = slices.DeleteFunc(sent, func(p metaProfile) bool { return p.ID == full.ID })
	sent = append(sent, full)
	if err := saveConfig(ctx, h.Store, h.side, "metadata_profiles", sent, actor(r)); err != nil {
		internalError(w, err)
		return
	}
	code := http.StatusCreated
	if r.Method == http.MethodPut {
		code = http.StatusAccepted
	}
	writeJSON(w, code, full)
}

// ---------------------------------------------------------------- folders and settings

// addRootFolder answers an app that adds a music folder: one of Harbor's
// own music folders answers as it is; any other is refused, because
// Harbor's folders are set in Harbor's Settings.
func (h *handler) addRootFolder(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Path string `json:"path"`
	}
	if !decode(w, r, &in) {
		return
	}
	id, ok := h.folderByPath(r.Context(), in.Path, 0)
	if !ok || id == 0 {
		refuse(w, failure{PropertyName: "Path", ErrorMessage: "Harbor's music folders are set in Harbor's Settings › Library folders", AttemptedValue: in.Path})
		return
	}
	var f mediafiles.LibraryFolder
	if err := database.Get(r.Context(), h.Store.Read(), "library_folders", id, &f); err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": f.ID, "name": f.Label, "path": f.Path, "accessible": f.Health == "ok", "freeSpace": f.FreeSpace})
}

// Lidarr's naming and tag-writing settings as they answer by default.
var (
	lidarrNaming = obj{"id": 1, "renameTracks": true, "replaceIllegalCharacters": true, "artistFolderFormat": "{Artist Name}",
		"standardTrackFormat":    "{Album Title} ({Release Year})/{Artist Name} - {Album Title} - {track:00} - {Track Title}",
		"multiDiscTrackFormat":   "{Album Title} ({Release Year})/{Medium Format} {medium:00}/{Artist Name} - {Album Title} - {track:00} - {Track Title}",
		"colonReplacementFormat": 4}
	lidarrTagWriting = obj{"id": 1, "writeAudioTags": "newFiles", "scrubAudioTags": false, "embedCoverArt": true}
)

// keptConfig answers a settings object kept as an app sent it, or the
// default. Harbor names and tags music files its own way, so these change
// nothing.
func (h *handler) keptConfig(kind string, def obj) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m := obj{}
		for k, v := range def {
			m[k] = v
		}
		if _, err := readConfig(r.Context(), h.Store, h.side, kind, &m); err != nil {
			internalError(w, err)
			return
		}
		m["id"] = 1
		writeJSON(w, http.StatusOK, m)
	}
}

func (h *handler) putKeptConfig(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in obj
		if !readJSONBody(w, r, &in) {
			return
		}
		in["id"] = 1
		if err := saveConfig(r.Context(), h.Store, h.side, kind, in, actor(r)); err != nil {
			internalError(w, err)
			return
		}
		writeJSON(w, http.StatusAccepted, in)
	}
}

// artistsInFolders finds the artists whose folder is one of the folders
// sent, holds one, or sits under one.
func (h *handler) artistsInFolders(ctx context.Context, folders []string) ([]int64, error) {
	if len(folders) == 0 {
		return nil, nil
	}
	artists, err := h.loadArtists(ctx, "1=1")
	if err != nil {
		return nil, err
	}
	var out []int64
	for _, a := range artists {
		if a.Path == "" {
			continue
		}
		home := filepath.Clean(a.Path)
		for _, f := range folders {
			f = filepath.Clean(strings.TrimSpace(f))
			if f == "." || f == "" {
				continue
			}
			if f == home || strings.HasPrefix(f, home+string(filepath.Separator)) || strings.HasPrefix(home, f+string(filepath.Separator)) {
				out = append(out, a.ID)
				break
			}
		}
	}
	return out, nil
}
