package health

// Harbor: the "What changed" list with Undo (redesign 3, part 5; Ben said
// yes 30 Nov 2026). When a settings page or one item (a quality rule, a
// search site) is changed, the change Event also notes which values moved
// (old and new) and, when it is safe, the whole page as it was before, so
// Settings > What changed can put it back with one Undo.
//
// Safe means: no password, key or token anywhere in the page. Those pages
// still list what changed, but are put back on their own page.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
)

// changeRecorder keeps a GET answer in memory.
type changeRecorder struct {
	h    http.Header
	code int
	buf  bytes.Buffer
}

func (c *changeRecorder) Header() http.Header { return c.h }
func (c *changeRecorder) WriteHeader(code int) {
	if c.code == 0 {
		c.code = code
	}
}
func (c *changeRecorder) Write(b []byte) (int, error) {
	if c.code == 0 {
		c.code = http.StatusOK
	}
	if c.buf.Len() > maxBefore {
		return len(b), nil
	}
	return c.buf.Write(b)
}

const maxBefore = 64 << 10

// peekSettings reads what GET answers at the same address, as the person
// sees it. nil when it can't be read.
func peekSettings(h http.Handler, r *http.Request) map[string]any {
	g := r.Clone(r.Context())
	g.Method = http.MethodGet
	g.Body = http.NoBody
	g.ContentLength = 0
	g.Header = r.Header.Clone()
	g.Header.Del("Content-Type")
	g.Header.Del("Content-Length")
	rec := &changeRecorder{h: http.Header{}}
	h.ServeHTTP(rec, g)
	if rec.code != http.StatusOK || rec.buf.Len() == 0 || rec.buf.Len() > maxBefore {
		return nil
	}
	var v map[string]any
	if json.Unmarshal(rec.buf.Bytes(), &v) != nil {
		return nil
	}
	return v
}

var secretKey = regexp.MustCompile(`(?i)(pass|secret|token|api_?key|apikey|cookie|private|credential)`)

// hasSecret reports whether any key in v looks like it holds a secret with a
// value set.
func hasSecret(v any) bool {
	switch x := v.(type) {
	case map[string]any:
		for k, val := range x {
			if secretKey.MatchString(k) {
				if s, ok := val.(string); !ok || s != "" {
					if val != nil && val != false {
						return true
					}
				}
			}
			if hasSecret(val) {
				return true
			}
		}
	case []any:
		for _, val := range x {
			if hasSecret(val) {
				return true
			}
		}
	}
	return false
}

// Change is one value that moved.
type Change struct {
	Key string `json:"key"`
	Old string `json:"old"`
	New string `json:"new"`
}

func shortValue(v any) string {
	switch x := v.(type) {
	case nil:
		return "nothing"
	case bool:
		if x {
			return "on"
		}
		return "off"
	case string:
		if x == "" {
			return "empty"
		}
		if len(x) > 60 {
			return x[:57] + "..."
		}
		return x
	case float64:
		if x == float64(int64(x)) {
			return fmt.Sprint(int64(x))
		}
		return fmt.Sprint(x)
	case []any:
		parts := make([]string, 0, len(x))
		for _, e := range x {
			switch e.(type) {
			case map[string]any, []any:
				return fmt.Sprintf("%d %s", len(x), map[bool]string{true: "item", false: "items"}[len(x) == 1])
			}
			parts = append(parts, shortValue(e))
		}
		if len(parts) == 0 {
			return "none"
		}
		s := strings.Join(parts, ", ")
		if len(s) > 60 {
			s = s[:57] + "..."
		}
		return s
	}
	b, _ := json.Marshal(v)
	if len(b) > 60 {
		return string(b[:57]) + "..."
	}
	return string(b)
}

// diffSettings lists what moved between before and after, two levels deep,
// at most 12 values. Secret values never show.
func diffSettings(before, after map[string]any) []Change {
	var out []Change
	var walk func(prefix string, a, b map[string]any, depth int)
	walk = func(prefix string, a, b map[string]any, depth int) {
		keys := map[string]bool{}
		for k := range a {
			keys[k] = true
		}
		for k := range b {
			keys[k] = true
		}
		list := make([]string, 0, len(keys))
		for k := range keys {
			list = append(list, k)
		}
		sort.Strings(list)
		for _, k := range list {
			if k == "id" || k == "updated_at" || k == "created_at" || k == "in_use" {
				continue
			}
			va, vb := a[k], b[k]
			ja, _ := json.Marshal(va)
			jb, _ := json.Marshal(vb)
			if bytes.Equal(ja, jb) {
				continue
			}
			name := k
			if prefix != "" {
				name = prefix + "." + k
			}
			ma, oka := va.(map[string]any)
			mb, okb := vb.(map[string]any)
			if oka && okb && depth < 2 {
				walk(name, ma, mb, depth+1)
				continue
			}
			c := Change{Key: name, Old: shortValue(va), New: shortValue(vb)}
			if secretKey.MatchString(k) {
				c.Old, c.New = "hidden", "hidden"
			}
			out = append(out, c)
		}
	}
	walk("", before, after, 0)
	if len(out) > 12 {
		out = out[:12]
	}
	return out
}

// noteChange adds the old and new values (and, when safe, the page as it
// was) to a settings_changed Event's data.
func noteChange(data map[string]any, path string, before, after map[string]any) {
	if before == nil || after == nil {
		return
	}
	data["path"] = strings.TrimPrefix(path, "/api/v1")
	if ch := diffSettings(before, after); len(ch) > 0 {
		data["changes"] = ch
	}
	if !hasSecret(before) {
		data["before"] = before
	}
}
