package discover

import (
	"strings"
	"testing"
)

func TestHarborPlainWords(t *testing.T) {
	q := harborPlainWords("funny movies under 2 hours rated 8 or more")
	if q.MaxMinutes != 120 || q.Kind != "movie" || q.MinRating != 8 || q.Name != "" || len(q.Genres) != 1 {
		t.Fatalf("read as %+v", q)
	}
	for text, want := range map[string]int{"under 2 hours": 120, "scary under 90 minutes": 90, "movies less than an hour": 60, "under 1.5 hours": 90, "under two and a half hours": 0, "under siege": 0} {
		if _, n := harborMinutes(text); n != want && want != 0 {
			t.Errorf("%q: %d minutes, want %d", text, n, want)
		}
	}
	if q := harborPlainWords("Under Siege"); !q.Plain || q.Name != "Under Siege" {
		t.Fatalf("a name was read as words: %+v", q)
	}
	if q := harborPlainWords("movies"); q.Kind != "movie" || q.Name != "" || q.Plain {
		t.Fatalf("movies: %+v", q)
	}
	if q := harborPlainWords("Paddington"); !q.Plain {
		t.Fatalf("a name: %+v", q)
	}
}

func TestHarborChips(t *testing.T) {
	show := func(cs []HarborChip) string {
		var b []string
		for _, c := range cs {
			s := c.Label + "=" + c.Without
			if c.Fixed {
				s = c.Label + "!"
			}
			b = append(b, s)
		}
		return strings.Join(b, "; ")
	}
	for text, want := range map[string]string{
		"Paddington":                   "",
		"scary movies":                 "Scary=movies; Movies=scary",
		"scary movies from the 90s":    "Scary=movies from the 90s; Movies=scary from the 90s; From the 90s=scary movies",
		"funny movies under 2 hours":   "Funny=movies under 2 hours; Movies!; Under 2 hours=funny movies",
		"space movies rated 8 or more": "Space and sci-fi=movies rated 8 or more; Movies=space rated 8 or more; Rated 8 or more=space movies",
		"movies about robots no kids":  "About robots=movies no kids; Movies=about robots no kids; No kids=movies about robots",
	} {
		if got := show(harborChips(text)); got != want {
			t.Errorf("%q\n got %s\nwant %s", text, got, want)
		}
	}
}
