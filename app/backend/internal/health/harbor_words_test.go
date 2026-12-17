package health

import "testing"

func TestHarborWords(t *testing.T) {
	old := harborNamed
	defer func() { harborNamed = old }()
	rs := []Result{{Message: "Source X: HolyArrs could not reach it. HolyArrs tries again on its own."}}
	harborNamed = false
	harborWords(rs)
	if rs[0].Message[10:18] != "HolyArrs" {
		t.Fatalf("off Tower the words stay, got %q", rs[0].Message)
	}
	harborNamed = true
	harborWords(rs)
	if rs[0].Message != "Source X: Harbor could not reach it. Harbor tries again on its own." {
		t.Fatalf("got %q", rs[0].Message)
	}
}
