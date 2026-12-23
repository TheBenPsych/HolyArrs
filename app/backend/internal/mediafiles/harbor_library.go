package mediafiles

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/releasename"
)

// Harbor only. MatchRelease walks every name of every Title for each Release.
// NameForms keeps 50,000 names; a library with more names than that (each
// Title brings its names in other languages) pushes its own names out on every
// walk, so each Release cleaned the whole library's names again: about 80 times
// slower, minutes of work for one feed check.
//
// Library is the same Titles with their names looked up instead of walked. It
// only picks out which Titles could match; the matching itself is unchanged.

// Library is a set of Titles ready to match many Releases against.
type Library struct {
	refs   []TitleRef
	byForm map[string][]int32 // a clean name to the Titles that have it, in order
	// seasons says a show has seasons with names of their own.
	seasons bool
}

// maxKeptParts is how many bracketed parts of a name are tried in every
// combination; a name with more is matched against the whole library.
const maxKeptParts = 4

// NewLibrary prepares refs. The caller must not change them afterwards.
func NewLibrary(refs []TitleRef) *Library {
	l := &Library{refs: refs, byForm: make(map[string][]int32, 2*len(refs))}
	for i := range refs {
		t := &refs[i]
		l.seasons = l.seasons || len(t.SeasonNames) > 0
		l.addName(int32(i), t.Name)
		for _, a := range t.Aliases {
			l.addName(int32(i), a)
		}
	}
	return l
}

func (l *Library) addName(i int32, name string) {
	l.addForms(i, name)
	// "The Office (US)" is also tried without its mark (taggedShows).
	if base, _, _, ok := releasename.SplitNameTag(name); ok {
		l.addForms(i, base)
	}
}

func (l *Library) addForms(i int32, name string) {
	for _, f := range releasename.NameForms(name) {
		if at := l.byForm[f]; len(at) == 0 || at[len(at)-1] != i {
			l.byForm[f] = append(at, i)
		}
	}
}

// MatchRelease is MatchRelease against the library.
func (l *Library) MatchRelease(p releasename.Result) Match {
	return MatchRelease(p, l.near(namesTried(p)))
}

// ParseForLibrary is ParseForLibrary against the library.
func (l *Library) ParseForLibrary(name string, h releasename.Hints) releasename.Result {
	if !h.Show || h.Music || !l.seasons {
		return releasename.Parse(name, h)
	}
	return parseForLibrary(name, h, func(p releasename.Result) Match { return MatchTitle(p, l.near(namesTried(p))) },
		l.near(showNamesTried(name), true))
}

// near returns the Titles that have a name equal to one of names, or to the
// words one of them starts with. Every way a Title can match a name needs one
// of the two, so no Title that matches is left out. listed false
// returns the whole library: names does not hold every name that is tried.
func (l *Library) near(names []string, listed bool) []TitleRef {
	if !listed {
		return l.refs
	}
	var hits []int32
	look := func(s string) {
		for i, c := range s {
			if c == ' ' {
				hits = append(hits, l.byForm[s[:i]]...)
			}
		}
		hits = append(hits, l.byForm[s]...)
	}
	for _, n := range names {
		for {
			look(n)
			if amp := releasename.AmpReading(n); amp != "" {
				look(amp)
			}
			if j := releasename.JoinLetters(n); j != n {
				look(j)
			}
			tag, rest, ok := strings.Cut(n, " ")
			if !ok || !leadTags[tag] {
				break
			}
			n = rest // "[ITA] Streghe" is also tried without its tag (nameMatch)
		}
	}
	if len(hits) == 0 {
		return nil
	}
	slices.Sort(hits)
	hits = slices.Compact(hits)
	out := make([]TitleRef, len(hits))
	for k, i := range hits {
		out[k] = l.refs[i]
	}
	return out
}

// namesTried are the clean names MatchTitle compares with a Title's for p;
// ok is false when they are too many to list.
func namesTried(p releasename.Result) (names []string, ok bool) {
	if p.IsMusic() {
		names = append(names, releasename.CleanName(p.Music.Artist))
		for _, a := range p.Music.Alts {
			names = append(names, releasename.CleanName(a.Artist))
		}
		return names, true
	}
	name, sides := titleSides(p)
	names = append(append(names, name), sides...)
	if p.IsShow() {
		if p.Year.Value != 0 { // yearInName
			names = append(names, releasename.CleanName(fmt.Sprintf("%s %d", p.Title.Value, p.Year.Value)))
		}
		return names, true
	}
	if r, bracketed := readAgain(p.Original); bracketed {
		if len(r.kept) > maxKeptParts {
			return nil, false
		}
		names = append(names, strings.Join(r.words, " "))
		for left := 1; left < 1<<len(r.kept); left++ {
			names = append(names, strings.Join(titleWords(r.without(func(i int) bool { return left&(1<<i) != 0 })), " "))
		}
	}
	if strings.IndexFunc(p.Original, func(c rune) bool { return c > unicode.MaxLatin1 && unicode.IsLetter(c) }) >= 0 {
		head, _, _ := strings.Cut(p.Original, "(") // nativeThenSubtitle
		names = append(names, releasename.CleanName(head))
	}
	return names, true
}

// showNamesTried are the clean names findNamedSeason tries as a show's: the
// first one to eight words of the Release name.
func showNamesTried(name string) []string {
	name = withoutLeadingGroups(name)
	spans := nameWords.FindAllStringIndex(name, maxShowWords+1)
	var names []string
	for k := 1; k < len(spans); k++ {
		names = append(names, releasename.CleanName(name[:spans[k][0]]))
	}
	return names
}
