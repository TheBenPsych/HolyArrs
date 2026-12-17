package health

import (
	"testing"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
)

func TestHarborQuietSourcesAndWords(t *testing.T) {
	if !harborQuietSource(domain.Source{State: "paused"}) || harborQuietSource(domain.Source{State: "enabled"}) {
		t.Fatal("only a paused site is quiet")
	}
	rs := []Result{{Message: "Source X: HolyArrs could not reach it. HolyArrs tries again on its own."}}
	harborWords(rs)
	if rs[0].Message != "Source X: Harbor could not reach it. Harbor tries again on its own." {
		t.Fatalf("got %q", rs[0].Message)
	}
}
