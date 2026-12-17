package issues

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

// Routes registers the Issues and Stats routes.
func (s *Service) Routes(m *http.ServeMux) {
	m.HandleFunc("GET /api/v1/harbor/issues", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, s.List()) })
	m.HandleFunc("GET /api/v1/harbor/stats", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, s.StatsFor(r.URL.Query().Get("range"))) })
	m.HandleFunc("POST /api/v1/harbor/issues/hide", s.hide)
	m.HandleFunc("POST /api/v1/harbor/issues/page", s.page)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Service) hide(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Key  string `json:"key"`
		Days int    `json:"days"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&in); err != nil || in.Key == "" || len(in.Key) > 300 {
		http.Error(w, `{"error":"which issue?"}`, http.StatusBadRequest)
		return
	}
	s.Hide(in.Key, in.Days)
	writeJSON(w, s.List())
}

func (s *Service) page(w http.ResponseWriter, r *http.Request) {
	var in PageReport
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&in); err != nil {
		http.Error(w, `{"error":"unreadable report"}`, http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	ok := s.reports.allow(s.now())
	s.mu.Unlock()
	if ok && !s.Page(in) {
		http.Error(w, `{"error":"unreadable report"}`, http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Run saves the counts every two minutes and once more when ctx ends.
func (s *Service) Run(ctx context.Context) {
	t := time.NewTicker(2 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			if err := s.Save(); err != nil {
				log.Printf("harbor: issues: save: %v", err)
			}
			return
		case <-t.C:
			if err := s.Save(); err != nil {
				log.Printf("harbor: issues: save: %v", err)
			}
		}
	}
}
