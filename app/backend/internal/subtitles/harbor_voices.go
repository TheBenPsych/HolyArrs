package subtitles

// Harbor: line a subtitle up with the voices in the audio (Ben picked "Fix the
// timing" and "Check timing on every new subtitle" on 2026-11-30).
//
// ffmpeg reads two short stretches of the audio (about ten minutes each, at a
// fifth and at two thirds of the video) as quiet 16 kHz sound. Every 10 ms
// slice is marked "someone is talking" when it is clearly louder than the
// quiet parts around it. The subtitle's lines are marked the same way. Harbor
// then slides the lines earlier and later, and also tries the usual frame-rate
// mix-ups (25 against 23.976, 24 against 23.976), until talking and lines
// overlap the most. Both stretches have to agree before Harbor trusts the
// answer, so a song or a loud action scene does not fool it.
//
// Harbor's image carries a small ffmpeg for this. Without it the check says
// so and nothing changes.

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/subtitles/subtext"
)

// ErrNoFFmpeg means this Harbor has no ffmpeg to listen to the audio with.
var ErrNoFFmpeg = errors.New("Harbor cannot listen to the audio here (no ffmpeg)")

// voiceSlice is the length of one slice of sound, in milliseconds.
const voiceSlice = 10

// voiceMaxShift is the furthest a subtitle is slid either way, in milliseconds.
const voiceMaxShift = 60_000

// Scales are the frame-rate mix-ups tried besides "no change": a subtitle made
// for a 25 fps copy on a 23.976 fps video runs slow, and the other way round.
var voiceScales = []struct{ from, to float64 }{
	{0, 0},
	{25, 23.976}, {23.976, 25},
	{24, 23.976}, {23.976, 24},
	{25, 24}, {24, 25},
}

// VoiceMatch is what lining a subtitle up with the voices found.
type VoiceMatch struct {
	// Fix is the change that lines it up; zero when it already fits.
	Fix subtext.Fix `json:"fix"`
	// Sure is true when both stretches of audio agreed clearly.
	Sure bool `json:"sure"`
	// Fits is true when the subtitle already lines up (within a quarter second).
	Fits bool `json:"fits"`
	// Agree is how well talking and lines overlap after the fix, 0 to 100.
	Agree int `json:"agree"`
	// Words says what Harbor found, in plain words.
	Words string `json:"words"`
	// A 20-second view around one line, for the Fix the timing screen.
	View *VoiceView `json:"view,omitempty"`
}

// VoiceView is a short stretch drawn on the timing screen: how loud the
// talking is, where the subtitle lines sit (before and after the fix), the
// line shown in the picture, and a still from the video at that moment.
type VoiceView struct {
	StartMS int64     `json:"start_ms"`
	Speech  []float64 `json:"speech"`
	Lines   []float64 `json:"lines"`
	Fixed   []float64 `json:"fixed"`
	Line    string    `json:"line"`
	LineAt  int64     `json:"line_at"`
	Picture string    `json:"picture,omitempty"` // a JPEG as a data: address, when ffmpeg could take one
}

var ffmpegPath = func() string {
	for _, p := range []string{os.Getenv("HARBOR_FFMPEG"), "/usr/local/bin/ffmpeg", "/usr/bin/ffmpeg"} {
		if p == "" {
			continue
		}
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p
		}
	}
	if p, err := exec.LookPath("ffmpeg"); err == nil {
		return p
	}
	return ""
}

// HaveFFmpeg reports whether Harbor can listen to audio here.
func HaveFFmpeg() bool { return ffmpegPath() != "" }

var durationRE = regexp.MustCompile(`Duration: (\d+):(\d\d):(\d\d)\.(\d\d)`)

