package tower

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/secrets"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

// Game servers come from AMP (CubeCoders), not from Docker: AMP runs each
// game in an "instance". Harbor signs in to AMP's web API with its own AMP
// account (Ben makes one in AMP for Harbor), reads each instance's state and
// players, and can Start or Stop the game. It never updates anything.

const (
	ampGroup   = "harbor"
	ampKey     = "amp"
	ampPassKey = "amp_password"
)

type ampSetting struct {
	URL      string `json:"url"`
	Username string `json:"username"`
}

func (s *Service) ampSetting(ctx context.Context) ampSetting {
	var a ampSetting
	if s.Store == nil {
		return a
	}
	raw, found, err := database.SettingFound(ctx, s.Store.Read(), ampGroup, ampKey)
	if err == nil && found {
		_ = json.Unmarshal([]byte(raw), &a)
	}
	return a
}

func (s *Service) ampPassword(ctx context.Context) string {
	if s.Vault == nil {
		return ""
	}
	p, _ := s.Vault.Setting(ctx, ampGroup, ampPassKey)
	return p
}

func (s *Service) getAMP(w http.ResponseWriter, r *http.Request) {
	a := s.ampSetting(r.Context())
	pass := ""
	if s.ampPassword(r.Context()) != "" {
		pass = secrets.Masked
	}
	webserver.WriteJSON(w, http.StatusOK, map[string]any{"url": a.URL, "username": a.Username, "password": pass, "set_up": a.URL != "" && a.Username != ""})
}

func (s *Service) putAMP(w http.ResponseWriter, r *http.Request) {
	var in struct {
		URL      string  `json:"url"`
		Username string  `json:"username"`
		Password *string `json:"password"`
	}
	if !webserver.Decode(w, r, &in, `send {"url": "http://192.168.1.105:8080", "username": "harbor", "password": "..."}, or {"url": ""} to forget AMP`) {
		return
	}
	ctx := r.Context()
	in.URL = strings.TrimRight(strings.TrimSpace(in.URL), "/")
	in.Username = strings.TrimSpace(in.Username)
	if in.URL != "" {
		if !strings.Contains(in.URL, "://") {
			in.URL = "http://" + in.URL
		}
		u, err := url.Parse(in.URL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			webserver.Fail(w, http.StatusBadRequest, "AMP's address should look like http://192.168.1.105:8080")
			return
		}
		if in.Username == "" {
			webserver.Fail(w, http.StatusBadRequest, "Type the AMP user name Harbor signs in with.")
			return
		}
	}
	by := webserver.Actor(ctx)
	if in.URL == "" {
		in.Username = ""
		empty := ""
		in.Password = &empty
	}
	if in.Password != nil && *in.Password != secrets.Masked && s.Vault != nil {
		if err := s.Vault.SetSetting(ctx, ampGroup, ampPassKey, *in.Password, by); err != nil {
			webserver.Internal(w, "harbor amp", err)
			return
		}
	}
	raw, _ := json.Marshal(ampSetting{URL: in.URL, Username: in.Username})
	if err := s.Store.Write(ctx, func(tx *sql.Tx) error {
		return database.PutSetting(tx, ampGroup, ampKey, string(raw), by, time.Now())
	}); err != nil {
		webserver.Internal(w, "harbor amp", err)
		return
	}
	s.ampMu.Lock()
	s.ampToken = ""
	s.ampMu.Unlock()
	s.getAMP(w, r)
}

var ampClient = &http.Client{Timeout: 20 * time.Second}

var errAMPSignIn = errors.New("AMP did not accept Harbor's user name or password")

