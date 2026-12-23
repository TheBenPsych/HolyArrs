package mediafiles

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/releasename"
)

// harborLibraryRefs holds the ways a Title can be named that the matcher knows.
func harborLibraryRefs() []TitleRef {
	return []TitleRef{
		{ID: 1, Name: "The Quiet River", Year: 2019, Aliases: []string{"Der stille Fluss", "Il fiume quieto"}},
		{ID: 2, Name: "Quiet River", Year: 2003},
		{ID: 3, Name: "ER", Kind: "show", Year: 1994},
		{ID: 4, Name: "The Office (US)", Kind: "show", Year: 2005},
		{ID: 5, Name: "Space: 1999", Kind: "show", Year: 1975},
		{ID: 6, Name: "Some Show", Kind: "show", Year: 2010, SeasonNames: map[int]string{2: "Rising"}},
		{ID: 7, Name: "Law & Order", Kind: "show", Year: 1990},
		{ID: 8, Name: "Koroshiya 1", Year: 2001, Aliases: []string{"Ichi the Killer"}},
		{ID: 9, Name: "Kerberos: Panzer Cops", Year: 1991, Aliases: []string{"ケルベロス 地獄の番犬"}},
		{ID: 10, Name: "Rocky II", Year: 1979},
		{ID: 11, Name: "Björk", Kind: "artist"},
		{ID: 12, Name: "S.W.A.T.", Year: 2003},
		{ID: 13, Name: "Schitt's Creek", Kind: "show", Year: 2015},
		{ID: 14, Name: "???", Year: 2020},
	}
}

// The library only picks which Titles are compared, so every name must match
// exactly what a walk over all Titles matches.
func TestHarborLibraryMatchesLikeTheWalk(t *testing.T) {
	refs := harborLibraryRefs()
	lib := NewLibrary(refs)
	hits := 0
	for _, name := range []string{
		"The.Quiet.River.2019.1080p.BluRay.x264-GRP", "Quiet River 2004 720p WEB-DL", "Quiet.River.1080p.WEB",
		"[ITA] Der stille Fluss (2019) 1080p", "Il fiume quieto The Quiet River (2019) 1080p BluRay", "The Quiet River / Der stille Fluss (2019) BDRip",
		"E.R.S01E02.720p.HDTV", "ER S02E01 1080p WEB", "The.Office.S01E01.1080p.WEB", "The.Office.US.2005.S02E03.720p", "Space.1999.S01E01.1080p.BluRay",
		"Some.Show.S01E01.1080p", "[Grp] Some Show Rising 1-6 (1080p)", "Some Show Rising - 03 1080p WEB-DL", "Law.Order.S01E01.1080p", "Law.and.Order.S01E01.720p", "Law amp Order S01E01 720p",
		"[Group] Koroshiya 1 [BD][1080p]", "Koroshiya 1 (2001) (Ichi the Killer) [1080p]", "[A] Koroshiya 1 (Ichi) (the) (Killer) (One) (Two) [1080p]",
		"ケルベロス 地獄の番犬 Panzer Cops (1991) 1080p", "Rocky.2.1979.1080p.BluRay", "Bjork - Debut (1993) [FLAC]", "Bjork Debut 1993 FLAC", "SWAT.2003.1080p.BluRay",
		"Schitts.Creek.S01E01.1080p", "Schitt.s.Creek.S01E01.1080p", "Unknown.Movie.2024.1080p.WEB-DL.x264-GRP", "Unknown.Show.S01E01.1080p.WEB", "(((", "2020", "",
	} {
		for _, h := range []releasename.Hints{{}, {Show: true}, {Music: true}} {
			p, q := ParseForLibrary(name, h, refs), lib.ParseForLibrary(name, h)
			if !reflect.DeepEqual(p, q) {
				t.Errorf("%q %+v is read as %+v, the walk reads %+v", name, h, q, p)
			}
			want, got := MatchRelease(p, refs), lib.MatchRelease(p)
			if !reflect.DeepEqual(want, got) {
				t.Errorf("%q %+v matched %+v, the walk matched %+v", name, h, got, want)
			}
			if want.Title != nil {
				hits++
			}
		}
	}
	if hits < 25 {
		t.Fatalf("only %d names matched a Title: the names no longer test anything", hits)
	}
}

// More names than NameForms keeps used to clean every name again for each
// Release: 500 Releases took minutes.
func TestHarborLibraryStaysQuickPastTheKeptNames(t *testing.T) {
	refs := make([]TitleRef, 4000)
	for i := range refs {
		refs[i] = TitleRef{ID: int64(i + 1), Name: fmt.Sprintf("Quiet River %d Story", i), Year: 1950 + i%70}
		for a := range 14 {
			refs[i].Aliases = append(refs[i].Aliases, fmt.Sprintf("Der Stille Fluss %d Teil %d", i, a))
		}
	}
	lib := NewLibrary(refs)
	began := time.Now()
	for i := range 500 {
		if m := lib.MatchRelease(releasename.Parse(fmt.Sprintf("Unknown.Movie.%d.2024.1080p.WEB-DL.x264-GRP", i), releasename.Hints{})); m.Title != nil {
			t.Fatalf("matched %+v", m.Title)
		}
	}
	if m := lib.MatchRelease(releasename.Parse("Der.Stille.Fluss.3999.Teil.13.1959.1080p.WEB-DL", releasename.Hints{})); m.Title == nil || m.Title.ID != 4000 {
		t.Fatalf("matched %+v (%s)", m.Title, m.Detail)
	}
	if took := time.Since(began); took > 10*time.Second {
		t.Fatalf("500 Releases took %s", took)
	}
	t.Logf("500 Releases against 60,000 names in %s", time.Since(began))
}
