package media

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
)

// Follow artists, authors and manga (Ben 2026-11-30): new albums, books and
// chapters come in by themselves, with Undo on Home.
//
// Artists are Harbor's own: an artist is followed when new albums are kept
// (titles.new_parts_policy is not "none"). Authors are kept by Glowfin's
// helper and passed on to Chaptarr until the switch-over. Manga is the
// manga lane's followed list.

// NewsDays is how far back "New from who you follow" looks.
const NewsDays = 14

// ArtistRow is one artist on the Who you follow page.
type ArtistRow struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Following bool   `json:"following"`
	Albums    int    `json:"albums"`
}

type followingView struct {
	Artists []ArtistRow       `json:"artists"`
	Authors []json.RawMessage `json:"authors"`
	Manga   []string          `json:"manga"`
	Error   string            `json:"authors_error,omitempty"`
}

func (s *Service) artists(ctx context.Context) ([]ArtistRow, error) {
	out := []ArtistRow{}
	if s.Store == nil {
		return out, nil
	}
	rows, err := s.Store.Read().QueryContext(ctx, `SELECT t.id, t.name, t.new_parts_policy != 'none',
		(SELECT count(*) FROM parts p WHERE p.title_id = t.id AND p.kind = 'album')
		FROM titles t WHERE t.kind = 'artist' AND t.state != 'removed' ORDER BY t.sort_name`)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var a ArtistRow
		if rows.Scan(&a.ID, &a.Name, &a.Following, &a.Albums) == nil {
			out = append(out, a)
		}
	}
	return out, rows.Err()
}

func (s *Service) following(w http.ResponseWriter, r *http.Request) {
	v := followingView{Authors: []json.RawMessage{}, Manga: []string{}}
	var err error
	if v.Artists, err = s.artists(r.Context()); err != nil {
		writeErr(w, http.StatusInternalServerError, "Couldn't read the artists.")
		return
	}
	var a struct {
		Authors []json.RawMessage `json:"authors"`
	}
	if err := s.getJSON(r.Context(), "authors", &a); err != nil {
		v.Error = err.Error()
	} else if a.Authors != nil {
		v.Authors = a.Authors
	}
	if s.MangaFollowing != nil {
		v.Manga = s.MangaFollowing()
		sort.Strings(v.Manga)
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Service) followArtist(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID int64 `json:"id"`
		On bool  `json:"on"`
	}
	if readBody(r, &in) != nil || in.ID == 0 || s.Store == nil {
		writeErr(w, http.StatusBadRequest, "Which artist?")
		return
	}
	policy := "none"
	if in.On {
		policy = "future_only"
	}
	by, _ := json.Marshal(domain.System)
	err := s.Store.Write(r.Context(), func(tx *sql.Tx) error {
		_, err := tx.ExecContext(r.Context(), `UPDATE titles SET new_parts_policy = ?, updated_at = ?, updated_by = ? WHERE id = ? AND kind = 'artist'`,
			policy, database.FormatTime(time.Now()), string(by), in.ID)
		return err
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "Couldn't change that artist.")
		return
	}
	list, _ := s.artists(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"artists": list})
}

func (s *Service) unfollowManga(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title string `json:"title"`
	}
	if readBody(r, &in) != nil || strings.TrimSpace(in.Title) == "" || s.MangaUnfollow == nil {
		writeErr(w, http.StatusBadRequest, "Which manga?")
		return
	}
	if err := s.MangaUnfollow(in.Title); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"manga": s.MangaFollowing()})
}

// NewsItem is one thing that came in by itself for something followed.
type NewsItem struct {
	Kind  string `json:"kind"` // album, book, manga
	ID    int64  `json:"id,omitempty"`
	Name  string `json:"name"`
	Line  string `json:"line"`
	Here  bool   `json:"here"`
	Undo  bool   `json:"can_undo"`
	At    string `json:"at"`
	Title string `json:"title,omitempty"`
}

// MangaNews lists new chapters of followed manga (set by the caller).
var MangaNews func(since time.Time) []NewsItem

