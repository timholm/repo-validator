package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/timholm/repo-validator/internal/db"
)

type Server struct {
	store *db.Store
	mux   *http.ServeMux
	port  string
}

func NewServer(store *db.Store, port string) *http.Server {
	mux := http.NewServeMux()
	s := &Server{store: store, mux: mux, port: port}

	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /scores", s.handleScores)
	mux.HandleFunc("GET /scores/", s.handleScoreByRepo)

	return &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *Server) handleScores(w http.ResponseWriter, r *http.Request) {
	scores, err := s.store.ListScores(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(scores)
}

func (s *Server) handleScoreByRepo(w http.ResponseWriter, r *http.Request) {
	// Extract repo name from path: /scores/owner/repo
	path := strings.TrimPrefix(r.URL.Path, "/scores/")
	if path == "" {
		http.Error(w, "repo name required", http.StatusBadRequest)
		return
	}

	score, err := s.store.GetScore(r.Context(), path)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(score)
}
