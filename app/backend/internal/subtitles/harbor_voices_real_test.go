package subtitles

import (
	"context"
	"os"
	"testing"
)

// HARBOR_VOICE_VIDEO and HARBOR_VOICE_SRT point at a real video and subtitle
// to try the whole check with ffmpeg; without them the test is skipped.
func TestMatchVoicesRealVideo(t *testing.T) {
	video, srt := os.Getenv("HARBOR_VOICE_VIDEO"), os.Getenv("HARBOR_VOICE_SRT")
	if video == "" || srt == "" || !HaveFFmpeg() {
		t.Skip("no test video")
	}
	b, err := os.ReadFile(srt)
	if err != nil {
		t.Fatal(err)
	}
	m, err := MatchVoices(context.Background(), video, string(b), "srt", true)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%+v sure=%v words=%q picture=%d bytes", m.Fix, m.Sure, m.Words, len(m.View.Picture))
}