// videoLength asks ffmpeg how long a video is, in milliseconds.
func videoLength(ctx context.Context, video string) (int64, error) {
	ff := ffmpegPath()
	if ff == "" {
		return 0, ErrNoFFmpeg
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var errb bytes.Buffer
	cmd := exec.CommandContext(ctx, ff, "-nostdin", "-hide_banner", "-i", video)
	cmd.Stderr = &errb
	_ = cmd.Run() // "At least one output file must be specified" is expected
	m := durationRE.FindStringSubmatch(errb.String())
	if m == nil {
		return 0, errors.New("ffmpeg could not read how long the video is")
	}
	h, _ := strconv.Atoi(m[1])
	mi, _ := strconv.Atoi(m[2])
	s, _ := strconv.Atoi(m[3])
	cs, _ := strconv.Atoi(m[4])
	return int64(((h*60+mi)*60+s)*1000 + cs*10), nil
}

// speechLevels reads lenMS of the first audio track from startMS on and
// returns one loudness value (in dB) for every 10 ms slice.
func speechLevels(ctx context.Context, video string, startMS, lenMS int64) ([]float64, error) {
	ff := ffmpegPath()
	if ff == "" {
		return nil, ErrNoFFmpeg
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, ff, "-nostdin", "-v", "error",
		"-ss", fmt.Sprintf("%.3f", float64(startMS)/1000), "-t", fmt.Sprintf("%.3f", float64(lenMS)/1000),
		"-i", video, "-map", "0:a:0", "-vn", "-sn", "-ac", "1", "-ar", "16000",
		"-af", "highpass=f=200,lowpass=f=3500", "-f", "s16le", "-")
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	var errb bytes.Buffer
	cmd.Stderr = &errb
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	const per = 16000 * voiceSlice / 1000 // samples in one slice
	buf := make([]byte, per*2)
	var levels []float64
	for {
		n, err := io.ReadFull(out, buf)
		if n == len(buf) {
			var sum float64
			for i := 0; i < per; i++ {
				v := float64(int16(binary.LittleEndian.Uint16(buf[i*2:])))
				sum += v * v
			}
			levels = append(levels, 10*math.Log10(sum/per+1))
		}
		if err != nil {
			break
		}
	}
	werr := cmd.Wait()
	if len(levels) < 3000 { // under 30 seconds of sound
		if werr != nil {
			return nil, fmt.Errorf("ffmpeg could not read the audio: %s", firstLine(errb.String()))
		}
		return nil, errors.New("the video has too little sound to line up with")
	}
	return levels, nil
}

func firstLine(s string) string {
	if i := bytes.IndexByte([]byte(s), '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 200 {
		s = s[:200]
	}
	return s
}

// talking turns loudness into "someone is talking" (1) or not (0) per slice.
// A slice talks when it is well above the quiet floor of its stretch.
func talking(levels []float64) []float64 {
	if len(levels) == 0 {
		return nil
	}
	sorted := append([]float64(nil), levels...)
	sort.Float64s(sorted)
	floor := sorted[len(sorted)*20/100]
	top := sorted[len(sorted)*95/100]
	cut := floor + 0.45*(top-floor)
	out := make([]float64, len(levels))
	// Smooth over 50 ms so single clicks do not count.
	for i := range levels {
		var s float64
		n := 0
		for j := max(0, i-2); j <= min(len(levels)-1, i+2); j++ {
			s += levels[j]
			n++
		}
		if s/float64(n) > cut {
			out[i] = 1
		}
	}
	return out
}

// lineMarks marks the slices of [fromMS, fromMS+len*10) covered by a cue,
// after scaling every time by scale and shifting it by shiftMS.
func lineMarks(cues []subtext.Cue, scale float64, shiftMS, fromMS int64, n int) []float64 {
	out := make([]float64, n)
	for _, c := range cues {
		a := int64(float64(c.StartMS)*scale) + shiftMS - fromMS
		b := int64(float64(c.EndMS)*scale) + shiftMS - fromMS
		if b <= 0 || a >= int64(n)*voiceSlice {
			continue
		}
		for i := max(a/voiceSlice, 0); i < min(b/voiceSlice, int64(n)); i++ {
			out[i] = 1
		}
	}
	return out
}

// bestShift slides the lines over the talking and returns the shift (ms)
// where they agree most, how much they agree there (-1 to 1) and how far that
// stands out from all other shifts (a z-score; above about 5 is clear).
func bestShift(speech []float64, cues []subtext.Cue, scale float64, fromMS int64) (int64, float64, float64) {
	n := len(speech)
	// The lines over a wider stretch, so sliding never runs out of them.
	pad := int64(voiceMaxShift / voiceSlice)
	wide := lineMarks(cues, scale, 0, fromMS-voiceMaxShift, n+int(2*pad))
	score := func(shift int64) float64 { // shift in slices; lines move later by shift
		var s float64
		for i := 0; i < n; i++ {
			l := wide[int64(i)+pad-shift]
			// +1 when both talk or both are quiet, -1 when only one does.
			if (speech[i] > 0) == (l > 0) {
				s++
			} else {
				s--
			}
		}
		return s / float64(n)
	}
	// Coarse: every 100 ms on a 10x thinner sample, then fine around the best.
	coarse := func(shift int64) float64 {
		var s float64
		m := 0
		for i := 0; i < n; i += 10 {
			l := wide[int64(i)+pad-shift]
			if (speech[i] > 0) == (l > 0) {
				s++
			} else {
				s--
			}
			m++
		}
		return s / float64(m)
	}
	var all []float64
	best, bestS := int64(0), math.Inf(-1)
	for sh := -pad; sh <= pad; sh += 10 {
		v := coarse(sh)
		all = append(all, v)
		if v > bestS {
			best, bestS = sh, v
		}
	}
	fine, fineS := best, math.Inf(-1)
	for sh := best - 12; sh <= best+12; sh++ {
		if sh < -pad || sh > pad {
			continue
		}
		if v := score(sh); v > fineS {
			fine, fineS = sh, v
		}
	}
	var mean, sd float64
	for _, v := range all {
		mean += v
	}
	mean /= float64(len(all))
	for _, v := range all {
		sd += (v - mean) * (v - mean)
	}
	sd = math.Sqrt(sd / float64(len(all)))
	z := 0.0
	if sd > 0 {
		z = (bestS - mean) / sd
	}
	return fine * voiceSlice, fineS, z
}

// stretch is one piece of audio that was listened to.
type stretch struct {
	fromMS int64
	speech []float64
}

// matchStretches finds the timing fix that lines cues up with the stretches.
func matchStretches(cues []subtext.Cue, parts []stretch) VoiceMatch {
	type try struct {
		from, to float64
		shift    int64
		agree, z float64
		ok       bool
	}
	var tries []try
	for _, sc := range voiceScales {
		scale := 1.0
		if sc.from != 0 {
			scale = sc.from / sc.to
		}
		t := try{from: sc.from, to: sc.to, ok: true}
		var shifts []int64
		for _, p := range parts {
			sh, ag, z := bestShift(p.speech, cues, scale, p.fromMS)
			shifts = append(shifts, sh)
			t.agree += ag / float64(len(parts))
			if t.z == 0 || z < t.z {
				t.z = z // the weaker stretch decides how sure Harbor is
			}
		}
		for _, sh := range shifts[1:] {
			if absMS(sh-shifts[0]) > 300 {
				t.ok = false
			}
		}
		var sum int64
		for _, sh := range shifts {
			sum += sh
		}
		t.shift = sum / int64(len(shifts))
		tries = append(tries, t)
	}
	best := tries[0]
	for _, t := range tries[1:] {
		// A frame-rate change has to clearly beat "no change".
		if t.ok && (!best.ok || t.agree > best.agree+0.03) {
			best = t
		}
	}
	m := VoiceMatch{Agree: int(math.Round((best.agree + 1) * 50))}
	m.Sure = best.ok && best.z >= 5
	if best.from != 0 {
		m.Fix.FromFPS, m.Fix.ToFPS = best.from, best.to
	}
	m.Fix.OffsetMS = best.shift
	m.Fits = best.from == 0 && absMS(best.shift) < 250
	switch {
	case !m.Sure:
		m.Words = "Harbor could not tell for sure from the voices. Move it by hand below."
		m.Fix = subtext.Fix{}
	case m.Fits:
		m.Words = "It already lines up with the voices."
		m.Fix = subtext.Fix{}
	default:
		m.Words = fixWords(m.Fix)
	}
	return m
}

func absMS(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// fixWords says a timing fix in plain words: "1.8 seconds late".
func fixWords(f subtext.Fix) string {
	s := ""
	if f.OffsetMS != 0 {
		way := "early" // the lines are moved later, so they came too early
		if f.OffsetMS < 0 {
			way = "late"
		}
		s = fmt.Sprintf("%.1f seconds %s", float64(absMS(f.OffsetMS))/1000, way)
	}
	if f.FromFPS != 0 {
		speed := fmt.Sprintf("made for a %s fps copy (this one is %s fps)", fpsWord(f.FromFPS), fpsWord(f.ToFPS))
		if s == "" {
			s = speed
		} else {
			s += ", and " + speed
		}
	}
	if s == "" {
		return "It already lines up with the voices."
	}
	return "Harbor matched it to the voices: " + s + "."
}

func fpsWord(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// MatchVoices listens to the video and works out how to line the subtitle
// text up with the voices. withView adds the 20-second view and a still.
func MatchVoices(ctx context.Context, video, text, format string, withView bool) (VoiceMatch, error) {
	cues, err := subtext.ParseCues(text, format)
	if err != nil {
		return VoiceMatch{}, err
	}
	if len(cues) < 20 {
		return VoiceMatch{}, errors.New("the subtitle has too few lines to line up")
	}
	length, err := videoLength(ctx, video)
	if err != nil {
		return VoiceMatch{}, err
	}
	var parts []stretch
	add := func(from, l int64) error {
		lv, err := speechLevels(ctx, video, from, l)
		if err != nil {
			return err
		}
		parts = append(parts, stretch{fromMS: from, speech: talking(lv)})
		return nil
	}
	const piece = 10 * 60_000
	if length > 35*60_000 {
		for _, at := range []int64{length / 5, length * 2 / 3} {
			if err := add(at, piece); err != nil {
				return VoiceMatch{}, err
			}
		}
	} else {
		from := min(int64(90_000), length/10)
		if err := add(from, min(length-from, 25*60_000)); err != nil {
			return VoiceMatch{}, err
		}
	}
	m := matchStretches(cues, parts)
	if withView {
		m.View = voiceView(ctx, video, cues, parts[0], m.Fix)
	}
	return m, nil
}

// voiceView picks a busy 20 seconds of the first stretch and draws it.
func voiceView(ctx context.Context, video string, cues []subtext.Cue, p stretch, fix subtext.Fix) *VoiceView {
	const span = 2000 // slices: 20 seconds
	if len(p.speech) < span {
		return nil
	}
	scale := 1.0
	if fix.FromFPS != 0 {
		scale = fix.FromFPS / fix.ToFPS
	}
	// The line nearest the middle of the stretch, after the fix.
	mid := p.fromMS + int64(len(p.speech))*voiceSlice/2
	var pick *subtext.Cue
	var pickAt int64
	for i := range cues {
		at := int64(float64(cues[i].StartMS)*scale) + fix.OffsetMS
		if at >= mid && cues[i].Text != "" {
			pick, pickAt = &cues[i], at
			break
		}
	}
	if pick == nil {
		return nil
	}
	start := max(p.fromMS, pickAt-8000)
	i0 := int((start - p.fromMS) / voiceSlice)
	if i0+span > len(p.speech) {
		i0 = len(p.speech) - span
		start = p.fromMS + int64(i0)*voiceSlice
	}
	bars := func(v []float64) []float64 {
		out := make([]float64, 100)
		for b := range out {
			var s float64
			for j := 0; j < span/100; j++ {
				s += v[b*span/100+j]
			}
			out[b] = math.Round(s/float64(span/100)*100) / 100
		}
		return out
	}
	view := &VoiceView{StartMS: start, Line: subtext.ASSText(pick.Text), LineAt: pickAt,
		Speech: bars(p.speech[i0 : i0+span]),
		Lines:  bars(lineMarks(cues, 1, 0, start, span)),
		Fixed:  bars(lineMarks(cues, scale, fix.OffsetMS, start, span))}
	if pic, err := stillAt(ctx, video, pickAt+400); err == nil {
		view.Picture = pic
	}
	return view
}

// stillAt takes one small picture from the video at ms, as a data: address.
func stillAt(ctx context.Context, video string, ms int64) (string, error) {
	ff := ffmpegPath()
	if ff == "" {
		return "", ErrNoFFmpeg
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var out bytes.Buffer
	cmd := exec.CommandContext(ctx, ff, "-nostdin", "-v", "error", "-ss", fmt.Sprintf("%.3f", float64(ms)/1000), "-i", video,
		"-frames:v", "1", "-vf", "scale=640:-2", "-q:v", "6", "-f", "image2", "-c:v", "mjpeg", "-")
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil || out.Len() == 0 || out.Len() > 400_000 {
		return "", errors.New("no still")
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(out.Bytes()), nil
}
