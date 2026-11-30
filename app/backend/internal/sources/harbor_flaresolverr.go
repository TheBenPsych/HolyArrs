package sources

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/outbound"
)

// Harbor (Ben 2026-11-24): Tower already runs FlareSolverr for Prowlarr.
// Harbor's installer finds that container and hands its address over as
// HARBOR_FLARESOLVERR. HolyArrs 1.3.4+ opens a site's bot check through a
// bot-check plugin (bot_check_solver.go); when no such plugin is installed,
// Harbor serves as that solver itself and asks Tower's FlareSolverr. A
// plugin, when there is one, still wins. Nothing is sent to FlareSolverr
// unless a site shows its check, and every rule of bot_check_solver.go (the
// Source's address rule, same site only, keys only for the solver they were
// typed for) still holds.

// FlareEnv names Tower's FlareSolverr address.
const FlareEnv = "HARBOR_FLARESOLVERR"

// harborFlareID is the solver's name in its pin.
const harborFlareID = "harbor-flaresolverr"

// harborFlareWait is how long FlareSolverr may take on one check.
const harborFlareWait = 60 * time.Second

// harborFlareSolverr is Tower's FlareSolverr, or nil when there is none or
// the address is not a plain http(s) one.
func harborFlareSolverr() *url.URL {
	raw := strings.TrimSpace(os.Getenv(FlareEnv))
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil ||
		(u.Path != "" && u.Path != "/" && u.Path != "/v1") || u.RawQuery != "" || u.Fragment != "" {
		return nil
	}
	return &url.URL{Scheme: u.Scheme, Host: u.Host}
}

// HarborBotCheck wraps the app's bot-check solver: a plugin's solver when
// one serves, otherwise Tower's FlareSolverr when Harbor was given one.
func HarborBotCheck(next func() *BotCheckSolver) func() *BotCheckSolver {
	return func() *BotCheckSolver {
		if next != nil {
			if s := next(); s != nil {
				return s
			}
		}
		fs := harborFlareSolverr()
		if fs == nil {
			return nil
		}
		return &BotCheckSolver{Pin: BotCheckPin(harborFlareID, []string{fs.Host}), Solve: func(ctx context.Context, ask BotCheckAsk) (BotCheckAnswer, error) {
			return harborFlareSolve(ctx, fs, ask)
		}}
	}
}

type harborFlareProxy struct {
	URL      string `json:"url"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

type harborFlareAsk struct {
	Cmd        string            `json:"cmd"`
	URL        string            `json:"url"`
	MaxTimeout int               `json:"maxTimeout"`
	Proxy      *harborFlareProxy `json:"proxy,omitempty"`
}

type harborFlareAnswer struct {
	Status   string `json:"status"`
	Message  string `json:"message"`
	Solution struct {
		URL      string `json:"url"`
		Status   int    `json:"status"`
		Response string `json:"response"`
		Cookies  []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		} `json:"cookies"`
		UserAgent string `json:"userAgent"`
	} `json:"solution"`
}

// harborFlareClient reaches FlareSolverr on Tower's own network directly
// (never through the app proxy), and never a cloud metadata address.
var harborFlareClient = &http.Client{Transport: &http.Transport{DialContext: outbound.DirectDialer(outbound.NotMetadata).DialContext,
	ForceAttemptHTTP2: true, MaxIdleConns: 4, IdleConnTimeout: 90 * time.Second, ResponseHeaderTimeout: harborFlareWait + 10*time.Second}}

// harborFlareSolve asks FlareSolverr for one page (its /v1 request.get).
func harborFlareSolve(ctx context.Context, fs *url.URL, ask BotCheckAsk) (BotCheckAnswer, error) {
	in := harborFlareAsk{Cmd: "request.get", URL: ask.URL, MaxTimeout: int(harborFlareWait / time.Millisecond)}
	if p := ask.Proxy; p != nil {
		pass, _ := p.User.Password()
		in.Proxy = &harborFlareProxy{URL: p.Scheme + "://" + p.Host, Username: p.User.Username(), Password: pass}
	}
	payload, _ := json.Marshal(in)
	rctx, cancel := context.WithTimeout(ctx, harborFlareWait+15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(rctx, http.MethodPost, fs.String()+"/v1", bytes.NewReader(payload))
	if err != nil {
		return BotCheckAnswer{}, errors.New("bad FlareSolverr address")
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := harborFlareClient.Do(req)
	if err != nil {
		// The dial's reason would tell which local hosts and ports answer.
		return BotCheckAnswer{}, errors.New("Tower's FlareSolverr did not answer; check that it runs")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return BotCheckAnswer{}, errors.New("reading FlareSolverr's answer failed")
	}
	var a harborFlareAnswer
	if json.Unmarshal(body, &a) != nil {
		return BotCheckAnswer{}, errors.New("FlareSolverr's address answered with something that is not FlareSolverr")
	}
	if a.Status != "ok" {
		return BotCheckAnswer{}, errors.New("FlareSolverr: " + strings.TrimSpace(a.Message))
	}
	s := a.Solution
	out := BotCheckAnswer{URL: s.URL, Status: s.Status, Body: s.Response, UserAgent: s.UserAgent}
	for _, k := range s.Cookies {
		out.Cookies = append(out.Cookies, BotCheckCookie{Name: k.Name, Value: k.Value})
	}
	return out, nil
}
