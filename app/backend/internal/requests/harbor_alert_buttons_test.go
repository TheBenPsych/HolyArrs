package requests

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/alerts"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
)

func TestHarborAlertButtons(t *testing.T) {
	t.Setenv("HARBOR_ADDRESS", "http://192.168.1.105:6262/")
	harborButtonKey.key = nil
	t.Cleanup(func() { harborButtonKey.key = nil })
	r := newRig(t)
	ctx := context.Background()
	res, err := r.svc.Ask(ctx, r.ana, "693134")
	if err != nil {
		t.Fatal(err)
	}
	r.svc.Wait()
	var waiting *alerts.Message
	r.fake.mu.Lock()
	for i := range r.fake.sent {
		if r.fake.sent[i].Moment == alerts.MomentWaiting {
			waiting = &r.fake.sent[i]
		}
	}
	r.fake.mu.Unlock()
	if waiting == nil || len(waiting.Actions) != 2 || waiting.Actions[1].Label != "Approve" || waiting.Actions[0].Label != "Turn down" {
		t.Fatalf("someone-asked alert should carry Turn down and Approve: %+v", waiting)
	}
	approve, _ := url.Parse(waiting.Actions[1].URL)
	if approve.Host != "192.168.1.105:6262" || !strings.HasPrefix(approve.Path, HarborAlertPrefix) {
		t.Fatalf("approve address: %s", approve)
	}

	h := &AskHandlers{Svc: r.svc, Store: r.st}
	m := http.NewServeMux()
	h.HarborAlertRoutes(m)
	post := func(path string) int {
		w := httptest.NewRecorder()
		m.ServeHTTP(w, httptest.NewRequest(http.MethodPost, path, nil))
		return w.Code
	}
	// A changed signature or another ask is refused.
	if c := post(approve.Path[:len(approve.Path)-3] + "abc"); c != http.StatusForbidden {
		t.Fatalf("bad signature: %d", c)
	}
	if c := post(strings.Replace(approve.Path, "/approve/", "/turn-down/", 1)); c != http.StatusForbidden {
		t.Fatalf("approve signature used to turn down: %d", c)
	}
	if c := post(approve.Path); c != http.StatusOK {
		t.Fatalf("approve: %d", c)
	}
	a, err := get(ctx, r.st.Read(), res.Ask.ID)
	if err != nil || a.State == domain.AskAsked {
		t.Fatalf("ask should be approved: %+v %v", a.State, err)
	}
	// Pressing again just says it was answered.
	if c := post(approve.Path); c != http.StatusOK {
		t.Fatalf("second press: %d", c)
	}
	// Three days later the button is too old.
	r.clock = r.clock.Add(4 * 24 * time.Hour)
	if c := post(approve.Path); c != http.StatusGone {
		t.Fatalf("old button: %d", c)
	}
}

func TestHarborAlertButtonsNeedAnAddress(t *testing.T) {
	t.Setenv("HARBOR_ADDRESS", "")
	r := newRig(t)
	if b := r.svc.harborAskButtons(context.Background(), 1); b != nil {
		t.Fatalf("no address, no buttons: %+v", b)
	}
}
