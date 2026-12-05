package metadata

// Harbor (Batch list 1, C1; Ben 2026-12-02 "MyAnimeList first, AniList backup").
//
// The metadata server's anime map names each title the way AniList does.
// When MALNames is set (Harbor's wiring sets it to Jikan, MyAnimeList's free
// reader), an anime's names come from MyAnimeList first: the main romaji,
// English and Japanese names are MyAnimeList's, and AniList's names plus
// MyAnimeList's other names follow as extra search names. Titles with no
// MyAnimeList id, or when MyAnimeList can't be reached, keep AniList's names.

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// MALTitle is one anime's names on MyAnimeList.
type MALTitle struct {
	Romaji   string
	English  string
	Native   string
	Synonyms []string
}

// MALNames gives MyAnimeList's names for a MyAnimeList id (false when it
// has none or can't be reached). Nil leaves the anime map as the server
// sent it.
var MALNames func(ctx context.Context, mal int64) (MALTitle, bool)

// maxMALAsks bounds the MyAnimeList asks one map waits for; the rest are
// asked in the background and used the next time.
const maxMALAsks = 4

// preferMAL puts MyAnimeList's names first on every title of m it can.
func preferMAL(ctx context.Context, m *AnimeMap) {
	if MALNames == nil || len(m.Titles) == 0 {
		return
	}
	malOf := map[int64]int64{}
	for _, e := range m.Entries {
		if e.AniList > 0 && e.MAL > 0 {
			malOf[e.AniList] = e.MAL
		}
	}
	asked := 0
	for i := range m.Titles {
		t := &m.Titles[i]
		mal := malOf[t.AniList]
		if mal == 0 {
			continue
		}
		if asked >= maxMALAsks {
			go func(id int64) {
				bg, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				MALNames(bg, id)
			}(mal)
			continue
		}
		asked++
		mt, ok := MALNames(ctx, mal)
		if !ok {
			continue
		}
		t.MAL = mal
		was := []string{t.Romaji, t.English, t.Native}
		t.Romaji = firstName(mt.Romaji, t.Romaji)
		t.English = firstName(mt.English, t.English)
		t.Native = firstName(mt.Native, t.Native)
		for _, v := range append(was, mt.Synonyms...) {
			if v = strings.TrimSpace(v); v != "" {
				t.Also = append(t.Also, v)
			}
		}
	}
}

func firstName(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return strings.TrimSpace(a)
	}
	return b
}

// JikanBase is the address of Jikan, MyAnimeList's free reader.
const JikanBase = "https://api.jikan.moe/v4"

// Jikan reads anime names from MyAnimeList through Jikan (no key; it asks
// for no more than about three requests a second, so asks are spaced out),
// keeping answers a week (a miss an hour).
type Jikan struct {
	BaseURL   string
	HTTP      *http.Client
	UserAgent string

	mu    sync.Mutex
	last  time.Time
	cache map[int64]jikanKept
}

type jikanKept struct {
	t  MALTitle
	ok bool
	at time.Time
}

var errJikan = errors.New("jikan didn't answer")

// Names is MALNames for this reader.
func (j *Jikan) Names(ctx context.Context, mal int64) (MALTitle, bool) {
	now := time.Now()
	j.mu.Lock()
	if j.cache == nil {
		j.cache = map[int64]jikanKept{}
	}
	if k, ok := j.cache[mal]; ok && (k.ok && now.Sub(k.at) < 7*24*time.Hour || !k.ok && now.Sub(k.at) < time.Hour) {
		j.mu.Unlock()
		return k.t, k.ok
	}
	wait := 400*time.Millisecond - now.Sub(j.last)
	if wait < 0 {
		wait = 0
	}
	j.last = now.Add(wait)
	j.mu.Unlock()
	if wait > 0 {
		select {
		case <-ctx.Done():
			return MALTitle{}, false
		case <-time.After(wait):
		}
	}
	t, err := j.fetch(ctx, mal)
	if err != nil && ctx.Err() != nil {
		return MALTitle{}, false // ran out of time: not a real miss, ask again next time
	}
	j.mu.Lock()
	if len(j.cache) > 5000 {
		j.cache = map[int64]jikanKept{}
	}
	j.cache[mal] = jikanKept{t: t, ok: err == nil, at: time.Now()}
	j.mu.Unlock()
	return t, err == nil
}

func (j *Jikan) fetch(ctx context.Context, mal int64) (MALTitle, error) {
	base := strings.TrimRight(j.BaseURL, "/")
	if base == "" {
		base = JikanBase
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/anime/"+strconv.FormatInt(mal, 10), nil)
	if err != nil {
		return MALTitle{}, err
	}
	req.Header.Set("Accept", "application/json")
	if j.UserAgent != "" {
		req.Header.Set("User-Agent", j.UserAgent)
	}
	cl := j.HTTP
	if cl == nil {
		cl = http.DefaultClient
	}
	resp, err := cl.Do(req)
	if err != nil {
		return MALTitle{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return MALTitle{}, errJikan
	}
	var body struct {
		Data struct {
			Title         string   `json:"title"`
			TitleEnglish  string   `json:"title_english"`
			TitleJapanese string   `json:"title_japanese"`
			Synonyms      []string `json:"title_synonyms"`
		} `json:"data"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body) != nil || body.Data.Title == "" {
		return MALTitle{}, errJikan
	}
	d := body.Data
	return MALTitle{Romaji: d.Title, English: d.TitleEnglish, Native: d.TitleJapanese, Synonyms: d.Synonyms}, nil
}
