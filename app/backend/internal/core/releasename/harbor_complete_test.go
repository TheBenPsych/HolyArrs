package releasename

import "testing"

// Harbor: whole-show packs are found by more names (Ben's pick).
func TestHarborCompletePacks(t *testing.T) {
	for name, want := range map[string]string{
		"Copper.Valley.The.Complete.Collection.1080p.BluRay.x264-QUILL": KindComplete,
		"Copper Valley Complete Series 1080p WEB-DL":                    KindComplete,
		"Copper.Valley.Box.Set.1080p.BluRay-QUILL":                      KindComplete,
		"Copper.Valley.S01.1080p.WEB-DL.H.264-QUILL":                    KindSeasonPack,
		"Copper.Valley.S01-S03.1080p.WEB-DL.H.264-QUILL":                KindMultiSeason,
	} {
		if got := Parse(name, Hints{Show: true}).Kind.Value; got != want {
			t.Errorf("%s: %s, want %s", name, got, want)
		}
	}
}
