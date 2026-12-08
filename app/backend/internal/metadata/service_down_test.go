package metadata

import (
	"testing"
	"time"
)

func TestServiceDown(t *testing.T) {
	var s *Service
	if s.Down() {
		t.Fatal("nil service is never down")
	}
	s = &Service{}
	if s.Down() {
		t.Fatal("new service is not down")
	}
	s.downSince.Store(time.Now().UnixNano())
	if !s.Down() {
		t.Fatal("service that just failed is down")
	}
	s.downSince.Store(time.Now().Add(-time.Hour).UnixNano())
	if s.Down() {
		t.Fatal("a failure an hour ago no longer counts")
	}
}
