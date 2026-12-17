package subtitles

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
	"github.com/HolyArrs/holyarrs/app/backend/internal/subtitles/container"
	"github.com/HolyArrs/holyarrs/app/backend/internal/subtitles/subtext"
)

// EventInsideTimed notes the result of lining up a subtitle track inside a
// video after someone said it was out of step.
const EventInsideTimed = "harbor_subtitle_inside_timed"

// insideFormat is the file format a text track is copied out as. Styled
// tracks stay styled so signs keep their place on screen.
func insideFormat(codec string) string {
	c := strings.ToUpper(codec)
	if strings.Contains(c, "ASS") || strings.Contains(c, "SSA") {
		return subtext.ASS
	}
	return subtext.SRT
}

// extractInside copies the n-th subtitle track of a video out as text with
// ffmpeg.
var extractInside = func(ctx context.Context, video string, n int, format string) (string, error) {
	ff := ffmpegPath()
	if ff == "" {
		return "", ErrNoFFmpeg
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	args := []string{"-nostdin", "-v", "error", "-i", video, "-map", "0:s:" + strconv.Itoa(n)}
	if format == subtext.ASS {
		args = append(args, "-c:s", "copy")
	}
	args = append(args, "-f", format, "-")
	var out, errb bytes.Buffer
	cmd := exec.CommandContext(ctx, ff, args...)
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("ffmpeg could not copy the subtitle track out: %s", strings.TrimSpace(errb.String()))
	}
	if out.Len() > subtext.MaxText {
		return "", errors.New("the subtitle track is too big")
	}
	return out.String(), nil
}

// lineUpInside listens to the video and, when a text track inside it is
// clearly off from the voices, saves a fixed copy beside the video. The
// video itself is never changed.
func (s *Service) lineUpInside(ctx context.Context, fileID int64, track int, lang string, by domain.Actor) error {
	fc, err := s.load(ctx, fileID)
	if err != nil {
		return nil // gone since
	}
	if fc.look {
		return mediafiles.ErrLookOnly
	}
	tracks, err := container.Probe(fc.video())
	if err != nil {
		return err
	}
	n, codec := -1, ""
	for i, t := range tracks {
		if t.Index == track {
			n, codec = i, t.Codec
		}
	}
	if n < 0 || !container.TextCodec(codec) {
		return nil // the video changed since the report
	}
	format := insideFormat(codec)
	raw, err := extractInside(ctx, fc.video(), n, format)
	if err != nil {
		return err
	}
	text, err := subtext.CleanFor([]byte(raw), format, lang)
	if err != nil {
		return err
	}
	m, err := MatchVoices(ctx, fc.video(), text, format, false)
	if err != nil {
		return err
	}
	note := func(summary string, data map[string]any) {
		titleID, slotID := fc.title.ID, fc.file.SlotIDs[0]
		data["file_id"], data["track"] = fc.file.ID, track
		s.event(ctx, &domain.Event{Actor: by, Kind: EventInsideTimed, TitleID: &titleID, SlotID: &slotID, Summary: summary, Data: data})
	}
	if !m.Sure || m.Fits {
		note("Listened to the "+LanguageName(lang)+" subtitles inside "+filepath.Base(fc.file.RelativePath)+": "+m.Words, map[string]any{"fits": m.Fits, "sure": m.Sure})
		return nil
	}
	out, _, err := subtext.RetimeWith(text, format, m.Fix)
	if err != nil {
		return err
	}
	set := ReadSettings(ctx, s.Store.Read())
	row := Subtitle{FileID: fc.file.ID, Language: lang, Place: "beside", Origin: "by_hand", State: "present",
		Sync: map[string]any{"voices": true, "agree": m.Agree, "from_track": track}}
	rel := SubtitleName(fc.file.RelativePath, lang, false, false, set.HISuffix, format)
	if _, err := os.Lstat(filepath.Join(fc.lib, filepath.FromSlash(rel))); err == nil {
		p, ok := keepName(fc.lib, rel)
		if !ok {
			return errors.New("there are already 9 subtitles of this kind next to the video; remove one first")
		}
		rel = p
	}
	p, err := s.saveClean(ctx, fc, &row, out, format, rel, set, nil, by)
	if err != nil {
		return err
	}
	note("Lined up the "+LanguageName(lang)+" subtitles inside "+filepath.Base(fc.file.RelativePath)+" with the voices and saved them as "+filepath.Base(p),
		map[string]any{"path": p, "agree": m.Agree})
	return nil
}