// ampCall posts body to one of AMP's API methods and decodes the answer.
func ampCall(ctx context.Context, base, method string, body map[string]any, out any) error {
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/API/"+method, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	res, err := ampClient.Do(req)
	if err != nil {
		return fmt.Errorf("AMP is not answering at %s", base)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden {
		return errAMPSignIn
	}
	if res.StatusCode >= 300 {
		return fmt.Errorf("AMP answered %d", res.StatusCode)
	}
	// AMP's errors come back as 200 with a Title and Message.
	var bad struct {
		Title   string `json:"Title"`
		Message string `json:"Message"`
	}
	if json.Unmarshal(raw, &bad) == nil && bad.Title != "" && bad.Message != "" && strings.Contains(strings.ToLower(bad.Title), "error") {
		if strings.Contains(strings.ToLower(bad.Message), "session") || strings.Contains(strings.ToLower(bad.Message), "permission") {
			return errAMPSignIn
		}
		return errors.New("AMP said: " + bad.Message)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		// Some AMP versions wrap the answer in {"result": ...}.
		var wrap struct {
			Result json.RawMessage `json:"result"`
		}
		if json.Unmarshal(raw, &wrap) == nil && len(wrap.Result) > 0 {
			return json.Unmarshal(wrap.Result, out)
		}
		return errors.New("AMP's answer did not make sense to Harbor")
	}
	return nil
}

type ampLogin struct {
	Success   bool   `json:"success"`
	SessionID string `json:"sessionID"`
}

func ampSignIn(ctx context.Context, base, path, user, pass string) (string, error) {
	var res ampLogin
	if err := ampCall(ctx, base, path, map[string]any{"username": user, "password": pass, "token": "", "rememberMe": false}, &res); err != nil {
		return "", err
	}
	if !res.Success || res.SessionID == "" {
		return "", errAMPSignIn
	}
	return res.SessionID, nil
}

// ampSession is a signed-in AMP session, kept for 10 minutes.
func (s *Service) ampSession(ctx context.Context, fresh bool) (string, ampSetting, error) {
	a := s.ampSetting(ctx)
	if a.URL == "" {
		return "", a, errors.New("not set up")
	}
	s.ampMu.Lock()
	defer s.ampMu.Unlock()
	if !fresh && s.ampToken != "" && s.now().Sub(s.ampAt) < 10*time.Minute {
		return s.ampToken, a, nil
	}
	tok, err := ampSignIn(ctx, a.URL, "Core/Login", a.Username, s.ampPassword(ctx))
	if err != nil {
		s.ampToken = ""
		return "", a, err
	}
	s.ampToken, s.ampAt = tok, s.now()
	return tok, a, nil
}

type ampMetric struct {
	RawValue float64 `json:"RawValue"`
	MaxValue float64 `json:"MaxValue"`
}

type ampInstance struct {
	InstanceID        string               `json:"InstanceID"`
	InstanceName      string               `json:"InstanceName"`
	FriendlyName      string               `json:"FriendlyName"`
	Module            string               `json:"Module"`
	ModuleDisplayName string               `json:"ModuleDisplayName"`
	Running           bool                 `json:"Running"`
	AppState          int                  `json:"AppState"`
	Suspended         bool                 `json:"Suspended"`
	Metrics           map[string]ampMetric `json:"Metrics"`
}

type ampTarget struct {
	AvailableInstances []ampInstance `json:"AvailableInstances"`
}

// GameView is one game server.
type GameView struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Game    string `json:"game"`
	Running bool   `json:"running"`
	Tone    string `json:"tone"`
	Words   string `json:"words"`
	Players *int   `json:"players"`
	Max     *int   `json:"max"`
	CanStop bool   `json:"can_stop"`
}

// appStateWords is AMP's application state in plain words.
func appStateWords(running bool, state int) (bool, string, string) {
	if !running {
		return false, "grey", "Stopped"
	}
	switch state {
	case 20:
		return true, "ok", "Running"
	case 5, 7, 10:
		return true, "ok", "Starting"
	case 30:
		return true, "ok", "Restarting"
	case 40, 45:
		return true, "grey", "Stopping"
	case 50:
		return true, "grey", "Asleep until someone joins"
	case 60:
		return true, "grey", "Waiting"
	case 70, 75, 80:
		return true, "amber", "Updating in AMP"
	case 100:
		return true, "red", "The game failed to start"
	case 0, -1:
		return false, "grey", "Stopped"
	}
	return true, "grey", "Running"
}

