package alerts

import "testing"

func TestNtfyActions(t *testing.T) {
	got := ntfyActions([]Action{
		{Label: "Approve", URL: "http://192.168.1.105:6262/api/v1/public/harbor/ask/7/approve/9/abc"},
		{Label: "Turn down", URL: "http://192.168.1.105:6262/api/v1/public/harbor/ask/7/turn-down/9/abc"},
		{Label: "Héllo", URL: "http://x/y"},
		{Label: "No host", URL: "/api"},
	})
	want := `[{"action":"http","label":"Approve","url":"http://192.168.1.105:6262/api/v1/public/harbor/ask/7/approve/9/abc","method":"POST","clear":true},` +
		`{"action":"http","label":"Turn down","url":"http://192.168.1.105:6262/api/v1/public/harbor/ask/7/turn-down/9/abc","method":"POST","clear":true}]`
	if got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
	if ntfyActions(nil) != "" {
		t.Fatal("no buttons should give no header")
	}
}
