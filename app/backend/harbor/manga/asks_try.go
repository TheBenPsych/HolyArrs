package manga

// One try at a manga ask, and what it honestly means (issue check
// 2026-12-23, pick 9). "Not found" is final in Glowfin, so it is only said
// once the sites really answered. Silent sites and a manga with no chapters
// yet are "trouble" with a time for the next try.

import (
	"context"
	"sort"
	"strings"
	"time"
)

const (
	// askTries is how many counted tries end an ask; Glowfin then says it
	// can't be had. Silence from every site is never counted.
	askTries  = 3
	askAgain  = time.Hour
	emptyNext = 6 * time.Hour
)

func notYet(next string) bool {
	t, err := time.Parse(time.RFC3339, next)
	return err == nil && time.Now().Before(t)
}

func tryAsk(ctx context.Context, eng searcher, get func(context.Context, string, []Found) GetResult, a Ask, tried int, rules SiteRules, following []Followed) AskDone {
	now := time.Now().UTC()
	names := askNames(a)
	d := AskDone{ID: a.ID, Tries: tried + 1, At: now.Format(time.RFC3339)}
	title := a.Title
	// Already following it (Ben pressed Get in Harbor, or asked twice). One
	// without a single chapter so far is looked for again.
	if f, ok := followedAs(following, names); ok {
		if f.Total > 0 {
			d.State, d.Shelf, d.Note = "got", f.Title, "Angler was already getting this one"
			return d
		}
		title = f.Title
	}
	silent := map[string]bool{}
	asked := map[string]bool{}
	answered := false
	empty, trouble := "", ""
	for _, n := range names {
		c, cancel := context.WithTimeout(ctx, 2*time.Minute)
		res, err := eng.Search(c, n, rules)
		cancel()
		if err != nil {
			continue
		}
		for _, f := range res.Failed {
			silent[f] = true
		}
		answered = answered || len(res.Failed) == 0 || len(res.Failed) < res.Sites
		for _, h := range pickHits(res.Hits, names) {
			if asked[h.Key+h.On[0].Site] {
				continue
			}
			asked[h.Key+h.On[0].Site] = true
			gc, gcancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Minute)
			r := get(gc, title, h.On)
			gcancel()
			switch {
			case r.Total > 0:
				d.State, d.Shelf, d.Site, d.Queued, d.Total = "got", title, h.On[0].Site, r.Queued, r.Total
				return d
			case r.Error != "":
				trouble = r.Error
			case len(r.Failed) > 0:
				trouble = strings.Join(r.Failed, ", ") + " didn't answer"
			default:
				empty = h.On[0].Site
			}
		}
	}
	later := func(in time.Duration, why, note string) AskDone {
		d.State, d.Why, d.Note, d.Next = "trouble", why, note, now.Add(in).Format(time.RFC3339)
		return d
	}
	var quiet []string
	for f := range silent {
		quiet = append(quiet, f)
	}
	sort.Strings(quiet)
	switch {
	case trouble != "":
		return later(askAgain, "silent", trouble)
	case empty != "":
		d.Tries = min(d.Tries, askTries-1)
		return later(emptyNext, "empty", empty+" has it, but no chapters are out there yet. Angler keeps checking")
	case !answered:
		d.Tries = min(d.Tries, askTries-1)
		return later(askAgain, "silent", "None of the manga sites answered. Angler tries again in an hour")
	case len(quiet) > 0 && d.Tries < askTries:
		return later(askAgain, "silent", "Not on the sites that answered. "+strings.Join(quiet, ", ")+" didn't answer, so Angler asks again in an hour")
	}
	d.State, d.Note = "notfound", "None of the switched-on sites has it under any of its names (MyAnimeList or AniList)"
	if len(quiet) > 0 {
		d.Note += ". " + strings.Join(quiet, ", ") + " never answered"
	}
	return d
}