func (s *Service) albumNews(ctx context.Context, since time.Time) []NewsItem {
	out := []NewsItem{}
	if s.Store == nil {
		return out
	}
	// Only new releases: an artist's back catalogue is also added when the artist is, and that isn't news.
	rows, err := s.Store.Read().QueryContext(ctx, `SELECT p.id, p.name, t.name, COALESCE(p.release_date, ''), p.created_at, p.keep_up_to_date,
		EXISTS (SELECT 1 FROM items i JOIN slots sl ON sl.item_id = i.id WHERE i.part_id = p.id AND sl.state = 'in_library')
		FROM parts p JOIN titles t ON t.id = p.title_id
		WHERE p.kind = 'album' AND t.kind = 'artist' AND t.new_parts_policy != 'none' AND p.created_at >= ?
		  AND COALESCE(p.release_date, '') >= ? AND p.created_by NOT LIKE '%"user"%'
		ORDER BY p.created_at DESC LIMIT 30`, database.FormatTime(since), since.AddDate(0, -1, 0).Format("2006-01-02"))
	if err != nil {
		return out
	}
	defer rows.Close()
	now := time.Now().Format("2006-01-02")
	for rows.Next() {
		var n NewsItem
		var rel string
		var keep bool
		if rows.Scan(&n.ID, &n.Name, &n.Title, &rel, &n.At, &keep, &n.Here) != nil || !keep {
			continue
		}
		n.Kind = "album"
		switch {
		case n.Here:
			n.Line = n.Title + " · new album · here"
		case rel > now:
			n.Line = n.Title + " · new album · out " + dayWords(rel)
		default:
			n.Line = n.Title + " · new album · coming in"
		}
		n.Undo = !n.Here
		out = append(out, n)
	}
	return out
}

func dayWords(ymd string) string {
	t, err := time.Parse("2006-01-02", ymd)
	if err != nil {
		return ymd
	}
	if d := time.Until(t); d > 0 && d < 7*24*time.Hour {
		return t.Format("Monday")
	}
	return t.Format("Jan 2")
}

func (s *Service) news(w http.ResponseWriter, r *http.Request) {
	since := time.Now().AddDate(0, 0, -NewsDays)
	items := s.albumNews(r.Context(), since)
	var b struct {
		Books []struct {
			ID      int64  `json:"id"`
			Name    string `json:"name"`
			Author  string `json:"author"`
			Format  string `json:"format"`
			Release string `json:"release"`
			Here    bool   `json:"here"`
			Added   int64  `json:"added"`
		} `json:"books"`
	}
	if s.getJSON(r.Context(), "news", &b) == nil {
		for _, x := range b.Books {
			line := x.Author + " · " + x.Format
			switch {
			case x.Here:
				line += " · here"
			case x.Release > time.Now().Format("2006-01-02"):
				line += " · out " + dayWords(x.Release)
			default:
				line += " · coming in"
			}
			items = append(items, NewsItem{Kind: "book", ID: x.ID, Name: x.Name, Line: line, Here: x.Here, Undo: !x.Here, At: time.Unix(x.Added, 0).UTC().Format(time.RFC3339)})
		}
	}
	if MangaNews != nil {
		items = append(items, MangaNews(since)...)
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].At > items[j].At })
	if len(items) > 12 {
		items = items[:12]
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Service) undoAlbum(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID int64 `json:"id"`
	}
	if readBody(r, &in) != nil || in.ID == 0 || s.Store == nil {
		writeErr(w, http.StatusBadRequest, "Which album?")
		return
	}
	by, _ := json.Marshal(domain.System)
	now := database.FormatTime(time.Now())
	err := s.Store.Write(r.Context(), func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(r.Context(), `UPDATE parts SET keep_up_to_date = 0, updated_at = ?, updated_by = ? WHERE id = ? AND kind = 'album'`, now, string(by), in.ID); err != nil {
			return err
		}
		_, err := tx.ExecContext(r.Context(), `UPDATE items SET keep_up_to_date = 0, updated_at = ?, updated_by = ? WHERE part_id = ?`, now, string(by), in.ID)
		return err
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "Couldn't undo that album.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"words": "Undone: Harbor won't get that album."})
}
