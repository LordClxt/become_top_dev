package comptoir

import "sync"

// Ce fichier n'est pas à modifier.

// Order est une commande.
type Order struct {
	ID   int    `json:"id"`
	Item string `json:"item"`
	Qty  int    `json:"qty"`
}

// Store garde les commandes en mémoire. Sûr en concurrence.
type Store struct {
	mu     sync.Mutex
	next   int
	orders map[int]Order
}

// NewStore renvoie un Store vide.
func NewStore() *Store { return &Store{orders: map[int]Order{}} }

// Add enregistre o, lui attribue un identifiant et la renvoie.
func (s *Store) Add(o Order) Order {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	o.ID = s.next
	s.orders[o.ID] = o
	return o
}

// Get renvoie la commande id.
func (s *Store) Get(id int) (Order, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.orders[id]
	return o, ok
}
