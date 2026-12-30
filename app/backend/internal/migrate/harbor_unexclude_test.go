package migrate

import (
	"context"
	"database/sql"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

// A show the old app still has comes over even when an earlier import put
// its old exclusion on the Never-add list. One a person put there stays off.
func TestHarborUnexclude(t *testing.T) {
	for reason, comes := range map[string]bool{harborExcluded: true, "deleted from the Library": false} {
		right := cunk(map[string]string{"tmdb": "211", "tvdb": "414217", "imdb": "tt16867040"})
		l, _ := cunkSetup(t, cunkSonarr, []metadata.Show{right}, cunkFiles...)
		row := mediafiles.NeverAdd{Kind: "show", SourceIDs: map[string]string{"tvdb": "414217"}, Name: "Cunk on Earth", Reason: reason}
		if err := l.st.Write(context.Background(), func(tx *sql.Tx) error {
			_, err := database.Insert(tx, "never_add", &row, domain.System)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		got := lineOf(t, l.move(t, Choices{}).Report, cunkKey)
		if (got.Result != ResFailed) != comes {
			t.Fatalf("%s: line %+v", reason, got)
		}
		left := 1
		if comes {
			left = 0
		}
		if n := l.count(t, "SELECT count(*) FROM never_add WHERE kind = 'show'"); n != left {
			t.Fatalf("%s: %d on the Never-add list", reason, n)
		}
	}
}
