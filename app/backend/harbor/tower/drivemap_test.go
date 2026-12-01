package tower

import (
	"slices"
	"testing"
)

func TestParseLocations(t *testing.T) {
	if got := parseLocations([]byte("disk1,disk3\x00")); !slices.Equal(got, []string{"disk1", "disk3"}) {
		t.Fatalf("got %v", got)
	}
	if got := parseLocations(nil); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}
