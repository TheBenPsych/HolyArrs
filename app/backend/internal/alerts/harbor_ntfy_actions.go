package alerts

// Harbor only (not part of HolyArrs): buttons on an ntfy alert (redesign 3,
// part 6; Ben's pick 2026-11-30: Approve and Turn down right on the
// "someone asked" alert). ntfy's "http" action makes the phone itself send a
// POST to the address when the button is pressed, then clears the alert.
// The header uses ntfy's JSON form, so nothing in an address is misread.

import (
	"encoding/json"
	"net/url"
	"strings"
)

// ntfyActions is the Actions header for up to three buttons, or "".
func ntfyActions(acts []Action) string {
	type btn struct {
		Action string `json:"action"`
		Label  string `json:"label"`
		URL    string `json:"url"`
		Method string `json:"method"`
		Clear  bool   `json:"clear"`
	}
	var out []btn
	for _, a := range acts {
		label := strings.TrimSpace(a.Label)
		u, err := url.Parse(a.URL)
		if label == "" || err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || !ascii(label+a.URL) {
			continue
		}
		out = append(out, btn{Action: "http", Label: label, URL: a.URL, Method: "POST", Clear: true})
		if len(out) == 3 { // ntfy shows at most three
			break
		}
	}
	if len(out) == 0 {
		return ""
	}
	b, _ := json.Marshal(out)
	return string(b)
}

// ascii reports whether s holds only printable ASCII (it goes in a header).
func ascii(s string) bool {
	for _, r := range s {
		if r < 0x20 || r > 0x7e {
			return false
		}
	}
	return true
}
