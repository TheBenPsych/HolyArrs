package tower

// "What is on a failing drive" (redesign 3, picked later; Ben's words: copy
// to another disk, re-get it all if it dies).
//
// Harbor only sees /mnt/user, not the single disks, so benflix-health.sh on
// Tower lists the title folders on any data disk with errors or a bad status
// once an hour (on-disks.json beside tower.json). Harbor matches those folder
// names to its titles. "Copy it to another disk" leaves an ask file
// (copyoff__disk3.want); benflix-health.sh copies the disk's media folder to
// the healthy disk with the most room, never deleting anything, and notes how
// it went in tower.json (copy_off). "Get them all again" is done by the page:
// it asks Harbor to look for each title, as Get missing for me does.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

// copyOff is benflix-health.sh's note about the last copy off a disk.
type copyOff struct {
	Disk  string `json:"disk"`
	To    string `json:"to"`
	State string `json:"state"` // running, done, failed, no_room
	T     int64  `json:"t"`
}

var diskName = regexp.MustCompile(`^disk[0-9]{1,2}$`)

// failingDisks are the data disks Tower says are in trouble. Pure.
func failingDisks(ds []driveRow) []DriveView {
	var out []DriveView
	for _, v := range driveViews(ds) {
		if v.Kind == "data" && v.Tone == "red" && diskName.MatchString(v.Name) {
			out = append(out, v)
		}
	}
	return out
}

// readOnDisks reads on-disks.json: disk name to title folders on it
// ("Movies/Dune (2021)").
func readOnDisks(dir string) map[string][]string {
	out := map[string][]string{}
	if dir == "" {
		return out
	}
	b, err := os.ReadFile(filepath.Join(dir, "on-disks.json"))
	if err == nil {
		_ = json.Unmarshal(b, &out)
	}
	return out
}

// FailingTitle is one title with files on a failing disk.
type FailingTitle struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

// FailingDisk is one failing disk and what is on it.
type FailingDisk struct {
	Name    string         `json:"name"`
	Label   string         `json:"label"`
	Words   string         `json:"words"`
	Note    string         `json:"note,omitempty"`
	Listed  bool           `json:"listed"` // Tower has listed its folders
	Folders int            `json:"folders"`
	Titles  []FailingTitle `json:"titles"`
	// Other is folders Harbor has no title for (music, books, games...).
	Other []string `json:"other"`
	Copy  *copyOff `json:"copy,omitempty"`
}

// failing answers GET /api/v1/harbor/tower/failing.
func (s *Service) failing(w http.ResponseWriter, r *http.Request) {
	webserver.WriteJSON(w, http.StatusOK, map[string]any{"disks": s.failingNow(r)})
}

func (s *Service) failingNow(r *http.Request) []FailingDisk {
	out := []FailingDisk{}
	tf, ok := readTowerFile(s.HealthDir)
	if !ok {
		return out
	}
	on := readOnDisks(s.HealthDir)
	for _, v := range failingDisks(tf.Drives) {
		d := FailingDisk{Name: v.Name, Label: v.Label, Words: v.Words, Note: v.Note, Titles: []FailingTitle{}, Other: []string{}}
		folders, listed := on[v.Name]
		if len(folders) == 0 {
			// A drive that's gone can't be listed: use Harbor's note from
			// the last night it was there (fixer 15).
			if m := s.readDriveMap(); len(m.Disks[v.Name]) > 0 {
				folders, listed = m.Disks[v.Name], true
				d.Note = strings.TrimSpace(d.Note + " What was on it comes from Harbor's nightly note of " + m.Day + ".")
			}
		}
		d.Listed, d.Folders = listed, len(folders)
		if tf.CopyOff != nil && tf.CopyOff.Disk == v.Name {
			d.Copy = tf.CopyOff
		}
		if r != nil && s.Store != nil {
			d.Titles, d.Other = s.matchFolders(r, folders)
		}
		out = append(out, d)
	}
	return out
}

