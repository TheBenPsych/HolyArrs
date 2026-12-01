package tower

import (
	"testing"
	"time"
)

func TestUpdateTrouble(t *testing.T) {
	now := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)
	lines := []string{
		"2026-12-01 10:00 Updating Harbor (a newer build is ready)",
		"2026-12-01 10:01   PROBLEM  Harbor's update didn't finish. See harbor-update-last.txt",
		"2026-12-01 11:00 Updating Tower's helper (the setup command changed)",
		"2026-12-01 11:02   PROBLEM  the setup command didn't finish. See autosetup-last.txt",
		"2026-12-01 12:02   ok  done",
		"2026-11-20 12:02 Recyclarr: PROBLEM syncing the new settings.",
	}
	got := updateTrouble(lines, now)
	if len(got) != 1 || got[0].Key[:13] != "update:harbor" {
		t.Fatalf("want only Harbor's failed update, got %+v", got)
	}
	if got := updateTrouble(append(lines, "2026-12-01 13:00   ok  Harbor updated itself"), now); len(got) != 0 {
		t.Fatalf("a later good update clears it, got %+v", got)
	}
}

func TestStoppedApps(t *testing.T) {
	apps := []appRow{
		{Name: "jellyfin", State: "exited", Status: "Exited (1) 5 minutes ago"},
		{Name: "tdarr", State: "exited", Status: "Exited (0) 2 days ago"},
		{Name: "trailarr", State: "restarting", Status: "Restarting (1)"},
		{Name: "harbor", State: "exited", Status: "Exited (1)"},
	}
	got := stoppedApps(apps, nil)
	if len(got) != 2 {
		t.Fatalf("want jellyfin and trailarr, got %+v", got)
	}
	if got[0].Level != "red" || got[0].Do != "/harbor/tower/apps/jellyfin/start" {
		t.Fatalf("jellyfin: %+v", got[0])
	}
	if got[1].Level != "amber" || got[1].Do != "/harbor/tower/apps/trailarr/restart" {
		t.Fatalf("trailarr: %+v", got[1])
	}
	if got := stoppedApps(apps[:1], map[string]string{"jellyfin": "start"}); got[0].Do != "" {
		t.Fatalf("an app already asked has no button: %+v", got[0])
	}
}
