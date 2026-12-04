package api

import (
	"fmt"
	"net/http"
	"sync"
)

// Les handlers de Comptoir, réduits à l'essentiel : chacun écrit son nom et
// les valeurs de chemin qu'il lit. Ce fichier n'est pas à modifier.

func home(w http.ResponseWriter, r *http.Request)   { fmt.Fprint(w, "home") }
func list(w http.ResponseWriter, r *http.Request)   { fmt.Fprint(w, "list") }
func latest(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "latest") }

func create(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusCreated)
	fmt.Fprint(w, "create")
}

func show(w http.ResponseWriter, r *http.Request) { fmt.Fprintf(w, "show %s", r.PathValue("id")) }

func cancel(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "cancel %s", r.PathValue("id"))
}

func line(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "line %s/%s", r.PathValue("id"), r.PathValue("n"))
}

func docs(w http.ResponseWriter, r *http.Request) { fmt.Fprintf(w, "docs %s", r.PathValue("path")) }

// Hits compte les requêtes par étiquette. Sûr en concurrence.
type Hits struct {
	mu sync.Mutex
	m  map[string]int
}

// Add ajoute une requête à l'étiquette label.
func (h *Hits) Add(label string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.m == nil {
		h.m = map[string]int{}
	}
	h.m[label]++
}

// Snapshot renvoie une copie des compteurs.
func (h *Hits) Snapshot() map[string]int {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make(map[string]int, len(h.m))
	for k, v := range h.m {
		out[k] = v
	}
	return out
}
