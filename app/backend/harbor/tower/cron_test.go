package tower

import (
	"testing"
	"time"
)

func TestNextCron(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.Local)
	got, ok := nextCron("0 3 * * *", now)
	if !ok {
		t.Fatal("a daily 3 AM line should be read")
	}
	want := time.Date(2026, 12, 2, 3, 0, 0, 0, time.Local)
	if !got.Equal(want) {
		t.Fatalf("next run %v, want %v", got, want)
	}
	if _, ok := nextCron("not a cron line", now); ok {
		t.Fatal("a broken line should not be read")
	}
}