// matchFolders finds Harbor's titles for folder names.
func (s *Service) matchFolders(r *http.Request, folders []string) ([]FailingTitle, []string) {
	titles, other := []FailingTitle{}, []string{}
	seen := map[int64]bool{}
	db := s.Store.Read()
	for _, f := range folders {
		base := path.Base(f)
		var t FailingTitle
		err := db.QueryRowContext(r.Context(), `SELECT t.id, t.name, t.kind FROM versions v JOIN titles t ON t.id = v.title_id
			WHERE lower(v.folder_name) = lower(?) AND t.state != 'removed' LIMIT 1`, base).Scan(&t.ID, &t.Name, &t.Kind)
		switch {
		case err != nil:
			if len(other) < 200 {
				other = append(other, f)
			}
		case !seen[t.ID]:
			seen[t.ID] = true
			titles = append(titles, t)
		}
	}
	sort.SliceStable(titles, func(i, j int) bool { return strings.ToLower(titles[i].Name) < strings.ToLower(titles[j].Name) })
	return titles, other
}

// copyDisk answers POST /api/v1/harbor/tower/failing/{disk}/copy.
func (s *Service) copyDisk(w http.ResponseWriter, r *http.Request) {
	disk := r.PathValue("disk")
	if !diskName.MatchString(disk) {
		webserver.Fail(w, http.StatusBadRequest, "that is not a disk name")
		return
	}
	tf, ok := readTowerFile(s.HealthDir)
	if !ok {
		webserver.Fail(w, http.StatusServiceUnavailable, "Harbor can't see Tower's drives yet. Run Glowfin's setup command on Tower once, then try again.")
		return
	}
	found := false
	for _, v := range failingDisks(tf.Drives) {
		found = found || v.Name == disk
	}
	if !found {
		webserver.Fail(w, http.StatusConflict, "That disk isn't in trouble, so nothing is copied.")
		return
	}
	dir := s.askFolder()
	if dir == "" || os.MkdirAll(dir, 0o755) != nil {
		webserver.Fail(w, http.StatusInternalServerError, "Harbor could not write the ask for Tower.")
		return
	}
	who, _ := webserver.From(r.Context())
	body, _ := json.Marshal(map[string]any{"t": s.now().Unix(), "name": disk, "action": "copyoff", "by": who.Name})
	if err := os.WriteFile(filepath.Join(dir, "copyoff__"+disk+".want"), body, 0o644); err != nil {
		webserver.Internal(w, "harbor tower", err)
		return
	}
	label, _ := driveLabel(driveRow{Name: disk})
	webserver.WriteJSON(w, http.StatusOK, map[string]any{"message": label + " starts copying to the healthy disk with the most room within a minute. Nothing is deleted."})
}

// failingAlerts are the Home lines for failing disks.
func (s *Service) failingAlerts(tf *towerFile) []Alert {
	var out []Alert
	on := readOnDisks(s.HealthDir)
	for _, v := range failingDisks(tf.Drives) {
		text := "Copy what is on it to another disk now. If it dies, Harbor can get it all again."
		if n := len(on[v.Name]); n > 0 {
			text = fmt.Sprintf("%d %s on it. %s", n, plural(n, "folder is", "folders are"), text)
		}
		if c := tf.CopyOff; c != nil && c.Disk == v.Name && (c.State == "running" || c.State == "done") {
			if c.State == "done" {
				text = "Its files were copied to disk " + strings.TrimPrefix(c.To, "disk") + ". Replace the drive when you can."
			} else {
				text = "Its files are being copied to disk " + strings.TrimPrefix(c.To, "disk") + "."
			}
		}
		out = append(out, Alert{Key: "drive:failing:" + v.Name, Level: "red", Kind: "drive", Title: v.Label + " may be failing.", Text: text, Button: "See what's on it", Href: "/tower#failing"})
	}
	return out
}
