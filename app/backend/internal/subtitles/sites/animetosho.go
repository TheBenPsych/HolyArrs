package sites

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/ulikunitz/xz"
)

// animetosho.org mirrors anime releases and keeps the subtitle tracks found
// inside each video as separate files. A video from a fan release usually has
// its own release on the site, so searching by the file's release name finds
// the very subtitles made for that copy. When the release name finds nothing,
// it searches by the show's name and episode number. Only anime is asked.
// The reply shapes follow Bazarr's provider (feed JSON plus xz attachments)
// and are checked against fakes only.
type animeTosho struct{ c *client }

func newAnimeTosho(c *client) *animeTosho {
	c.keyHeader = ""
	return &animeTosho{c: c}
}

// atMaxReleases is how many releases one search opens, to stay gentle.
const atMaxReleases = 3

type atEntry struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type atRelease struct {
	Files []struct {
		Filename    string `json:"filename"`
		Attachments []struct {
			ID   int64  `json:"id"`
			Type string `json:"type"`
			Info struct {
				Lang   string `json:"lang"`
				Name   string `json:"name"`
				Forced any    `json:"forced"`
			} `json:"info"`
		} `json:"attachments"`
	} `json:"files"`
}

// atLangs maps the site's three-letter codes to ours.
var atLangs = map[string]string{
	"eng": "en", "ara": "ar", "fin": "fi", "fra": "fr", "fre": "fr", "deu": "de", "ger": "de", "heb": "he", "ind": "id",
	"ita": "it", "jpn": "ja", "por": "pt", "pol": "pl", "rus": "ru", "spa": "es", "swe": "sv", "tha": "th", "tur": "tr",
	"vie": "vi", "chi": "zh", "zho": "zh", "kor": "ko", "may": "ms", "msa": "ms", "nld": "nl", "dut": "nl", "hun": "hu",
	"ces": "cs", "cze": "cs", "ron": "ro", "rum": "ro", "ukr": "uk", "hin": "hi", "fil": "tl", "tgl": "tl",
}

// atLang reads one track's language. A track with none is English, as the
// site itself assumes.
func atLang(code, name string) string {
	code = strings.ToLower(strings.TrimSpace(code))
	if code == "" || code == "und" {
		code = "eng"
	}
	l := atLangs[code]
	if l == "" {
		l = siteLang(code)
	}
	n := strings.ToLower(name)
	switch {
	case l == "pt" && (strings.Contains(n, "brazil") || strings.Contains(n, "brasil")):
		return "pt-br"
	case l == "es" && (strings.Contains(n, "latin") || strings.Contains(n, "latam")):
		return "es-419"
	}
	return l
}

func atForced(v any, name string) bool {
	switch x := v.(type) {
	case bool:
		if x {
			return true
		}
	case float64:
		if x != 0 {
			return true
		}
	case string:
		if x == "1" || strings.EqualFold(x, "true") {
			return true
		}
	}
	n := strings.ToLower(name)
	return strings.Contains(n, "signs") || strings.Contains(n, "forced")
}

// atEpisode matches an episode number in a release title: " - 07", "E07",
// "EP07" or "#07", with an optional v2.
func atEpisode(title string, ep int) bool {
	if ep <= 0 {
		return true
	}
	re := regexp.MustCompile(`(?i)(?:\s-\s|\bS\d{1,2}E|\bEP?|#)0*` + strconv.Itoa(ep) + `(?:v\d+)?(?:[^0-9]|$)`)
	return re.MatchString(title)
}

// atSeason checks a later season is named in a release title, since fan
// releases often number each season from 1. Season 1 needs no mark.
func atSeason(title string, season int) bool {
	if season <= 1 {
		return true
	}
	n := strconv.Itoa(season)
	re := regexp.MustCompile(`(?i)\bS0?` + n + `(?:E\d|\b)|\bSeason\s*` + n + `\b|\b` + n + `(?:st|nd|rd|th)\s+Season\b`)
	return re.MatchString(title)
}

