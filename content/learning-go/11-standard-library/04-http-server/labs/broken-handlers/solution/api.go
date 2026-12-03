package lab

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
)

// Job est un job de Relay.
type Job struct {
	ID       string `json:"id"`
	Priority int    `json:"priority"`
}

// Store garde les jobs en mémoire.
type Store struct {
	mu   sync.Mutex
	jobs map[string]Job
}

// NewStore crée un store vide.
func NewStore() *Store { return &Store{jobs: map[string]Job{}} }

// Routes renvoie le routeur de l'API : GET et POST sur /jobs, protégés par un jeton.
func Routes(s *Store, token string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /jobs/{id}", s.get)
	mux.HandleFunc("POST /jobs", s.create)
	return RequireToken(token)(mux)
}

func (s *Store) get(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	job, ok := s.jobs[r.PathValue("id")]
	s.mu.Unlock()
	if !ok {
		http.Error(w, "no such job", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, job)
}

func (s *Store) create(w http.ResponseWriter, r *http.Request) {
	var job Job
	if err := json.NewDecoder(r.Body).Decode(&job); err != nil || job.ID == "" {
		http.Error(w, "invalid job", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	s.jobs[job.ID] = job
	s.mu.Unlock()
	w.Header().Set("Location", "/jobs/"+job.ID)
	writeJSON(w, http.StatusCreated, job)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// RequireToken refuse les requêtes sans en-tête « Authorization: Bearer <token> ».
func RequireToken(token string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok || got != token {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
