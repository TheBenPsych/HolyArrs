package tower

// Drive went missing (fixer pick 15, Ben said yes 2026-11-30).
//
// When a drive dies outright, its folders can't be listed any more, so the
// "What is on a failing drive" card had nothing to show for it. Harbor now
// writes down every night at 4 AM which drive each of its title folders
// sits on (Unraid's shares say so on each folder, without waking the
// drives). When a drive goes missing, the card lists the titles from that
// note and "Get them all again" asks Harbor to look for each one.

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const driveMapFile = "harbor-drive-map.json"

type driveMap struct {
	Day   string              `json:"day"`
	Disks map[string][]string `json:"disks"` // disk -> "Movies/Dune (2021)"
}

func (s *Service) readDriveMap() driveMap {
	m := driveMap{Disks: map[string][]string{}}
	if s.ConfigDir == "" {
		return m
	}
	if b, err := os.ReadFile(filepath.Join(s.ConfigDir, driveMapFile)); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	if m.Disks == nil {
		m.Disks = map[string][]string{}
	}
	return m
}

// mapDrives notes the drive(s) of every title folder.
func (s *Service) mapDrives(ctx context.Context, day string) {
	if s.Store == nil || s.ConfigDir == "" {
		return
	}
	rows, err := s.Store.Read().QueryContext(ctx, `SELECT DISTINCT lf.path, v.folder_name FROM versions v
		JOIN library_folders lf ON lf.id = v.library_folder_id JOIN titles t ON t.id = v.title_id
		WHERE v.folder_name != '' AND t.state != 'removed'`)
	if err != nil {
		return
	}
	m := driveMap{Day: day, Disks: map[string][]string{}}
	found := 0
	for rows.Next() {
		var root, folder string
		if rows.Scan(&root, &folder) != nil {
			continue
		}
		disks := disksOf(filepath.Join(root, folder))
		for _, d := range disks {
			m.Disks[d] = append(m.Disks[d], filepath.Base(root)+"/"+folder)
		}
		if len(disks) > 0 {
			found++
		}
	}
	rows.Close()
	if found == 0 {
		// Not an Unraid share here (or no titles yet): keep the last good note.
		old := s.readDriveMap()
		old.Day = day
		m = old
	}
	b, _ := json.Marshal(m)
	p := filepath.Join(s.ConfigDir, driveMapFile)
	if os.WriteFile(p+".part", b, 0o600) == nil {
		_ = os.Rename(p+".part", p)
	}
}

// driveMapLoop runs the note once a night, at 4 AM.
func (s *Service) driveMapLoop(ctx context.Context) {
	t := time.NewTicker(20 * time.Minute)
	defer t.Stop()
	for {
		now := s.now()
		if now.Hour() == 4 {
			if day := now.Format("2006-01-02"); s.readDriveMap().Day != day {
				s.mapDrives(ctx, day)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// parseLocations reads Unraid's "disk1,disk3" note. Pure.
func parseLocations(raw []byte) []string {
	var out []string
	for _, x := range strings.Split(strings.Trim(string(raw), "\x00 \n"), ",") {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}
