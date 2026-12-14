package arrapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/jobs"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/library"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

const (
	testArtistMBID = "5b11f4ce-a62d-471e-81fc-a69a8278c7da"
	testAlbumMBID  = "1b022e01-4da6-387b-8658-8678046e4cef"
	testOtherMBID  = "2b022e01-4da6-387b-8658-8678046e4cef"
)

// musicRig is a Lidarr side over a Library with one artist, two albums
// (one kept), three tracks and one file.
type musicRig struct {
	t                    *testing.T
	st                   *database.Store
	lid                  http.Handler
	root                 string
	artist, album, other int64
	tracks               []int64
	file                 int64
}

func newMusicRig(t *testing.T) *musicRig {
	t.Helper()
	st, err := database.Open(t.TempDir(), database.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	r := &musicRig{t: t, st: st, root: filepath.Join(t.TempDir(), "Music")}
	if err := os.MkdirAll(filepath.Join(r.root, "Nirvana", "Nevermind"), 0o755); err != nil {
		t.Fatal(err)
	}
	var folder, rules int64
	err = st.Write(context.Background(), func(tx *sql.Tx) error {
		id, err := database.Insert(tx, "library_folders", &mediafiles.LibraryFolder{Path: r.root, Kind: "music", Label: "Music", Health: "ok", SameDiskAs: []int64{}}, domain.System)
		folder = id
		if err != nil {
			return err
		}
		return tx.QueryRow("SELECT id FROM pick_rules WHERE name = ?", mediafiles.MusicDefaultName).Scan(&rules)
	})
	if err != nil {
		t.Fatal(err)
	}
	pr := &pinRig{t: t, st: st}
	r.artist = pr.exec(`INSERT INTO titles (created_at, created_by, updated_at, updated_by, kind, name, sort_name, source_ids, metadata_source, why_added, state, keep_up_to_date)
		VALUES (?, '{}', ?, '{}', 'artist', 'Nirvana', 'nirvana', ?, 'musicbrainz', 'import', 'active', 1)`, pinStamp, pinStamp, `{"musicbrainz":"`+testArtistMBID+`"}`)
	ver := pr.exec(`INSERT INTO versions (created_at, created_by, updated_at, updated_by, title_id, label, pick_rules_id, library_folder_id, folder_name, is_main)
		VALUES (?, '{}', ?, '{}', ?, 'Main', ?, ?, 'Nirvana', 1)`, pinStamp, pinStamp, r.artist, rules, folder)
	r.album = pr.exec(`INSERT INTO parts (created_at, created_by, updated_at, updated_by, title_id, kind, name, release_type, release_date, keep_up_to_date, source_ids, included)
		VALUES (?, '{}', ?, '{}', ?, 'album', 'Nevermind', 'album', '1991-09-24T00:00:00Z', 1, ?, 1)`, pinStamp, pinStamp, r.artist, `{"musicbrainz":"`+testAlbumMBID+`"}`)
	r.other = pr.exec(`INSERT INTO parts (created_at, created_by, updated_at, updated_by, title_id, kind, name, release_type, keep_up_to_date, source_ids, included, secondary_types)
		VALUES (?, '{}', ?, '{}', ?, 'album', 'MTV Unplugged', 'album', 0, ?, 0, '["live"]')`, pinStamp, pinStamp, r.artist, `{"musicbrainz":"`+testOtherMBID+`"}`)
	for n, name := range []string{"Smells Like Teen Spirit", "In Bloom", "Come as You Are"} {
		it := pr.exec(`INSERT INTO items (created_at, created_by, updated_at, updated_by, title_id, part_id, kind, numbers, name, length_ms, recording_id)
			VALUES (?, '{}', ?, '{}', ?, ?, 'track', ?, ?, 300000, ?)`, pinStamp, pinStamp, r.artist, r.album, fmt.Sprintf(`{"disc":1,"track":%d}`, n+1), name, fmt.Sprintf("rec-%d", n+1))
		pr.exec(`INSERT INTO slots (created_at, created_by, updated_at, updated_by, item_id, version_id, state) VALUES (?, '{}', ?, '{}', ?, ?, 'wanted')`, pinStamp, pinStamp, it, ver)
		r.tracks = append(r.tracks, it)
	}
	rel := "Nirvana/Nevermind/01 - Smells Like Teen Spirit.flac"
	if err := os.WriteFile(filepath.Join(r.root, filepath.FromSlash(rel)), []byte("fLaC"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.file = pr.exec(`INSERT INTO files (created_at, created_by, updated_at, updated_by, version_id, relative_path, size, added_at, origin, placed_by, quality)
		VALUES (?, '{}', ?, '{}', ?, ?, 4, ?, 'imported', 'move', '{"audio":"flac"}')`, pinStamp, pinStamp, ver, rel, pinStamp)
	pr.exec("UPDATE slots SET state = 'in_library', file_id = ? WHERE item_id = ?", r.file, r.tracks[0])
	pr.exec("UPDATE files SET slot_ids = (SELECT json_array(id) FROM slots WHERE item_id = ?) WHERE id = ?", r.tracks[0], r.file)
	q := jobs.New(st, jobs.Options{})
	lib := &library.Service{Store: st, Queue: q, Now: func() time.Time { return pinClock }}
	r.lid = Lidarr(Deps{Store: st, Library: lib, Queue: q, Now: func() time.Time { return pinClock }})
	return r
}

func (r *musicRig) do(method, path, body string) (int, []byte) {
	r.t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, "/lidarr/api/v1/"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.lid.ServeHTTP(rec, req)
	b, _ := io.ReadAll(rec.Body)
	return rec.Code, b
}

func (r *musicRig) getJSON(path string, v any) {
	r.t.Helper()
	code, b := r.do("GET", path, "")
	if code != 200 {
		r.t.Fatalf("GET %s: %d %s", path, code, b)
	}
	if err := json.Unmarshal(b, v); err != nil {
		r.t.Fatalf("GET %s: %v %s", path, err, b)
	}
}

// Every GET Glowfin's music helper makes answers in Lidarr's shape, from
// Harbor's own music Library (the switch-over page's connection test
// tries the first four).
func TestLidarrSide_GlowfinReads(t *testing.T) {
	r := newMusicRig(t)
	var status map[string]any
	r.getJSON("system/status", &status)

	var artists []lidArtist
	r.getJSON("artist", &artists)
	if len(artists) != 1 || artists[0].ID != r.artist || artists[0].ForeignArtistID != testArtistMBID || artists[0].ArtistName != "Nirvana" ||
		artists[0].Path != filepath.Join(r.root, "Nirvana") || !artists[0].Monitored || artists[0].Statistics == nil ||
		artists[0].Statistics.TrackFileCount != 1 || artists[0].Statistics.TotalTrackCount != 3 || artists[0].Statistics.AlbumCount != 1 {
		t.Fatalf("artists: %+v", artists)
	}

	var albums []lidAlbum
	r.getJSON("album?artistId="+itoa(r.artist)+"&includeAllArtistAlbums=true", &albums)
	if len(albums) != 2 {
		t.Fatalf("albums: %+v", albums)
	}
	nm := albums[0]
	if nm.Title != "Nevermind" {
		nm = albums[1]
	}
	if nm.ID != r.album || nm.ForeignAlbumID != testAlbumMBID || !nm.Monitored || nm.AlbumType != "Album" || nm.Artist == nil ||
		nm.Artist.ForeignArtistID != testArtistMBID || nm.ArtistID != r.artist || nm.Statistics.TrackFileCount != 1 {
		t.Fatalf("album: %+v", nm)
	}
	var none []lidAlbum
	r.getJSON("album?artistId=999", &none) // the connection test's default id: a list, never a 404
	if len(none) != 0 {
		t.Fatalf("unknown artist's albums: %+v", none)
	}
	r.getJSON("album?foreignAlbumId="+testAlbumMBID, &albums)
	if len(albums) != 1 || albums[0].ID != r.album {
		t.Fatalf("album by MusicBrainz id: %+v", albums)
	}

	var tracks []lidTrack
	r.getJSON("track?albumId="+itoa(r.album), &tracks)
	if len(tracks) != 3 || !tracks[0].HasFile || tracks[0].TrackFileID != r.file || tracks[1].HasFile || tracks[2].AbsoluteTrackNumber != 3 ||
		tracks[0].Title != "Smells Like Teen Spirit" || tracks[0].AlbumID != r.album {
		t.Fatalf("tracks: %+v", tracks)
	}
	r.getJSON("track?artistId="+itoa(r.artist), &tracks)
	if len(tracks) != 3 {
		t.Fatalf("artist's tracks: %+v", tracks)
	}

	var files []lidTrackFile
	for _, q := range []string{"albumId=" + itoa(r.album), "artistId=" + itoa(r.artist)} {
		r.getJSON("trackfile?"+q, &files)
		if len(files) != 1 || files[0].ID != r.file || files[0].AlbumID != r.album || files[0].ArtistID != r.artist ||
			files[0].Path != filepath.Join(r.root, "Nirvana", "Nevermind", "01 - Smells Like Teen Spirit.flac") ||
			!strings.HasPrefix(fmt.Sprint(files[0].Quality["quality"]), "map[id:6 name:FLAC") || time.Time(files[0].DateAdded).IsZero() {
			t.Fatalf("trackfile?%s: %+v", q, files)
		}
	}

	var queue map[string]any
	r.getJSON("queue?page=1&pageSize=20&includeAlbum=true", &queue)
	if _, ok := queue["records"]; !ok {
		t.Fatalf("queue: %v", queue)
	}

	var profiles []map[string]any
	r.getJSON("qualityprofile", &profiles)
	if len(profiles) == 0 {
		t.Fatal("no music quality profile")
	}
	var meta []metaProfile
	r.getJSON("metadataprofile", &meta)
	if len(meta) != 1 || meta[0].ID != 1 {
		t.Fatalf("metadata profiles: %+v", meta)
	}
	var roots []map[string]any
	r.getJSON("rootfolder", &roots)
	if len(roots) != 1 || roots[0]["path"] != r.root {
		t.Fatalf("root folders: %v", roots)
	}
	var naming, tags map[string]any
	r.getJSON("config/naming", &naming)
	r.getJSON("config/metadataProvider", &tags)
	if naming["renameTracks"] != true || tags["writeAudioTags"] != "newFiles" || tags["embedCoverArt"] != true {
		t.Fatalf("settings: %v %v", naming, tags)
	}
	var clients, indexers []map[string]any
	r.getJSON("downloadclient", &clients)
	r.getJSON("indexer", &indexers)
}

// What Glowfin's helper writes: its profiles, keeping an album up to date
// or not, searching it, and deleting the extra songs of a copy.
func TestLidarrSide_GlowfinWrites(t *testing.T) {
	r := newMusicRig(t)

	// Its quality profile names Harbor's music rules; its metadata profile
	// is kept and listed back.
	code, b := r.do("POST", "qualityprofile", `{"name":"Benflix 320 MP3","items":[]}`)
	var qp map[string]any
	if code != 201 || json.Unmarshal(b, &qp) != nil || qp["name"] != "Benflix 320 MP3" {
		t.Fatalf("quality profile: %d %s", code, b)
	}
	var profiles []map[string]any
	r.getJSON("qualityprofile", &profiles)
	found := false
	for _, p := range profiles {
		found = found || p["name"] == "Benflix 320 MP3" && p["id"] == qp["id"]
	}
	if !found {
		t.Fatalf("profile not listed by its name: %v", profiles)
	}
	var schema metaProfile
	r.getJSON("metadataprofile/schema", &schema)
	for i := range schema.PrimaryAlbumTypes {
		schema.PrimaryAlbumTypes[i].Allowed = true
	}
	for i := range schema.SecondaryAlbumTypes {
		schema.SecondaryAlbumTypes[i].Allowed = schema.SecondaryAlbumTypes[i].name() == "live" || schema.SecondaryAlbumTypes[i].name() == "studio"
	}
	schema.Name = "Benflix"
	body, _ := json.Marshal(schema)
	code, b = r.do("POST", "metadataprofile", string(body))
	var mp metaProfile
	if code != 201 || json.Unmarshal(b, &mp) != nil || mp.ID < 2 {
		t.Fatalf("metadata profile: %d %s", code, b)
	}
	if p, s, _ := mp.kinds(); len(p) != 5 || len(s) != 2 {
		t.Fatalf("kinds: %v %v", p, s)
	}
	var meta []metaProfile
	r.getJSON("metadataprofile", &meta)
	if len(meta) != 2 || meta[1].Name != "Benflix" {
		t.Fatalf("metadata profiles: %+v", meta)
	}
	if code, b = r.do("PUT", "config/naming/1", `{"id":1,"renameTracks":true,"artistFolderFormat":"{Artist Name}"}`); code != 202 {
		t.Fatalf("naming: %d %s", code, b)
	}

	// Keep up to date: an album the artist's kinds leave out is taken in.
	if code, b = r.do("PUT", "album/monitor", fmt.Sprintf(`{"albumIds":[%d],"monitored":true}`, r.other)); code != 202 {
		t.Fatalf("monitor: %d %s", code, b)
	}
	var a lidAlbum
	r.getJSON("album/"+itoa(r.other), &a)
	if !a.Monitored {
		t.Fatalf("album not kept: %+v", a)
	}
	if code, b = r.do("PUT", "album/"+itoa(r.album), `{"monitored":false}`); code != 202 {
		t.Fatalf("put album: %d %s", code, b)
	}
	r.getJSON("album/"+itoa(r.album), &a)
	if a.Monitored {
		t.Fatalf("album still kept: %+v", a)
	}

	// AlbumSearch queues Harbor's hand search of the album.
	code, b = r.do("POST", "command", fmt.Sprintf(`{"name":"AlbumSearch","albumIds":[%d]}`, r.album))
	var cmd commandRecord
	if code != 201 || json.Unmarshal(b, &cmd) != nil || cmd.ID == doneID || cmd.Name != "AlbumSearch" {
		t.Fatalf("album search: %d %s", code, b)
	}
	var kind string
	if err := r.st.Read().QueryRow("SELECT kind FROM jobs WHERE id = ?", cmd.ID).Scan(&kind); err != nil || kind != jobs.KindSearchAlbum {
		t.Fatalf("job: %v %q", err, kind)
	}
	if code, b = r.do("GET", "command/"+itoa(cmd.ID), ""); code != 200 || !strings.Contains(string(b), "AlbumSearch") {
		t.Fatalf("poll: %d %s", code, b)
	}
	if code, b = r.do("POST", "command", fmt.Sprintf(`{"name":"RescanFolders","folders":[%q]}`, filepath.Join(r.root, "Nirvana", "Nevermind"))); code != 201 {
		t.Fatalf("rescan: %d %s", code, b)
	}
	if code, b = r.do("PUT", "artist/"+itoa(r.artist), `{"monitored":false}`); code != 202 {
		t.Fatalf("put artist: %d %s", code, b)
	}
	var ar lidArtist
	r.getJSON("artist/"+itoa(r.artist), &ar)
	if ar.Monitored {
		t.Fatalf("artist still kept: %+v", ar)
	}

	// Deleting a track file moves it out of the Library.
	if code, b = r.do("DELETE", "trackfile/bulk", fmt.Sprintf(`{"trackFileIds":[%d]}`, r.file)); code != 200 {
		t.Fatalf("delete: %d %s", code, b)
	}
	var files []lidTrackFile
	var tracks []lidTrack
	r.getJSON("trackfile?albumId="+itoa(r.album), &files)
	if len(files) != 0 {
		t.Fatalf("file still listed: %+v", files)
	}
	r.getJSON("track?albumId="+itoa(r.album), &tracks)
	if tracks[0].HasFile || tracks[0].Monitored {
		t.Fatalf("deleted track still has its file or is still kept: %+v", tracks[0])
	}
	if _, err := os.Stat(filepath.Join(r.root, "Nirvana", "Nevermind", "01 - Smells Like Teen Spirit.flac")); !os.IsNotExist(err) {
		t.Fatalf("file still in the Library folder: %v", err)
	}
	if code, _ = r.do("DELETE", "trackfile/"+itoa(r.file), ""); code != 404 {
		t.Fatalf("second delete: %d", code)
	}
}

// lidFakeArtists is a music list with one new artist and two albums.
type lidFakeArtists struct{ a metadata.Artist }

func (f *lidFakeArtists) SearchArtists(context.Context, string) ([]metadata.Artist, error) {
	return []metadata.Artist{f.a}, nil
}

func (f *lidFakeArtists) Artist(_ context.Context, mbid string) (metadata.Artist, error) {
	if mbid == f.a.MBID {
		return f.a, nil
	}
	return metadata.Artist{}, metadata.ErrArtistNotFound
}

func (f *lidFakeArtists) Pressings(context.Context, string) ([]metadata.Pressing, error) {
	return nil, nil
}

func (f *lidFakeArtists) AlbumArtist(_ context.Context, album string) (string, error) {
	for _, al := range f.a.Albums {
		if al.MBID == album {
			return f.a.MBID, nil
		}
	}
	return "", metadata.ErrArtistNotFound
}

const (
	newArtistMBID = "a0000000-0000-0000-0000-0000000000aa"
	newAlbumMBID  = "10000000-0000-0000-0000-0000000000aa"
	newLiveMBID   = "10000000-0000-0000-0000-0000000000ab"
)

// Glowfin asks for a song: it looks the album up by its MusicBrainz id,
// adds it (Harbor adds the artist with no other album kept), then
// searches it.
func TestLidarrSide_GlowfinAddsAnAlbum(t *testing.T) {
	r := newMusicRig(t)
	fake := &lidFakeArtists{a: metadata.Artist{MBID: newArtistMBID, Name: "Lab Band", Status: "running", Albums: []metadata.Album{
		{MBID: newAlbumMBID, Name: "First Light", PrimaryType: "album", ReleaseDate: "2020-03-06"},
		{MBID: newLiveMBID, Name: "Live Night", PrimaryType: "album", SecondaryTypes: []string{"live"}, ReleaseDate: "2021"},
	}}}
	q := jobs.New(r.st, jobs.Options{})
	lib := &library.Service{Store: r.st, Queue: q, Artists: fake, Now: func() time.Time { return pinClock }}
	r.lid = Lidarr(Deps{Store: r.st, Library: lib, Queue: q, Now: func() time.Time { return pinClock }})

	var found []lidAlbum
	r.getJSON("album/lookup?term=lidarr:"+newLiveMBID, &found)
	if len(found) != 1 || found[0].ID != 0 || found[0].Title != "Live Night" || found[0].Artist == nil || found[0].Artist.ForeignArtistID != newArtistMBID ||
		found[0].AlbumType != "Album" || len(found[0].SecondaryTypes) != 1 {
		t.Fatalf("lookup: %+v", found)
	}
	r.getJSON("album/lookup?term="+url.QueryEscape("Lab Band First Light"), &found)
	if len(found) != 1 || found[0].ForeignAlbumID != newAlbumMBID {
		t.Fatalf("lookup by name: %+v", found)
	}

	// Added as Glowfin sends it: the lookup answer with its own choices.
	body := map[string]any{}
	r.getJSON("album/lookup?term=lidarr:"+newLiveMBID, &[]any{})
	b0, _ := json.Marshal(found[0])
	_ = json.Unmarshal(b0, &body)
	body["foreignAlbumId"], body["title"] = newLiveMBID, "Live Night"
	body["secondaryTypes"] = []string{"Live"}
	body["monitored"], body["anyReleaseOk"] = true, true
	body["addOptions"] = map[string]any{"searchForNewAlbum": false}
	art := body["artist"].(map[string]any)
	art["qualityProfileId"], art["metadataProfileId"], art["rootFolderPath"] = 999, 1, r.root
	art["monitored"], art["monitorNewItems"] = true, "none"
	art["addOptions"] = map[string]any{"monitor": "none", "searchForMissingAlbums": false}
	raw, _ := json.Marshal(body)
	code, b := r.do("POST", "album", string(raw))
	var added lidAlbum
	if code != 201 || json.Unmarshal(b, &added) != nil || added.ID == 0 || added.ArtistID == 0 || !added.Monitored || added.ForeignAlbumID != newLiveMBID {
		t.Fatalf("add album: %d %s", code, b)
	}
	// The artist's other album is not kept.
	var albums []lidAlbum
	r.getJSON("album?artistId="+itoa(added.ArtistID), &albums)
	if len(albums) != 2 {
		t.Fatalf("albums: %+v", albums)
	}
	for _, a := range albums {
		if a.ForeignAlbumID == newAlbumMBID && a.Monitored {
			t.Fatalf("other album kept: %+v", a)
		}
	}
	var artists []lidArtist
	r.getJSON("artist", &artists)
	if len(artists) != 2 {
		t.Fatalf("artists: %+v", artists)
	}
	// Adding it again answers the same album; adding the artist again
	// answers the same artist.
	if code, b = r.do("POST", "album", string(raw)); code != 201 || !strings.Contains(string(b), `"id":`+itoa(added.ID)+`,`) {
		t.Fatalf("add again: %d %s", code, b)
	}
	code, b = r.do("POST", "artist", `{"foreignArtistId":"`+newArtistMBID+`","monitored":true,"addOptions":{"monitor":"none"}}`)
	if code != 201 || !strings.Contains(string(b), `"id":`+itoa(added.ArtistID)+`,`) {
		t.Fatalf("add artist again: %d %s", code, b)
	}
	// A search of an album whose tracks are not read yet also comes back
	// a few minutes later.
	if code, b = r.do("POST", "command", fmt.Sprintf(`{"name":"AlbumSearch","albumIds":[%d]}`, added.ID)); code != 201 {
		t.Fatalf("search: %d %s", code, b)
	}
	var n int
	if err := r.st.Read().QueryRow("SELECT count(*) FROM jobs WHERE kind = ? AND dedupe_key LIKE 'lidarr_late_search_album:%'", jobs.KindSearchAlbum).Scan(&n); err != nil || n != 1 {
		t.Fatalf("late search: %v %d", err, n)
	}
	var people []lidArtist
	r.getJSON("artist/lookup?term=lidarr:"+newArtistMBID, &people)
	if len(people) != 1 || people[0].ID != added.ArtistID {
		t.Fatalf("artist lookup: %+v", people)
	}
}

// Glowfin's "Delete and find again" reads the artist's History and marks
// the copy's grab as failed.
func TestLidarrSide_History(t *testing.T) {
	r := newMusicRig(t)
	var slot int64
	if err := r.st.Read().QueryRow("SELECT id FROM slots WHERE item_id = ?", r.tracks[0]).Scan(&slot); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	e := domain.Event{Kind: "download_sent", TitleID: &r.artist, SlotID: &slot, Summary: "Sent", Data: map[string]any{"release": "Nirvana-Nevermind-FLAC-1991-GRP"}}
	if err := r.st.AddEvent(ctx, &e); err != nil {
		t.Fatal(err)
	}
	var rows []historyRow
	r.getJSON(fmt.Sprintf("history/artist?artistId=%d&albumId=%d", r.artist, r.album), &rows)
	if len(rows) != 1 || rows[0].EventType != "grabbed" || rows[0].AlbumID != r.album || rows[0].ArtistID != r.artist || rows[0].SourceTitle == "" {
		t.Fatalf("history: %+v", rows)
	}
	r.getJSON(fmt.Sprintf("history/artist?artistId=%d&albumId=%d", r.artist, r.other), &rows)
	if len(rows) != 0 {
		t.Fatalf("other album's history: %+v", rows)
	}
}

// Glowfin's Bad copy deletes an episode file on the Sonarr side: the file
// leaves the Library and the episode stays kept, so a new copy is found.
func TestSonarrSide_DeleteEpisodeFile(t *testing.T) {
	r := newPinRig(t)
	title, items := r.show("Bad Copy Show", "777", true, 2, func(k int) string { return pinDay(-k) })
	var root, folder string
	if err := r.st.Read().QueryRow("SELECT lf.path, v.folder_name FROM versions v JOIN library_folders lf ON lf.id = v.library_folder_id WHERE v.title_id = ?", title).Scan(&root, &folder); err != nil {
		t.Fatal(err)
	}
	rel := folder + "/Season 01/e1.mkv"
	if err := os.MkdirAll(filepath.Join(root, folder, "Season 01"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(rel)), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	file := r.exec(`INSERT INTO files (created_at, created_by, updated_at, updated_by, version_id, relative_path, added_at, origin, placed_by, slot_ids)
		SELECT ?, '{}', ?, '{}', version_id, ?, ?, 'imported', 'move', json_array(id) FROM slots WHERE item_id = ?`, pinStamp, pinStamp, rel, pinStamp, items[0])
	r.exec("UPDATE slots SET state = 'in_library', file_id = ? WHERE item_id = ?", file, items[0])
	lib := &library.Service{Store: r.st, Now: func() time.Time { return pinClock }}
	// Harbor turns "Let these apps delete files" on when Sonarr moves over.
	r.son = Sonarr(Deps{Store: r.st, Library: lib, Now: func() time.Time { return pinClock }, DeleteFiles: func(context.Context) bool { return true }})
	if code, b := r.send("DELETE", "episodefile/"+itoa(file), ""); code != 200 {
		t.Fatalf("delete: %d %s", code, b)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); !os.IsNotExist(err) {
		t.Fatalf("file still there: %v", err)
	}
	var keep bool
	var state string
	if err := r.st.Read().QueryRow("SELECT i.keep_up_to_date, s.state FROM items i JOIN slots s ON s.item_id = i.id WHERE i.id = ?", items[0]).Scan(&keep, &state); err != nil || !keep || state != "wanted" {
		t.Fatalf("episode after delete: keep %v state %q %v", keep, state, err)
	}
}
