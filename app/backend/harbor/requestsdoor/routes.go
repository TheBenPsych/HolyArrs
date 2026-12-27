package requestsdoor

import (
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

var (
	reTitle      = regexp.MustCompile(`^/(movie|tv)/([0-9]{1,12})$`)
	reTitleList  = regexp.MustCompile(`^/(movie|tv)/([0-9]{1,12})/(similar|recommendations)$`)
	reRatings    = regexp.MustCompile(`^/(movie|tv)/([0-9]{1,12})/(ratings|ratingscombined)$`)
	reSeason     = regexp.MustCompile(`^/tv/([0-9]{1,12})/season/([0-9]{1,4})$`)
	rePerson     = regexp.MustCompile(`^/person/([0-9]{1,12})$`)
	reCredits    = regexp.MustCompile(`^/person/([0-9]{1,12})/combined_credits$`)
	reCollection = regexp.MustCompile(`^/collection/([0-9]{1,12})$`)
	reDiscover   = regexp.MustCompile(`^/discover/(movies|tv)(?:/(genre|studio|network|keyword|language)/([0-9A-Za-z_-]{1,40}))?$`)
	reKeywordOld = regexp.MustCompile(`^/discover/keyword/([0-9]{1,12})/movies$`)
	reSlider     = regexp.MustCompile(`^/discover/genreslider/(movie|tv)$`)
	reRequestID  = regexp.MustCompile(`^/request/([0-9]{1,12})$`)
	reRequestDo  = regexp.MustCompile(`^/request/([0-9]{1,12})/(approve|decline|pending|retry)$`)
	reUserID     = regexp.MustCompile(`^/user/([0-9]{1,12})$`)
	reUserMore   = regexp.MustCompile(`^/user/([0-9]{1,12})/(quota|settings/main|requests|watchlist|settings/notifications|settings/permissions)$`)
	reServiceOne = regexp.MustCompile(`^/service/(radarr|sonarr)/([0-9]{1,6})$`)
	reSettingArr = regexp.MustCompile(`^/settings/(radarr|sonarr)(?:/[0-9]{1,6})?$`)
	reTvRequests = regexp.MustCompile(`^/request/tv/([0-9]{1,12})/seasons$`)
)

func (d *Door) route(q *req) {
	m, p := q.r.Method, q.path
	get := m == http.MethodGet
	switch {
	// People
	case get && p == "/auth/me":
		d.me(q)
	case get && p == "/user":
		d.users(q)
	case m == http.MethodPost && p == "/user/import-from-jellyfin":
		d.importUsers(q)
	case get && reUserID.MatchString(p):
		d.user(q, reUserID.FindStringSubmatch(p)[1])
	case get && reUserMore.MatchString(p):
		d.userMore(q, reUserMore.FindStringSubmatch(p))
	// Requests
	case p == "/request" && get:
		d.listRequests(q)
	case p == "/request" && m == http.MethodPost:
		d.makeRequest(q)
	case get && p == "/request/count":
		d.countRequests(q)
	case reRequestID.MatchString(p):
		d.oneRequest(q, reRequestID.FindStringSubmatch(p)[1])
	case m == http.MethodPost && reRequestDo.MatchString(p):
		s := reRequestDo.FindStringSubmatch(p)
		d.decide(q, s[1], s[2])
	case m == http.MethodPost && reTvRequests.MatchString(p):
		d.makeSeasons(q, reTvRequests.FindStringSubmatch(p)[1])
	// Titles
	case get && p == "/search":
		d.search(q)
	case get && p == "/discover/trending":
		d.trending(q)
	case get && (p == "/discover/movies/upcoming" || p == "/discover/tv/upcoming"):
		d.upcoming(q, strings.Contains(p, "/movies/"))
	case get && reDiscover.MatchString(p):
		d.discover(q, reDiscover.FindStringSubmatch(p))
	case get && reKeywordOld.MatchString(p):
		d.discover(q, []string{"", "movies", "keyword", reKeywordOld.FindStringSubmatch(p)[1]})
	case get && reSlider.MatchString(p):
		d.genres(q, reSlider.FindStringSubmatch(p)[1])
	case get && (p == "/genres/movie" || p == "/genres/tv"):
		d.genres(q, strings.TrimPrefix(p, "/genres/"))
	case get && reTitle.MatchString(p):
		s := reTitle.FindStringSubmatch(p)
		d.title(q, s[1], s[2])
	case get && reTitleList.MatchString(p):
		s := reTitleList.FindStringSubmatch(p)
		d.titleList(q, s[1], s[2], s[3])
	case get && reSeason.MatchString(p):
		s := reSeason.FindStringSubmatch(p)
		d.season(q, s[1], s[2])
	case get && rePerson.MatchString(p):
		d.person(q, rePerson.FindStringSubmatch(p)[1])
	case get && reCredits.MatchString(p):
		d.credits(q, reCredits.FindStringSubmatch(p)[1])
	case get && reCollection.MatchString(p):
		d.collection(q, reCollection.FindStringSubmatch(p)[1])
	case get && reRatings.MatchString(p):
		s := reRatings.FindStringSubmatch(p)
		d.ratings(q, s[1], s[2], s[3])
	// Things Glowfin and its helper set up in Seerr, which Harbor does by
	// itself: answered so nothing errors, and nothing changes.
	case get && p == "/settings/main":
		writeJSON(q.w, 200, publicSettings())
	case m == http.MethodPost && p == "/settings/main":
		writeJSON(q.w, 200, publicSettings())
	case get && (reSettingArr.MatchString(p) || p == "/service/radarr" || p == "/service/sonarr" || p == "/overrideRule"):
		writeJSON(q.w, 200, []any{})
	case get && reServiceOne.MatchString(p):
		writeJSON(q.w, 200, map[string]any{"server": map[string]any{}, "profiles": []any{}, "rootFolders": []any{}, "tags": []any{}})
	case strings.HasPrefix(p, "/settings/") || p == "/overrideRule":
		writeJSON(q.w, 200, map[string]any{})
	case get && (strings.HasPrefix(p, "/filters/") || strings.HasPrefix(p, "/watchproviders/") || p == "/watchlist" || p == "/discover/watchlist" || p == "/issue" || p == "/blocklist"):
		if p == "/discover/watchlist" || p == "/watchlist" || p == "/issue" || p == "/blocklist" {
			writeJSON(q.w, 200, map[string]any{"page": 1, "totalPages": 1, "totalResults": 0, "results": []any{}, "pageInfo": pageInfo(0, 20, 1)})
			return
		}
		writeJSON(q.w, 200, []any{})
	default:
		fail(q, http.StatusNotFound, "Angler's Requests door doesn't know "+m+" "+p)
	}
}

// tmdb reads TMDB as camel-cased JSON, answering 404/502 itself on failure.
func (d *Door) tmdb(q *req, path string, v url.Values) (map[string]any, map[string]any, bool) {
	if d.TMDB == nil {
		fail(q, http.StatusServiceUnavailable, "Angler can't look titles up right now")
		return nil, nil, false
	}
	if v == nil {
		v = url.Values{}
	}
	if v.Get("language") == "" {
		v.Set("language", "en-US")
	}
	b, err := d.TMDB(q.ctx, path, v)
	if err != nil {
		if errors.Is(err, metadata.ErrNotFound) {
			fail(q, http.StatusNotFound, "Not found")
		} else {
			fail(q, http.StatusBadGateway, "Angler couldn't reach TMDB: "+err.Error())
		}
		return nil, nil, false
	}
	m, raw, ok := decodeBoth(b)
	if !ok {
		fail(q, http.StatusBadGateway, "TMDB sent an odd answer")
		return nil, nil, false
	}
	return m, raw, true
}

func pageParam(q *req) string {
	n, err := strconv.Atoi(q.q.Get("page"))
	if err != nil || n < 1 {
		n = 1
	}
	return strconv.Itoa(min(n, 500))
}

func (d *Door) sendPage(q *req, m map[string]any, kind string) {
	out := page(m, kind)
	d.mark(q.ctx, out["results"].([]any))
	writeJSON(q.w, 200, out)
}

func (d *Door) search(q *req) {
	words := strings.TrimSpace(q.q.Get("query"))
	if words == "" {
		writeJSON(q.w, 200, map[string]any{"page": 1, "totalPages": 1, "totalResults": 0, "results": []any{}})
		return
	}
	// Porn and hentai stay out unless the asker wants to know (includeAdult=true).
	// Glowfin asks that only for a name typed in full, and warns before it shows one.
	adult := "false"
	if q.q.Get("includeAdult") == "true" {
		adult = "true"
	}
	v := url.Values{"query": {words}, "page": {pageParam(q)}, "include_adult": {adult}}
	if b, err := d.TMDB(q.ctx, "/search/multi", v); err == nil {
		if m, ok := decode(b); ok {
			d.sendPage(q, m, "")
			return
		}
	}
	// No multi search on this metadata route: movies, shows and people.
	all := []any{}
	pages, total := 1.0, 0.0
	answered := false
	var lastErr error
	for _, k := range []struct{ path, kind string }{{"/search/movie", "movie"}, {"/search/tv", "tv"}, {"/search/person", "person"}} {
		b, err := d.TMDB(q.ctx, k.path, url.Values{"query": {words}, "page": {pageParam(q)}, "include_adult": {adult}, "language": {"en-US"}})
		if err != nil {
			lastErr = err
			continue
		}
		m, ok := decode(b)
		if !ok {
			continue
		}
		answered = true
		pg := page(m, k.kind)
		all = append(all, pg["results"].([]any)...)
		if f, ok := pg["totalPages"].(float64); ok && f > pages {
			pages = f
		}
		if f, ok := pg["totalResults"].(float64); ok {
			total += f
		}
	}
	// Nobody answered: that is a failed look, not "nothing found". Glowfin
	// (and the plugin between) kept the empty answer and showed no results
	// for a real show ("the voice", 2026-12-14).
	if !answered {
		msg := "Angler couldn't reach TMDB"
		if lastErr != nil {
			msg += ": " + lastErr.Error()
		}
		fail(q, http.StatusBadGateway, msg)
		return
	}
	sortByPopularity(all)
	d.mark(q.ctx, all)
	writeJSON(q.w, 200, map[string]any{"page": numOr(nil, 1), "totalPages": pages, "totalResults": total, "results": all})
}

func sortByPopularity(list []any) {
	pop := func(v any) float64 {
		m, _ := v.(map[string]any)
		f, _ := m["popularity"].(float64)
		return f
	}
	for i := 1; i < len(list); i++ {
		for j := i; j > 0 && pop(list[j]) > pop(list[j-1]); j-- {
			list[j], list[j-1] = list[j-1], list[j]
		}
	}
}

func (d *Door) trending(q *req) {
	v := url.Values{"page": {pageParam(q)}}
	if b, err := d.TMDB(q.ctx, "/trending/all/day", url.Values{"page": {pageParam(q)}, "language": {"en-US"}}); err == nil {
		if m, ok := decode(b); ok {
			d.sendPage(q, m, "")
			return
		}
	}
	// The weekly lists Harbor's Explore uses, movies and shows mixed.
	all := []any{}
	for _, k := range []string{"movie", "tv"} {
		if m, _, ok := d.tmdbQuiet(q, "/trending/"+k+"/week", v); ok {
			all = append(all, listItems(m["results"], k)...)
		}
	}
	sortByPopularity(all)
	d.mark(q.ctx, all)
	writeJSON(q.w, 200, map[string]any{"page": 1, "totalPages": 10, "totalResults": len(all), "results": all})
}

// tmdbQuiet is tmdb without answering on failure.
func (d *Door) tmdbQuiet(q *req, path string, v url.Values) (map[string]any, map[string]any, bool) {
	if d.TMDB == nil {
		return nil, nil, false
	}
	vv := url.Values{"language": {"en-US"}}
	for k, x := range v {
		vv[k] = x
	}
	b, err := d.TMDB(q.ctx, path, vv)
	if err != nil {
		return nil, nil, false
	}
	return decodeBoth(b)
}

func (d *Door) upcoming(q *req, movies bool) {
	today := time.Now().UTC().Format("2006-01-02")
	if movies {
		if m, _, ok := d.tmdb(q, "/discover/movie", url.Values{"page": {pageParam(q)}, "primary_release_date.gte": {today}, "sort_by": {"popularity.desc"}}); ok {
			d.sendPage(q, m, "movie")
		}
		return
	}
	if m, _, ok := d.tmdb(q, "/discover/tv", url.Values{"page": {pageParam(q)}, "first_air_date.gte": {today}, "sort_by": {"popularity.desc"}}); ok {
		d.sendPage(q, m, "tv")
	}
}

// discoverParams are Seerr's discover filters and TMDB's names for them.
var discoverParams = map[string]string{
	"genre": "with_genres", "studio": "with_companies", "network": "with_networks", "keywords": "with_keywords",
	"excludeKeywords": "without_keywords", "language": "with_original_language", "sortBy": "sort_by",
	"primaryReleaseDateGte": "primary_release_date.gte", "primaryReleaseDateLte": "primary_release_date.lte",
	"firstAirDateGte": "first_air_date.gte", "firstAirDateLte": "first_air_date.lte",
	"withRuntimeGte": "with_runtime.gte", "withRuntimeLte": "with_runtime.lte",
	"voteAverageGte": "vote_average.gte", "voteAverageLte": "vote_average.lte",
	"voteCountGte": "vote_count.gte", "voteCountLte": "vote_count.lte",
	"watchRegion": "watch_region", "watchProviders": "with_watch_providers",
	"certification": "certification", "certificationGte": "certification.gte", "certificationLte": "certification.lte",
	"certificationCountry": "certification_country", "status": "with_status",
}

func (d *Door) discover(q *req, s []string) {
	kind := map[string]string{"movies": "movie", "tv": "tv"}[s[1]]
	v := url.Values{"page": {pageParam(q)}}
	for from, to := range discoverParams {
		if x := strings.TrimSpace(q.q.Get(from)); x != "" {
			v.Set(to, x)
		}
	}
	if v.Get("sort_by") == "" {
		v.Set("sort_by", "popularity.desc")
	}
	if len(s) > 3 && s[2] != "" {
		switch s[2] {
		case "genre":
			v.Set("with_genres", s[3])
		case "studio":
			v.Set("with_companies", s[3])
		case "network":
			v.Set("with_networks", s[3])
		case "keyword":
			v.Set("with_keywords", s[3])
		case "language":
			v.Set("with_original_language", s[3])
		}
	}
	if m, _, ok := d.tmdb(q, "/discover/"+kind, v); ok {
		d.sendPage(q, m, kind)
	}
}

func (d *Door) genres(q *req, kind string) {
	m, _, ok := d.tmdb(q, "/genre/"+kind+"/list", nil)
	if !ok {
		return
	}
	out := []any{}
	list, _ := m["genres"].([]any)
	for _, g := range list {
		if gm, ok := g.(map[string]any); ok {
			out = append(out, map[string]any{"id": gm["id"], "name": gm["name"], "backdrops": []any{}})
		}
	}
	writeJSON(q.w, 200, out)
}

func (d *Door) title(q *req, kind, id string) {
	appendTo := "release_dates,images,credits,recommendations,videos,keywords,translations,external_ids"
	if kind == "tv" {
		appendTo = "content_ratings,images,credits,recommendations,videos,keywords,translations,external_ids"
	}
	v := url.Values{"append_to_response": {appendTo}, "include_image_language": {"en,null"}}
	m, raw, ok := d.tmdbQuiet(q, "/"+kind+"/"+id, v)
	if !ok {
		// The exact lists Harbor's own pages ask for, then the plain page.
		alt := "release_dates,images,credits,recommendations,videos,keywords,translations"
		if kind == "tv" {
			alt = "external_ids,images,credits,content_ratings,translations,alternative_titles"
		}
		if m, raw, ok = d.tmdbQuiet(q, "/"+kind+"/"+id, url.Values{"append_to_response": {alt}, "include_image_language": {"en,null"}}); !ok {
			if m, raw, ok = d.tmdb(q, "/"+kind+"/"+id, nil); !ok {
				return
			}
		}
	}
	out := details(m, raw, kind)
	k := mkey{kind, id}
	row := d.lookup(q.ctx, []mkey{k})[k]
	if mi := row.info(k); mi != nil {
		mi["requests"] = d.titleRequests(q, kind, id)
		out["mediaInfo"] = mi
	}
	if r, ok := out["recommendations"].(map[string]any); ok {
		if list, ok := r["results"].([]any); ok {
			d.mark(q.ctx, list)
		}
	}
	writeJSON(q.w, 200, out)
}

func (d *Door) titleList(q *req, kind, id, which string) {
	if m, _, ok := d.tmdb(q, "/"+kind+"/"+id+"/"+which, url.Values{"page": {pageParam(q)}}); ok {
		d.sendPage(q, m, kind)
	}
}

func (d *Door) season(q *req, id, n string) {
	if m, _, ok := d.tmdb(q, "/tv/"+id+"/season/"+n, nil); ok {
		writeJSON(q.w, 200, m)
	}
}

func (d *Door) person(q *req, id string) {
	if m, _, ok := d.tmdb(q, "/person/"+id, nil); ok {
		writeJSON(q.w, 200, m)
	}
}

func (d *Door) credits(q *req, id string) {
	m, _, ok := d.tmdb(q, "/person/"+id+"/combined_credits", nil)
	if !ok {
		return
	}
	cast, crew := listItems(m["cast"], ""), listItems(m["crew"], "")
	d.mark(q.ctx, cast)
	d.mark(q.ctx, crew)
	writeJSON(q.w, 200, map[string]any{"id": m["id"], "cast": cast, "crew": crew})
}

func (d *Door) collection(q *req, id string) {
	m, _, ok := d.tmdb(q, "/collection/"+id, nil)
	if !ok {
		return
	}
	parts := listItems(m["parts"], "movie")
	d.mark(q.ctx, parts)
	m["parts"] = parts
	writeJSON(q.w, 200, m)
}

func pageInfo(total, size, pg int) map[string]any {
	pages := 1
	if size > 0 {
		pages = max(1, (total+size-1)/size)
	}
	return map[string]any{"pages": pages, "pageSize": size, "results": total, "page": pg}
}
