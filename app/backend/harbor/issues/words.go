package issues

import (
	"fmt"
	"strings"
	"time"
)

// kindWord names an outside service kind in plain words.
func kindWord(kind string) string {
	switch {
	case kind == "source":
		return "Search site"
	case kind == "subtitle_site":
		return "Subtitle site"
	case strings.HasPrefix(kind, "metadata_"), kind == "trakt_auth":
		return "Info source"
	case kind == "media_server":
		return "Media server"
	case kind == "arr_hook":
		return "Linked app"
	case kind == "update_feed":
		return "Update check"
	case kind == "outside_list", kind == "plex_watchlist":
		return "Outside list"
	case kind == "oidc":
		return "Sign-in service"
	case kind == "alert":
		return "Alert app"
	}
	return "Connection"
}

// siteDid is what Harbor already does while a site of this kind fails.
func siteDid(kind string) string {
	switch {
	case kind == "source":
		return "The other search sites still work."
	case kind == "subtitle_site":
		return "Angler keeps using the other subtitle sites."
	case strings.HasPrefix(kind, "metadata_"):
		return "Angler keeps what it already knows and tries again by itself."
	}
	return "Angler tries again by itself."
}

// siteLink is where a site of this kind is set up.
func siteLink(kind string) (href, button string) {
	switch {
	case kind == "source":
		return "/settings/sources", "Open search sites"
	case kind == "subtitle_site":
		return "/settings/subtitle-sites", "Open subtitle sites"
	case kind == "media_server":
		return "/settings/media-servers", "Open media servers"
	case kind == "update_feed":
		return "/settings/this-app", "Open this app"
	}
	return "/settings/connections", "Open connections"
}

// logTitle names a repeating log message.
func logTitle(sample, level string) (title, did string) {
	low := strings.ToLower(sample)
	switch {
	case strings.Contains(low, "schedules pass failed"):
		return "Angler's schedule pass keeps timing out", "Each schedule check now gets 20 seconds, and a slow one is named on the Stats tab."
	case strings.Contains(low, "deadline exceeded"), strings.Contains(low, "timed out"), strings.Contains(low, "timeout"):
		return "Something in Angler keeps running out of time", "Nothing yet. Copy the fix list and send it to Claude."
	case level == "error":
		return "The same error keeps coming up in Angler's log", "Nothing yet. Copy the fix list and send it to Claude."
	}
	return "The same warning keeps coming up in Angler's log", "Nothing yet. Copy the fix list and send it to Claude."
}

func plural(n int64, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// commas writes 1840 as 1,840.
func commas(n int64) string {
	s := itoa(n)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if neg {
		return "-" + s
	}
	return s
}

func seconds(ms int64) string {
	if ms < 10_000 {
		return fmt.Sprintf("%.1f s", float64(ms)/1000)
	}
	if ms < 120_000 {
		return fmt.Sprintf("%d s", ms/1000)
	}
	return fmt.Sprintf("%d min", ms/60_000)
}

// sinceTag says how long a problem has been around.
func sinceTag(first, now time.Time) string {
	if now.Sub(first) < 24*time.Hour {
		return "New today"
	}
	return "Since " + first.In(now.Location()).Format("Jan 2")
}
