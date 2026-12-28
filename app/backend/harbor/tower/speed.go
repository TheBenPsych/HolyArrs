package tower

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

// The nightly internet speed check (Ben said yes, 30 Nov 2026): at 4:30 AM
// Harbor downloads 25 MB and sends 10 MB to Cloudflare's speed test and
// notes how fast it went. When a night is less than half the usual speed,
// the Tower page (and Home) says so. The last 60 checks are kept.

const (
	speedFile = "harbor-speed.json"
	speedHour = 4
	speedMin  = 30
	speedKeep = 60
	downBytes = 25_000_000
	upBytes   = 10_000_000
	speedBase = "https://speed.cloudflare.com"
)

// SpeedCheck is one check.
type SpeedCheck struct {
	T      int64   `json:"t"`
	Down   float64 `json:"down_mbps"`
	Up     float64 `json:"up_mbps"`
	Ping   int     `json:"ping_ms"`
	Failed string  `json:"failed,omitempty"`
}

type speedLog struct {
	Checks []SpeedCheck `json:"checks"`
}

func (s *Service) readSpeed() speedLog {
	var l speedLog
	if p := s.path(speedFile); p != "" {
		if b, err := os.ReadFile(p); err == nil {
			_ = json.Unmarshal(b, &l)
		}
	}
	return l
}

func (s *Service) writeSpeed(l speedLog) {
	p := s.path(speedFile)
	if p == "" {
		return
	}
	if len(l.Checks) > speedKeep {
		l.Checks = l.Checks[len(l.Checks)-speedKeep:]
	}
	b, _ := json.Marshal(l)
	if os.WriteFile(p+".tmp", b, 0o644) == nil {
		_ = os.Rename(p+".tmp", p)
	}
}

var speedClient = &http.Client{Timeout: 90 * time.Second}

func measure(ctx context.Context) SpeedCheck {
	c := SpeedCheck{T: time.Now().Unix()}
	// Ping: the quickest of five tiny asks.
	best := time.Duration(0)
	for i := 0; i < 5; i++ {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, speedBase+"/__down?bytes=0", nil)
		t0 := time.Now()
		res, err := speedClient.Do(req)
		if err != nil {
			c.Failed = "Cloudflare's speed test did not answer. The internet may be down."
			return c
		}
		_, _ = io.Copy(io.Discard, res.Body)
		res.Body.Close()
		if d := time.Since(t0); best == 0 || d < best {
			best = d
		}
	}
	c.Ping = int(best.Milliseconds())
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/__down?bytes=%d", speedBase, downBytes), nil)
	t0 := time.Now()
	res, err := speedClient.Do(req)
	if err != nil {
		c.Failed = "The download part of the check did not finish."
		return c
	}
	n, _ := io.Copy(io.Discard, res.Body)
	res.Body.Close()
	if secs := time.Since(t0).Seconds(); secs > 0 && n > 0 {
		c.Down = round1(float64(n) * 8 / secs / 1e6)
	}
	req, _ = http.NewRequestWithContext(ctx, http.MethodPost, speedBase+"/__up", bytes.NewReader(make([]byte, upBytes)))
	req.Header.Set("Content-Type", "application/octet-stream")
	t0 = time.Now()
	res, err = speedClient.Do(req)
	if err != nil {
		c.Failed = "The upload part of the check did not finish."
		return c
	}
	_, _ = io.Copy(io.Discard, res.Body)
	res.Body.Close()
	if secs := time.Since(t0).Seconds(); secs > 0 {
		c.Up = round1(float64(upBytes) * 8 / secs / 1e6)
	}
	return c
}

func round1(v float64) float64 { return float64(int(v*10+0.5)) / 10 }

func (s *Service) checkSpeed(ctx context.Context) (SpeedCheck, error) {
	if !s.speedMu.TryLock() {
		return SpeedCheck{}, errors.New("a speed check is already running")
	}
	defer s.speedMu.Unlock()
	c := measure(ctx)
	c.T = s.now().Unix()
	l := s.readSpeed()
	l.Checks = append(l.Checks, c)
	s.writeSpeed(l)
	return c, nil
}

func (s *Service) speedLoop(ctx context.Context) {
	for {
		now := s.now()
		next := time.Date(now.Year(), now.Month(), now.Day(), speedHour, speedMin, 0, 0, now.Location())
		if !next.After(now) {
			next = next.Add(24 * time.Hour)
		}
		t := time.NewTimer(next.Sub(now))
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		}
		_, _ = s.checkSpeed(ctx)
	}
}

