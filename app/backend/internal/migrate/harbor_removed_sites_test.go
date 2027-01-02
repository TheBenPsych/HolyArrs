package migrate

import (
	"database/sql"
	"slices"
	"testing"
)

// An import leaves out a search site that a person removed.
func TestHarborImportLeavesRemovedSites(t *testing.T) {
	pr, so, ra := sameSetup()
	l := newMoveLab(t)
	if err := l.st.Write(t.Context(), func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO settings (grp, key, value, created_at, created_by, updated_at, updated_by) VALUES ('links', 'harbor_removed_sites', '["nyaa.si"]', 't', '{}', 't', '{}')`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	l.keep(t, pr, so, ra)
	if mv := l.move(t, Choices{}); mv.State != "done" {
		t.Fatalf("%+v", mv)
	}
	if got := l.sourceNames(t); !slices.Equal(got, []string{"MyJackett"}) {
		t.Fatalf("sources %v", got)
	}
}
