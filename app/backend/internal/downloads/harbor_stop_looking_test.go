package downloads

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
	"github.com/HolyArrs/holyarrs/app/backend/internal/library"
)

// "Stop looking" is one ask that does both halves: the download goes, and
// its movie is no longer followed. Without it the movie stays followed.
func TestRemoveStopsLookingForTheMovie(t *testing.T) {
	for body, want := range map[string]int{
		`{"delete_files":true,"turn_down":true,"search_again":false,"stop_looking":true}`: 0,
		`{"delete_files":true,"turn_down":true,"search_again":false}`:                     1,
	} {
		w, m, id, _ := seededDownload(t, "qbittorrent", `{}`, Job{Detail: "uploading"})
		if err := execSQL(w, `UPDATE titles SET keep_up_to_date = 1`); err != nil {
			t.Fatal(err)
		}
		a := &Web{Store: w.s, Downloads: m, Library: &library.Service{Store: w.s}}
		r := httptest.NewRequest("POST", "/api/v1/downloads/"+strconv.FormatInt(id, 10)+"/remove", strings.NewReader(body))
		r.SetPathValue("id", strconv.FormatInt(id, 10))
		r = r.WithContext(webserver.ContextWith(r.Context(), webserver.Caller{UserID: 1, Role: webserver.RoleOwner, Via: "session"}))
		rec := httptest.NewRecorder()
		a.removeDownload(rec, r)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", body, rec.Code, rec.Body.String())
		}
		var keep int
		if err := w.s.Read().QueryRow("SELECT keep_up_to_date FROM titles").Scan(&keep); err != nil {
			t.Fatal(err)
		}
		if keep != want {
			t.Errorf("%s: followed %d, want %d", body, keep, want)
		}
	}
}
