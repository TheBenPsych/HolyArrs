package requestsdoor

import (
	"encoding/json"
	"strings"
)

// camel turns TMDB's snake_case keys into Seerr's camelCase, all the way
// down ("poster_path" -> "posterPath", "iso_3166_1" stays as it is, as in
// Seerr).
func camel(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[camelKey(k)] = camel(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i := range t {
			out[i] = camel(t[i])
		}
		return out
	}
	return v
}

func camelKey(k string) string {
	if !strings.Contains(k, "_") || strings.HasPrefix(k, "iso_") {
		return k
	}
	parts := strings.Split(k, "_")
	var b strings.Builder
	b.WriteString(parts[0])
	for _, p := range parts[1:] {
		if p == "" {
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]) + p[1:])
	}
	return b.String()
}

// decode reads a TMDB answer as camel-cased JSON.
func decode(b []byte) (map[string]any, bool) {
	m, _, ok := decodeBoth(b)
	return m, ok
}

// decodeBoth is decode with the answer as TMDB wrote it, for the few
// parts Seerr passes on unchanged.
func decodeBoth(b []byte) (map[string]any, map[string]any, bool) {
	var raw map[string]any
	if json.Unmarshal(b, &raw) != nil {
		return nil, nil, false
	}
	m, _ := camel(raw).(map[string]any)
	return m, raw, m != nil
}

// listItems sets mediaType on each item (kind when TMDB left it out) and
// drops anything that isn't a movie, show or person.
func listItems(v any, kind string) []any {
	list, _ := v.([]any)
	out := make([]any, 0, len(list))
	for _, it := range list {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		mt, _ := m["mediaType"].(string)
		if mt == "" {
			mt = kind
		}
		if mt != "movie" && mt != "tv" && mt != "person" {
			continue
		}
		m["mediaType"] = mt
		if mt == "person" {
			m["knownFor"] = listItems(m["knownFor"], "")
		}
		out = append(out, m)
	}
	return out
}

// page is a TMDB list answer as Seerr pages it.
func page(m map[string]any, kind string) map[string]any {
	results := listItems(m["results"], kind)
	return map[string]any{
		"page": numOr(m["page"], 1), "totalPages": numOr(m["totalPages"], 1),
		"totalResults": numOr(m["totalResults"], float64(len(results))), "results": results,
	}
}

func numOr(v any, or float64) any {
	if f, ok := v.(float64); ok {
		return f
	}
	return or
}

// videos turns TMDB's appended videos into Seerr's relatedVideos.
func videos(m map[string]any) []any {
	out := []any{}
	vs, _ := m["videos"].(map[string]any)
	list, _ := vs["results"].([]any)
	for _, it := range list {
		v, ok := it.(map[string]any)
		if !ok {
			continue
		}
		key, _ := v["key"].(string)
		site, _ := v["site"].(string)
		u := ""
		if strings.EqualFold(site, "YouTube") && key != "" {
			u = "https://www.youtube.com/watch?v=" + key
		}
		out = append(out, map[string]any{"url": u, "key": key, "name": v["name"], "size": v["size"], "type": v["type"], "site": site})
	}
	return out
}

// details shapes a movie or show page the way Seerr sends it.
func details(m, raw map[string]any, kind string) map[string]any {
	m["mediaType"] = kind
	m["relatedVideos"] = videos(m)
	delete(m, "videos")
	kw, _ := m["keywords"].(map[string]any)
	switch {
	case kw["keywords"] != nil:
		m["keywords"] = kw["keywords"]
	case kw["results"] != nil:
		m["keywords"] = kw["results"]
	default:
		m["keywords"] = []any{}
	}
	ext, _ := m["externalIds"].(map[string]any)
	if ext == nil {
		ext = map[string]any{}
	}
	if id, ok := m["imdbId"]; ok && ext["imdbId"] == nil {
		ext["imdbId"] = id
	}
	m["externalIds"] = ext
	if kind == "movie" {
		// Seerr passes TMDB's release dates on as they are.
		if rd, ok := raw["release_dates"]; ok {
			m["releases"] = rd
		}
		if c, ok := m["belongsToCollection"].(map[string]any); ok {
			m["collection"] = map[string]any{"id": c["id"], "name": c["name"], "posterPath": c["posterPath"], "backdropPath": c["backdropPath"]}
		}
	}
	for _, k := range []string{"recommendations", "similar"} {
		if r, ok := m[k].(map[string]any); ok {
			r["results"] = listItems(r["results"], kind)
		}
	}
	if _, ok := m["credits"].(map[string]any); !ok {
		m["credits"] = map[string]any{"cast": []any{}, "crew": []any{}}
	}
	m["watchProviders"] = []any{}
	return m
}
