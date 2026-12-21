package accounts

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

func TestHarborGlowfinKey(t *testing.T) {
	st, err := database.Open(t.TempDir(), database.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	dir := t.TempDir()
	file := filepath.Join(dir, HarborGlowfinKeyFile)
	// No owner yet: nothing is made.
	if err := HarborGlowfinKey(ctx, st, dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); err == nil {
		t.Fatal("no owner, no key")
	}
	if err := st.Write(ctx, func(tx *sql.Tx) error {
		_, err := database.Insert(tx, "users", &domain.User{Name: "ben", Role: "owner", State: "active"}, domain.System)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := HarborGlowfinKey(ctx, st, dir); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(file)
	first := strings.TrimSpace(string(b))
	if err != nil || !strings.HasPrefix(first, keyPrefix) {
		t.Fatalf("key file: %q %v", first, err)
	}
	var who webserver.Caller
	if _, _, _, _, _, _, err := keyBy(ctx, st.Read(), sum(first), &who); err != nil || who.Name != "ben" {
		t.Fatalf("the key should work as the owner: %+v %v", who, err)
	}
	// Running again keeps a working key.
	_ = HarborGlowfinKey(ctx, st, dir)
	if b, _ := os.ReadFile(file); strings.TrimSpace(string(b)) != first {
		t.Fatal("a working key should be kept")
	}
	// A lost file makes a new key and the old one stops working.
	_ = os.Remove(file)
	_ = HarborGlowfinKey(ctx, st, dir)
	b, _ = os.ReadFile(file)
	if second := strings.TrimSpace(string(b)); second == first || second == "" {
		t.Fatal("a new key should be made")
	}
	var n int
	_ = st.Read().QueryRowContext(ctx, "SELECT count(*) FROM api_keys WHERE label = ?", harborGlowfinLabel).Scan(&n)
	if n != 1 {
		t.Fatalf("one Glowfin key, got %d", n)
	}
}
