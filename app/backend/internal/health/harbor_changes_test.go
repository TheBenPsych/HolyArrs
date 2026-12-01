package health

import "testing"

func TestNoteChangeKeepsSecretsOut(t *testing.T) {
	data := map[string]any{}
	noteChange(data, "/api/v1/settings/search", map[string]any{"max_age": 30.0, "nested": map[string]any{"on": true}}, map[string]any{"max_age": 60.0, "nested": map[string]any{"on": false}})
	if data["path"] != "/settings/search" {
		t.Fatalf("path %v", data["path"])
	}
	ch, _ := data["changes"].([]Change)
	if len(ch) != 2 || ch[0] != (Change{Key: "max_age", Old: "30", New: "60"}) || ch[1].Key != "nested.on" {
		t.Fatalf("changes %+v", ch)
	}
	if data["before"] == nil {
		t.Fatal("a page with no secrets keeps what it held, for Undo")
	}

	secret := map[string]any{}
	noteChange(secret, "/api/v1/settings/proxy", map[string]any{"password": "hunter2", "host": "a"}, map[string]any{"password": "hunter3", "host": "b"})
	if secret["before"] != nil {
		t.Fatal("a page holding a password must not be kept")
	}
	for _, c := range secret["changes"].([]Change) {
		if c.Key == "password" && (c.Old != "hidden" || c.New != "hidden") {
			t.Fatalf("password shown: %+v", c)
		}
	}
}
