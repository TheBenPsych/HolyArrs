package media

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// A Drop folder for every kind (Ben 2026-11-30): Music, Books, Manga and
// Video. Harbor names and files anything dropped, and asks about what it
// can't work out. Music Drop and Books Drop are sorted by Glowfin's helper
// until the switch-over; Manga is the manga lane's _drop folder; Video is
// Harbor's own Drop folder (importer/harbor_drop.go).

// DropCard is one Drop folder.
type DropCard struct {
	Kind    string     `json:"kind"`
	Name    string     `json:"name"`
	Folder  string     `json:"folder"`
	Waiting int        `json:"waiting"`
	Sorted  []DropLine `json:"sorted"`
	Needs   []string   `json:"needs"`
	Note    string     `json:"note,omitempty"`
	Error   string     `json:"error,omitempty"`
}

// DropLine is one thing a Drop folder sorted.
type DropLine struct {
	Text string `json:"text"`
	At   string `json:"at"`
}

var videoExts = map[string]bool{".mkv": true, ".mp4": true, ".avi": true, ".m4v": true, ".ts": true, ".mov": true, ".wmv": true}

func countFiles(root string, ok func(string) bool) int {
	n := 0
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && strings.HasPrefix(d.Name(), ".") && p != root {
			return filepath.SkipDir
		}
		if !d.IsDir() && ok(strings.ToLower(filepath.Ext(p))) {
			n++
		}
		return nil
	})
	return n
}

// mangaDrop reads the manga lane's own drop folder: one folder per title;
// loose files straight in it are the ones Harbor can't place by itself.
func (s *Service) mangaDrop() DropCard {
	c := DropCard{Kind: "manga", Name: "Manga", Sorted: []DropLine{}, Needs: []string{}}
	if s.MangaDir == "" {
		c.Note = "Manga is off on Tower."
		return c
	}
	root := filepath.Join(s.MangaDir, "_drop")
	c.Folder = "Manga/_drop"
	_ = os.MkdirAll(root, 0o755)
	entries, _ := os.ReadDir(root)
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		if e.IsDir() {
			n := countFiles(filepath.Join(root, name), func(x string) bool { return x == ".cbz" })
			if n > 0 {
				c.Sorted = append(c.Sorted, DropLine{Text: name + " · " + plural(n, "file", "files") + " on the shelf"})
			}
			continue
		}
		if strings.EqualFold(filepath.Ext(name), ".cbz") {
			c.Needs = append(c.Needs, name)
		}
	}
	sort.Strings(c.Needs)
	c.Note = "Put each title's .cbz files in a folder named after the title. Files are linked into the shelf and never moved."
	return c
}

func (s *Service) videoDrop() DropCard {
	c := DropCard{Kind: "video", Name: "Movies and shows", Sorted: []DropLine{}, Needs: []string{}}
	dir := strings.TrimSpace(os.Getenv("HARBOR_DROP_DIR"))
	if dir == "" {
		c.Note = "Harbor's install hasn't made the Drop folder yet."
		return c
	}
	c.Folder = "Drop"
	c.Waiting = countFiles(dir, func(x string) bool { return videoExts[x] })
	if watchOnly() {
		c.Note = "Waits while Harbor only watches; anything here is filed once Harbor does the work."
	} else {
		c.Note = "Anything Harbor isn't sure about stays here for Import files by hand. Folders copied straight into Movies or Shows are found every night at 3 AM."
	}
	s.pmu.Lock()
	ns := s.loadNightScan()
	s.pmu.Unlock()
	c.Sorted = append(c.Sorted, ns.Sorted...)
	for _, u := range ns.Unsure {
		c.Needs = append(c.Needs, u+": found in your folders last night, but Harbor isn't sure what it is. Pick it on Library › Add existing.")
	}
	return c
}

func (s *Service) drops(w http.ResponseWriter, r *http.Request) {
	var h struct {
		Music DropCard `json:"music"`
		Books DropCard `json:"books"`
	}
	err := s.getJSON(r.Context(), "drops", &h)
	music, books := h.Music, h.Books
	music.Kind, music.Name, books.Kind, books.Name = "music", "Music", "books", "Books"
	if err != nil {
		music.Error, books.Error = err.Error(), err.Error()
	}
	for _, c := range []*DropCard{&music, &books} {
		if c.Sorted == nil {
			c.Sorted = []DropLine{}
		}
		if c.Needs == nil {
			c.Needs = []string{}
		}
	}
	music.Note = "Songs are named from their tags and filed in Music. Lossless files become MP3 320."
	books.Note = "Ebooks and audiobooks are named from what's inside them and filed in Books or Audiobooks."
	writeJSON(w, http.StatusOK, map[string]any{"drops": []DropCard{music, books, s.mangaDrop(), s.videoDrop()}})
}

func (s *Service) dropTell(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Kind  string `json:"kind"`
		File  string `json:"file"`
		Title string `json:"title"`
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil || json.Unmarshal(b, &in) != nil {
		writeErr(w, http.StatusBadRequest, "Couldn't read that.")
		return
	}
	if in.Kind != "manga" {
		// Music and books: the helper files them
		res, err := s.call(r.Context(), http.MethodPost, "drops/tell", strings.NewReader(string(b)))
		if err != nil {
			writeErr(w, http.StatusBadGateway, err.Error())
			return
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
			writeErr(w, http.StatusBadGateway, helperError(res.StatusCode, raw).Error())
			return
		}
		s.drops(w, r)
		return
	}
	if err := s.tellManga(in.File, in.Title); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.drops(w, r)
}

func (s *Service) tellManga(file, title string) error {
	if s.MangaDir == "" {
		return errors.New("Manga is off on Tower")
	}
	file, title = filepath.Base(file), strings.TrimSpace(title)
	if title == "" || strings.ContainsAny(title, `/\`) || strings.HasPrefix(title, ".") || strings.HasPrefix(file, ".") {
		return errors.New("Say which title it is")
	}
	root := filepath.Join(s.MangaDir, "_drop")
	src := filepath.Join(root, file)
	if _, err := os.Stat(src); err != nil {
		return errors.New("That file isn't in the drop folder any more")
	}
	dst := filepath.Join(root, title, file)
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if _, err := os.Stat(dst); err == nil {
		return errors.New("That title already has a file with this name")
	}
	return os.Rename(src, dst)
}
