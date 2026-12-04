package relay

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

// Queue est la file de jobs vue par l'API.
type Queue interface {
	Enqueue(ctx context.Context, j Job) (id string, err error)
	Get(ctx context.Context, id string) (Job, error)
}

var (
	ErrNotFound = errors.New("relay: job not found")
	ErrFull     = errors.New("relay: queue full")
)

// API sert POST /jobs et GET /jobs/{id}.
type API struct {
	Queue Queue
}

// Handler renvoie le routeur de l'API.
func (a API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /jobs", a.create)
	mux.HandleFunc("GET /jobs/{id}", a.get)
	return mux
}

// create répond 201 et {"id": "..."} ; 400 pour un JSON illisible ou un job
// invalide ; 503 si la file est pleine ; 500 pour toute autre erreur de la file.
func (a API) create(w http.ResponseWriter, r *http.Request) {
	var j Job
	if err := json.NewDecoder(r.Body).Decode(&j); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if err := Validate(j); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	id, err := a.Queue.Enqueue(r.Context(), j)
	switch {
	case errors.Is(err, ErrFull):
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	case err != nil:
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

// get répond 200 et le job en JSON ; 404 s'il n'existe pas ; 500 sinon.
func (a API) get(w http.ResponseWriter, r *http.Request) {
	j, err := a.Queue.Get(r.Context(), r.PathValue("id"))
	switch {
	case errors.Is(err, ErrNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	case err != nil:
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, j)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
