package subtitles

import (
	"math/rand"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/subtitles/subtext"
)

// fakeTalk makes cues and the "talking" marks a video would have for them,
// with the talking happening shift ms later and at scale speed.
func fakeTalk(seed int64, scale float64, shift int64) ([]subtext.Cue, []stretch) {
	r := rand.New(rand.NewSource(seed))
	var cues []subtext.Cue
	at := int64(5000)
	for at < 60*60_000 {
		l := int64(800 + r.Intn(3000))
		cues = append(cues, subtext.Cue{StartMS: at, EndMS: at + l, Text: "line"})
		at += l + int64(300+r.Intn(4000))
	}
	var parts []stretch
	for _, from := range []int64{12 * 60_000, 40 * 60_000} {
		sp := lineMarks(cues, scale, shift, from, 60_000)
		// Some noise: a few wrong slices, like music or a door slam.
		for i := range sp {
			if r.Intn(10) == 0 {
				sp[i] = 1 - sp[i]
			}
		}
		parts = append(parts, stretch{fromMS: from, speech: sp})
	}
	return cues, parts
}

func TestMatchVoicesFindsALateSubtitle(t *testing.T) {
	cues, parts := fakeTalk(1, 1, 1800)
	m := matchStretches(cues, parts)
	if !m.Sure || m.Fits {
		t.Fatalf("want a sure fix, got %+v", m)
	}
	if d := m.Fix.OffsetMS - 1800; d < -30 || d > 30 || m.Fix.FromFPS != 0 {
		t.Fatalf("want +1800 ms, got %+v", m.Fix)
	}
}

func TestMatchVoicesSaysItFits(t *testing.T) {
	cues, parts := fakeTalk(2, 1, 60)
	m := matchStretches(cues, parts)
	if !m.Sure || !m.Fits || m.Fix.OffsetMS != 0 {
		t.Fatalf("want fits, got %+v", m)
	}
}

func TestMatchVoicesFindsAFrameRateMixUp(t *testing.T) {
	cues, parts := fakeTalk(3, 25/23.976, -700)
	m := matchStretches(cues, parts)
	if !m.Sure || m.Fix.FromFPS != 25 || m.Fix.ToFPS != 23.976 {
		t.Fatalf("want 25 to 23.976, got %+v", m)
	}
	if d := m.Fix.OffsetMS + 700; d < -60 || d > 60 {
		t.Fatalf("want -700 ms, got %+v", m.Fix)
	}
}

func TestMatchVoicesUnsureOnNoise(t *testing.T) {
	cues, _ := fakeTalk(4, 1, 0)
	r := rand.New(rand.NewSource(9))
	var parts []stretch
	for _, from := range []int64{12 * 60_000, 40 * 60_000} {
		sp := make([]float64, 60_000)
		for i := range sp {
			sp[i] = float64(r.Intn(2))
		}
		parts = append(parts, stretch{fromMS: from, speech: sp})
	}
	if m := matchStretches(cues, parts); m.Sure {
		t.Fatalf("noise should not be sure: %+v", m)
	}
}

func TestFixWords(t *testing.T) {
	if w := fixWords(subtext.Fix{OffsetMS: -1800}); w != "Harbor matched it to the voices: 1.8 seconds late." {
		t.Fatal(w)
	}
	if w := fixWords(subtext.Fix{OffsetMS: 500, FromFPS: 25, ToFPS: 23.976}); w != "Harbor matched it to the voices: 0.5 seconds early, and made for a 25 fps copy (this one is 23.976 fps)." {
		t.Fatal(w)
	}
}

// HolyArrs's tests count the Jobs a save queues; Harbor's timing check is
// left out of them.
func init() { harborCheckTiming = false }
