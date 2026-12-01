package importer

// Harbor: "Check every file before it arrives" (redesign 3, Ben's pick and
// note of 2026-11-30): don't play the whole file; jump to a few spots (start,
// middle, end) and compare the file's length with the runtime it should
// have. Way off = alert and find a replacement by itself. A small difference
// is fine.
//
// A file that fails here is turned down like a fake (the import's "lie"
// path), so the download is refused and Harbor looks for another copy by
// itself. Home shows one amber line for it (cmd/holyarrs ArrivalAlerts).
// Smaller differences in length still only wait in Review (heldWhy).

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// ArrivalMark ends every reason this check gives, so Home can find them.
const ArrivalMark = "Harbor is finding another copy."

// Way off: under 55% of the runtime it should have, or over twice as long.
const (
	wayShortShare = 55
	wayLongTimes  = 2
)

// wayOffWhy is the reason when the play length is way off, or "". Pure.
// Titles under 20 minutes are skipped (shorts vary too much), and so is a
// file whose length or runtime is unknown.
func wayOffWhy(secs, minutes int) string {
	if secs <= 0 || minutes < runtimeCheckFloor {
		return ""
	}
	want := minutes * 60
	if secs*100 < want*wayShortShare || secs > want*wayLongTimes {
		return fmt.Sprintf("it plays %d min but should run about %d min. %s", (secs+30)/60, minutes, ArrivalMark)
	}
	return ""
}

// spotSpots are the places the check jumps to: near the start, the middle and
// near the end. Pure.
func spotSpots(secs int) []int {
	if secs < 60 {
		return []int{0}
	}
	return []int{min(30, secs/20), secs / 2, secs - max(30, secs/12)}
}

var spotNames = []string{"start", "middle", "end"}

// spotLook decodes a few seconds at one spot. It says whether the picture
// came out: frames decoded, and not a flood of decode errors. An ffmpeg that
// can't run or a spot that takes too long counts as fine (can't tell).
var spotLook = func(ctx context.Context, ffmpeg, path string, at int) bool {
	cctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, ffmpeg, "-hide_banner", "-nostdin", "-v", "error", "-nostats", "-progress", "pipe:1",
		"-ss", strconv.Itoa(at), "-i", path, "-t", "3", "-map", "0:v:0", "-f", "null", "-")
	var out, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errs
	err := cmd.Run()
	if cctx.Err() != nil {
		return true
	}
	frames := 0
	sc := bufio.NewScanner(&out)
	for sc.Scan() {
		if v, ok := strings.CutPrefix(sc.Text(), "frame="); ok {
			if n, e := strconv.Atoi(strings.TrimSpace(v)); e == nil {
				frames = n
			}
		}
	}
	bad := strings.Count(errs.String(), "\n")
	if err != nil && frames == 0 {
		return false
	}
	return frames > 0 && bad < 25
}

// arrivalWhy checks a video file before it arrives: its length against the
// runtime, then a look at the start, middle and end. "" when it is fine or
// can't be told.
func arrivalWhy(ctx context.Context, path string, facts map[string]any, minutes int) string {
	secs := factInt(facts, "runtime_seconds")
	if why := wayOffWhy(secs, minutes); why != "" {
		return why
	}
	// Only a file whose container was read and that has a picture and a
	// length gets the look; anything else is left to the other checks.
	c, _ := facts["container"].(string)
	if n, ok := facts["video_tracks"].(int); c == "" || !ok || n == 0 || secs <= 0 {
		return ""
	}
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		return ""
	}
	for i, at := range spotSpots(secs) {
		if !spotLook(ctx, ffmpeg, path, at) {
			where := "start"
			if len(spotSpots(secs)) > 1 {
				where = spotNames[i]
			}
			return "the picture is broken near the " + where + ". " + ArrivalMark
		}
	}
	return ""
}