// atClean turns a release name into a search: dots and underscores become
// spaces and bracketed groups stay, as the site's search reads them.
func atClean(s string) string {
	s = strings.NewReplacer(".", " ", "_", " ").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

func (a *animeTosho) Search(ctx context.Context, q Query) ([]Candidate, error) {
	if !q.Anime || strings.TrimSpace(q.Title) == "" {
		return nil, nil
	}
	langs := plainLangs(q.Languages, "pt-br", "es-419")
	if len(langs) == 0 {
		return nil, nil
	}
	type pick struct {
		e     atEntry
		exact bool
	}
	var picks []pick
	seen := map[int64]bool{}
	add := func(es []atEntry, exact bool, keep func(atEntry) bool) {
		for _, e := range es {
			if len(picks) >= atMaxReleases || e.ID <= 0 || seen[e.ID] || !keep(e) {
				continue
			}
			seen[e.ID] = true
			picks = append(picks, pick{e, exact})
		}
	}
	rel := strings.TrimSpace(q.ReleaseName)
	if rel != "" {
		es, err := a.list(ctx, atClean(rel))
		if err != nil {
			return nil, err
		}
		want := strings.ToLower(atClean(rel))
		add(es, true, func(e atEntry) bool { return strings.Contains(strings.ToLower(atClean(e.Title)), want) })
	}
	if len(picks) == 0 {
		term := q.Title
		if q.Kind == "episode" && q.Episode > 0 {
			term = fmt.Sprintf("%s %02d", q.Title, q.Episode)
		}
		es, err := a.list(ctx, term)
		if err != nil {
			return nil, err
		}
		add(es, false, func(e atEntry) bool {
			return q.Kind != "episode" || atEpisode(e.Title, q.Episode) && atSeason(e.Title, q.Season)
		})
	}
	var out []Candidate
	for _, p := range picks {
		b, err := a.c.get(ctx, "/json?show=torrent&id="+strconv.FormatInt(p.e.ID, 10), "application/json", maxSearchBody, true)
		if err != nil {
			return out, err
		}
		if b == nil {
			continue
		}
		var r atRelease
		if json.Unmarshal(b, &r) != nil {
			continue
		}
		for _, f := range r.Files {
			name := strings.TrimSuffix(path.Base(f.Filename), path.Ext(f.Filename))
			if !p.exact && q.Kind == "episode" && len(r.Files) > 1 && !atEpisode(name, q.Episode) {
				continue // a batch release: only this episode's file
			}
			for _, at := range f.Attachments {
				if at.Type != "subtitle" || at.ID <= 0 {
					continue
				}
				lang := atLang(at.Info.Lang, at.Info.Name)
				if !langWanted(langs, lang) {
					continue
				}
				c := Candidate{Site: a.c.cfg.Name, Key: strconv.FormatInt(at.ID, 10), Language: lang, Title: q.Title, Year: q.Year,
					Season: q.Season, Episode: q.Episode, Forced: atForced(at.Info.Forced, at.Info.Name), Uploader: "Anime Tosho",
					Link: fmt.Sprintf("/storage/attach/%08x/%d.xz", at.ID, at.ID)}
				names := []string{}
				if name != "" {
					names = append(names, name)
				}
				if p.e.Title != "" && p.e.Title != name {
					names = append(names, p.e.Title)
				}
				c.ReleaseNames = names
				out = append(out, c)
			}
		}
	}
	return out, nil
}

func (a *animeTosho) list(ctx context.Context, term string) ([]atEntry, error) {
	b, err := a.c.get(ctx, "/json?q="+url.QueryEscape(term), "application/json", maxSearchBody, true)
	if err != nil || b == nil {
		return nil, err
	}
	var es []atEntry
	if json.Unmarshal(b, &es) != nil {
		return nil, &Error{Kind: KindUnreadable, Msg: "the site's search answer was not readable"}
	}
	return es, nil
}

// storage is where the site keeps its subtitle files: animetosho.org beside
// the feed host, or the same host when it is not the feed (tests, mirrors).
func (a *animeTosho) storage(p string) string {
	host := a.c.base.Host
	if h, ok := strings.CutPrefix(host, "feed."); ok {
		return "https://" + h + p
	}
	return p
}

var xzMagic = []byte{0xFD, '7', 'z', 'X', 'Z', 0x00}

func (a *animeTosho) Download(ctx context.Context, c Candidate) ([]byte, error) {
	if !strings.HasPrefix(c.Link, "/storage/attach/") || strings.Contains(c.Link, "..") {
		return nil, &Error{Kind: KindUnreadable, Msg: "the site sent a link HolyArrs cannot follow"}
	}
	z, err := a.c.fetch(ctx, a.storage(c.Link), maxDownloadBody)
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(z, xzMagic) {
		return nil, &Error{Kind: KindUnreadable, Msg: "the site's download is not an xz file"}
	}
	r, err := xz.NewReader(bytes.NewReader(z))
	if err != nil {
		return nil, &Error{Kind: KindUnreadable, Msg: "the site's xz file could not be opened"}
	}
	out, err := io.ReadAll(io.LimitReader(r, maxDownloadBody+1))
	if err != nil {
		return nil, &Error{Kind: KindUnreadable, Msg: "the site's xz file could not be opened"}
	}
	if len(out) > maxDownloadBody {
		return nil, &Error{Kind: KindUnreadable, Msg: "the subtitle is too big"}
	}
	return out, nil
}
