// Package orders contient les handlers de commandes de Comptoir.
package orders

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// Order est une commande.
type Order struct {
	ID   int    `json:"id"`
	Item string `json:"item"`
	Qty  int    `json:"qty"`
}

// Store garde les commandes en mémoire.
type Store struct {
	mu     sync.Mutex
	next   int
	orders map[int]Order
}

// NewStore renvoie un Store vide.
func NewStore() *Store { return &Store{orders: map[int]Order{}} }

func (s *Store) add(o Order) Order {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	o.ID = s.next
	s.orders[o.ID] = o
	return o
}

func (s *Store) find(id int) (Order, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.orders[id]
	return o, ok
}

// Create traite POST /orders : 201, Location, Server-Timing et la commande en JSON.
func (s *Store) Create(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var in Order
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if in.Qty <= 0 {
		http.Error(w, "qty must be positive", http.StatusUnprocessableEntity)
		return
	}
	o := s.add(in)
	body, err := json.Marshal(o)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "application/json")
	h.Set("Location", fmt.Sprintf("/orders/%d", o.ID))
	h.Set("Server-Timing", fmt.Sprintf("app;dur=%.3f", float64(time.Since(start).Microseconds())/1000))
	w.WriteHeader(http.StatusCreated)
	w.Write(append(body, '\n'))
}

// Show traite GET /orders?id=N : la commande, ou 404.
func (s *Store) Show(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	o, ok := s.find(id)
	if !ok {
		http.Error(w, "order not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(o)
}