func gameViews(ts []ampTarget) []GameView {
	out := []GameView{}
	for _, t := range ts {
		for _, in := range t.AvailableInstances {
			if strings.EqualFold(in.Module, "ADS") || strings.EqualFold(in.Module, "ADSModule") {
				continue
			}
			name := in.FriendlyName
			if name == "" {
				name = in.InstanceName
			}
			up, tone, words := appStateWords(in.Running, in.AppState)
			v := GameView{ID: in.InstanceID, Name: name, Game: in.ModuleDisplayName, Running: up, Tone: tone, Words: words, CanStop: up}
			if v.Game == "" {
				v.Game = in.Module
			}
			if in.Suspended {
				v.Tone, v.Words = "grey", "Switched off in AMP"
			}
			if m, ok := in.Metrics["Active Users"]; ok && up {
				p, mx := int(m.RawValue), int(m.MaxValue)
				v.Players = &p
				if mx > 0 {
					v.Max = &mx
				}
			}
			out = append(out, v)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Running != out[j].Running {
			return out[i].Running
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

func (s *Service) instances(ctx context.Context) ([]ampTarget, ampSetting, error) {
	tok, a, err := s.ampSession(ctx, false)
	if err != nil {
		return nil, a, err
	}
	var ts []ampTarget
	err = ampCall(ctx, a.URL, "ADSModule/GetInstances", map[string]any{"SESSIONID": tok}, &ts)
	if errors.Is(err, errAMPSignIn) {
		if tok, _, err = s.ampSession(ctx, true); err == nil {
			err = ampCall(ctx, a.URL, "ADSModule/GetInstances", map[string]any{"SESSIONID": tok}, &ts)
		}
	}
	return ts, a, err
}

func (s *Service) games(w http.ResponseWriter, r *http.Request) {
	ts, a, err := s.instances(r.Context())
	if a.URL == "" {
		webserver.WriteJSON(w, http.StatusOK, map[string]any{"set_up": false, "games": []GameView{}})
		return
	}
	if err != nil {
		webserver.WriteJSON(w, http.StatusOK, map[string]any{"set_up": true, "games": []GameView{}, "problem": err.Error()})
		return
	}
	webserver.WriteJSON(w, http.StatusOK, map[string]any{"set_up": true, "games": gameViews(ts), "link": a.URL})
}

var guid = regexp.MustCompile(`^[0-9a-fA-F-]{8,64}$`)

func (s *Service) gameAction(w http.ResponseWriter, r *http.Request) {
	id, action := r.PathValue("id"), r.PathValue("action")
	if !guid.MatchString(id) || (action != "start" && action != "stop") {
		webserver.Fail(w, http.StatusBadRequest, "start or stop a game server by its id")
		return
	}
	ctx := r.Context()
	ts, a, err := s.instances(ctx)
	if err != nil {
		webserver.Fail(w, http.StatusBadGateway, "Harbor could not reach AMP: "+err.Error())
		return
	}
	var in *ampInstance
	for _, t := range ts {
		for i := range t.AvailableInstances {
			if t.AvailableInstances[i].InstanceID == id {
				in = &t.AvailableInstances[i]
			}
		}
	}
	if in == nil {
		webserver.Fail(w, http.StatusNotFound, "AMP doesn't have that game server any more.")
		return
	}
	name := in.FriendlyName
	if name == "" {
		name = in.InstanceName
	}
	tok, _, err := s.ampSession(ctx, false)
	if err != nil {
		webserver.Fail(w, http.StatusBadGateway, err.Error())
		return
	}
	// A stopped instance is started as a whole; its game starts with it.
	if action == "start" && !in.Running {
		var res map[string]any
		if err := ampCall(ctx, a.URL, "ADSModule/StartInstance", map[string]any{"SESSIONID": tok, "InstanceName": in.InstanceName}, &res); err != nil {
			webserver.Fail(w, http.StatusBadGateway, err.Error())
			return
		}
		webserver.WriteJSON(w, http.StatusOK, map[string]any{"message": name + " is starting. It can take a minute or two."})
		return
	}
	inner, err := ampSignIn(ctx, a.URL, "ADSModule/Servers/"+id+"/API/Core/Login", a.Username, s.ampPassword(ctx))
	if err != nil {
		webserver.Fail(w, http.StatusBadGateway, "AMP did not let Harbor into "+name+". Give Harbor's AMP user access to this game server.")
		return
	}
	method := "Core/Start"
	if action == "stop" {
		method = "Core/Stop"
	}
	if err := ampCall(ctx, a.URL, "ADSModule/Servers/"+id+"/API/"+method, map[string]any{"SESSIONID": inner}, nil); err != nil {
		webserver.Fail(w, http.StatusBadGateway, err.Error())
		return
	}
	words := map[string]string{"start": " is starting.", "stop": " is stopping."}[action]
	webserver.WriteJSON(w, http.StatusOK, map[string]any{"message": name + words})
}
