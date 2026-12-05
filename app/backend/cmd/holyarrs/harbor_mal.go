package main

// Harbor (Batch list 1, C1): anime names come from MyAnimeList first
// (internal/metadata/harbor_mal.go). HARBOR_MAL=off turns it off;
// HARBOR_JIKAN_URL names a stand-in. Tests never reach MyAnimeList.

import (
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/outbound"
	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

func init() {
	if testing.Testing() || strings.EqualFold(strings.TrimSpace(os.Getenv("HARBOR_MAL")), "off") {
		return
	}
	base := strings.TrimRight(os.Getenv("HARBOR_JIKAN_URL"), "/")
	cl := http.DefaultClient
	if base == "" {
		base = metadata.JikanBase
		t := http.DefaultTransport.(*http.Transport).Clone()
		t.DialContext = outbound.PolicyDialer(outbound.PublicOnly).DialContext
		cl = &http.Client{Transport: t}
	}
	j := &metadata.Jikan{BaseURL: base, HTTP: cl, UserAgent: metadata.UserAgentFor(version)}
	metadata.MALNames = j.Names
}