// SpeedView is the speed card: the last check against the usual.
type SpeedView struct {
	Last    *SpeedCheck  `json:"last"`
	Usual   float64      `json:"usual_down_mbps"`
	UsualUp float64      `json:"usual_up_mbps"`
	Slow    bool         `json:"slow"`
	Words   string       `json:"words"`
	Recent  []SpeedCheck `json:"recent"`
	Next    string       `json:"next"`
}

func median(vs []float64) float64 {
	if len(vs) == 0 {
		return 0
	}
	sort.Float64s(vs)
	m := len(vs) / 2
	if len(vs)%2 == 0 {
		return (vs[m-1] + vs[m]) / 2
	}
	return vs[m]
}

// speedView compares the newest check with the median of the 14 before it.
func speedView(l speedLog, now time.Time) SpeedView {
	v := SpeedView{Recent: []SpeedCheck{}}
	next := time.Date(now.Year(), now.Month(), now.Day(), speedHour, speedMin, 0, 0, now.Location())
	if !next.After(now) {
		next = next.Add(24 * time.Hour)
	}
	v.Next = dayWords(next, now)
	if len(l.Checks) == 0 {
		v.Words = "The first check runs " + v.Next + "."
		return v
	}
	last := l.Checks[len(l.Checks)-1]
	v.Last = &last
	var downs, ups []float64
	before := l.Checks[:len(l.Checks)-1]
	if len(before) > 14 {
		before = before[len(before)-14:]
	}
	for _, c := range before {
		if c.Failed == "" && c.Down > 0 {
			downs = append(downs, c.Down)
			ups = append(ups, c.Up)
		}
	}
	v.Usual, v.UsualUp = round1(median(downs)), round1(median(ups))
	start := len(l.Checks) - 14
	if start < 0 {
		start = 0
	}
	v.Recent = append(v.Recent, l.Checks[start:]...)
	when := pastWords(time.Unix(last.T, 0).In(now.Location()), now)
	switch {
	case last.Failed != "":
		v.Slow = true
		v.Words = when + ": " + last.Failed
	case len(downs) >= 3 && last.Down < v.Usual/2:
		v.Slow = true
		v.Words = fmt.Sprintf("%s: %.0f Mbps down, less than half the usual %.0f Mbps.", when, last.Down, v.Usual)
	default:
		v.Words = fmt.Sprintf("%s: %.0f Mbps down, %.0f Mbps up.", when, last.Down, last.Up)
	}
	return v
}

func (s *Service) lastSpeed() *SpeedView {
	l := s.readSpeed()
	if len(l.Checks) == 0 {
		return nil
	}
	v := speedView(l, s.now())
	return &v
}

// SlowInternet is the Tower line about the internet when the last nightly
// check was slow or failed ("" when it was fine). Only checks from the last
// 36 hours count, and one failed check is only a blip: it takes two in a row.
func (s *Service) SlowInternet() (title, text string) {
	l := s.readSpeed()
	if len(l.Checks) == 0 {
		return "", ""
	}
	v := speedView(l, s.now())
	if !v.Slow || s.now().Sub(time.Unix(v.Last.T, 0)) > 36*time.Hour {
		return "", ""
	}
	if v.Last.Failed != "" {
		if n := len(l.Checks); n < 2 || l.Checks[n-2].Failed == "" {
			return "", ""
		}
		return "The internet check failed twice in a row.", v.Last.Failed + " If streaming from outside is slow too, restart the modem."
	}
	return "The internet was slow last night.", fmt.Sprintf("%.0f Mbps down, less than half the usual %.0f Mbps. If it stays slow, restart the modem.", v.Last.Down, v.Usual)
}

func (s *Service) getSpeed(w http.ResponseWriter, r *http.Request) {
	webserver.WriteJSON(w, http.StatusOK, speedView(s.readSpeed(), s.now()))
}

func (s *Service) runSpeed(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 3*time.Minute)
	defer cancel()
	if _, err := s.checkSpeed(ctx); err != nil {
		webserver.Fail(w, http.StatusConflict, err.Error())
		return
	}
	webserver.WriteJSON(w, http.StatusOK, speedView(s.readSpeed(), s.now()))
}
