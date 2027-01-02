package health

import "testing"

// A full drive is told by its own check and by its media folder's: Home gets one line, the worst.
func TestHarborAlertsOncePerKey(t *testing.T) {
	got := harborAlertsNow(HarborTowerInput{Checks: []harborCheck{
		{Kind: "disk_space", Subject: "Movies", State: Warning, Message: "Only 10 GB free"},
		{Kind: "library_folder", Subject: "Movies", State: Error, Message: "No space free"},
		{Kind: "disk_space", Subject: "Shows", State: Warning, Message: "Only 10 GB free"},
	}})
	if len(got) != 2 || got[0].Key != "space:Movies" || got[0].Level != "red" || got[1].Key != "space:Shows" {
		t.Fatalf("got %+v", got)
	}
}
