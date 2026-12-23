package requests

// Harbor only (not part of HolyArrs): Approve and Turn down right on the
// "someone asked" phone alert (redesign 3, part 6; Ben's pick 2026-11-30).
//
// The alert carries two addresses on Harbor. Pressing a button makes the
// phone (the ntfy app) POST to one; no sign-in is needed because the address
// holds a signature only Harbor can make, for that one ask and that one
// answer, good for three days. The answer is made as the owner.
//
// Harbor's address comes from HARBOR_ADDRESS (the install script sets it to
// http://<Tower>:<port>). Without it the alert has no buttons, as before.
// The phone has to reach that address: at home on Wi-Fi, or through Tailscale.

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/alerts"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

// HarborAlertPrefix is where the alert buttons post; accounts lets it through
// without a sign-in (the signature in the path is the key).
const HarborAlertPrefix = "/api/v1/public/harbor/ask/"

const harborButtonDays = 3

var harborButtonKey struct {
	mu  sync.Mutex
	key []byte
}

// harborAddress is Harbor's address as the phone reaches it, or "".
func harborAddress() string {
	a := strings.TrimRight(strings.TrimSpace(os.Getenv("HARBOR_ADDRESS")), "/")
	if !strings.HasPrefix(a, "http://") && !strings.HasPrefix(a, "https://") {
		return ""
	}
	return a
}

// harborButtonSecret is the signing key: 32 random bytes kept in the
// settings table, made on first use.
func harborButtonSecret(ctx context.Context, store *database.Store) ([]byte, error) {
	harborButtonKey.mu.Lock()
	defer harborButtonKey.mu.Unlock()
	if harborButtonKey.key != nil {
		return harborButtonKey.key, nil
	}
	const key = "harbor_alert_buttons_key"
	var v string
	err := store.Read().QueryRowContext(ctx, "SELECT value FROM settings WHERE grp = 'this_app' AND key = ?", key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) || err == nil && v == "" {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			return nil, err
		}
		v = base64.RawURLEncoding.EncodeToString(b)
		now := database.FormatTime(time.Now())
		by, _ := json.Marshal(domain.System)
		err = store.Write(ctx, func(tx *sql.Tx) error {
			_, err := tx.Exec(`INSERT INTO settings (grp, key, value, created_at, created_by, updated_at, updated_by) VALUES ('this_app', ?, ?, ?, ?, ?, ?) ON CONFLICT (grp, key) DO NOTHING`, key, v, now, string(by), now, string(by))
			return err
		})
		if err == nil {
			err = store.Read().QueryRowContext(ctx, "SELECT value FROM settings WHERE grp = 'this_app' AND key = ?", key).Scan(&v)
		}
	}
	if err != nil {
		return nil, err
	}
	b, err := base64.RawURLEncoding.DecodeString(v)
	if err != nil || len(b) < 32 {
		return nil, fmt.Errorf("alert button key unreadable")
	}
	harborButtonKey.key = b
	return b, nil
}

func harborButtonSign(key []byte, id int64, do string, until int64) string {
	m := hmac.New(sha256.New, key)
	fmt.Fprintf(m, "ask|%d|%s|%d", id, do, until)
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// harborAskButtons are the Approve and Turn down buttons for ask id, or nil.
func (s *Service) harborAskButtons(ctx context.Context, id int64) []alerts.Action {
	base := harborAddress()
	if base == "" || s.Store == nil {
		return nil
	}
	key, err := harborButtonSecret(ctx, s.Store)
	if err != nil {
		return nil
	}
	until := s.now().Add(harborButtonDays * 24 * time.Hour).Unix()
	link := func(do string) string {
		return fmt.Sprintf("%s%s%d/%s/%d/%s", base, HarborAlertPrefix, id, do, until, harborButtonSign(key, id, do, until))
	}
	return []alerts.Action{{Label: "Turn down", URL: link("turn-down")}, {Label: "Approve", URL: link("approve")}}
}

// HarborAlertRoutes registers the alert button route.
func (h *AskHandlers) HarborAlertRoutes(m *http.ServeMux) {
	// Written out (it is HarborAlertPrefix), so the route lists can read it.
	m.HandleFunc("POST /api/v1/public/harbor/ask/{id}/{do}/{until}/{sig}", h.harborAlertAnswer)
}

func (h *AskHandlers) harborAlertAnswer(w http.ResponseWriter, r *http.Request) {
	id, err1 := strconv.ParseInt(r.PathValue("id"), 10, 64)
	until, err2 := strconv.ParseInt(r.PathValue("until"), 10, 64)
	do := r.PathValue("do")
	if err1 != nil || err2 != nil || (do != "approve" && do != "turn-down") {
		webserver.Fail(w, http.StatusNotFound, "this button is not Angler's")
		return
	}
	key, err := harborButtonSecret(r.Context(), h.Store)
	if err != nil {
		webserver.Internal(w, "api", err)
		return
	}
	if !hmac.Equal([]byte(r.PathValue("sig")), []byte(harborButtonSign(key, id, do, until))) {
		webserver.Fail(w, http.StatusForbidden, "this button is not Angler's")
		return
	}
	if h.Svc.now().Unix() > until {
		webserver.Fail(w, http.StatusGone, "this alert is too old; answer it on the Requests page")
		return
	}
	owner, err := harborOwner(r.Context(), h.Store.Read())
	if err != nil {
		webserver.Fail(w, http.StatusConflict, "Angler has no owner yet")
		return
	}
	a, err := get(r.Context(), h.Store.Read(), id)
	if err != nil {
		h.askError(w, err)
		return
	}
	if a.State != domain.AskAsked {
		webserver.WriteJSON(w, http.StatusOK, map[string]any{"said": "Already answered", "state": a.State})
		return
	}
	if do == "approve" {
		if h.PartOff != nil && h.PartOff(w, a.Kind) {
			return
		}
		_, err = h.Svc.Approve(r.Context(), id, owner, ApproveOptions{})
	} else {
		_, err = h.Svc.TurnDown(r.Context(), id, owner, "")
	}
	if err != nil {
		h.askError(w, err)
		return
	}
	webserver.WriteJSON(w, http.StatusOK, map[string]any{"said": map[string]string{"approve": "Approved", "turn-down": "Turned down"}[do] + " " + a.Name})
}

// harborOwner is the owner as Requests sees them.
func harborOwner(ctx context.Context, q database.Querier) (Person, error) {
	var p Person
	err := q.QueryRowContext(ctx, "SELECT id, name FROM users WHERE role = 'owner' AND state = 'active' ORDER BY id LIMIT 1").Scan(&p.UserID, &p.Name)
	p.Owner, p.NoLimit = true, true
	return p, err
}
