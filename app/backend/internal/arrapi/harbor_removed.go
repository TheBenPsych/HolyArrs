package arrapi

import (
	"hash/fnv"
	"net/http"
	"strings"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/sources"
)

// harborLeftOut answers Prowlarr for a site a person removed in Angler: it
// hears yes, and nothing is saved. A refusal would make Prowlarr hold back
// every other site too. The made-up id answers 404 later, so Prowlarr only
// sends the site again and gets the same answer.
func (h *handler) harborLeftOut(w http.ResponseWriter, r *http.Request, p push) bool {
	if !sources.HarborRemoved(r.Context(), h.Store.Read(), p.name) {
		return false
	}
	sum := fnv.New32a()
	_, _ = sum.Write([]byte(strings.ToLower(p.name)))
	kind := h.sourceKind()
	writeJSON(w, http.StatusCreated, h.indexerOf(domain.Source{Meta: domain.Meta{ID: 2_000_000_000 + int64(sum.Sum32()%100_000_000)}, // Prowlarr keeps ids in 32 bits
		Name: p.name, Format: p.format, Protocol: p.protocol, URL: p.url, Kinds: []string{kind}, Categories: map[string][]int{kind: p.cats},
		MinSeeders: p.seeders, Priority: p.priority, UseFor: p.use, Extra: h.extras(nil, p, p.name)}))
	return true
}
