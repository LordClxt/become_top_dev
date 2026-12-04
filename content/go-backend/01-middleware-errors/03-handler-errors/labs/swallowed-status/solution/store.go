package app

import (
	"errors"
	"fmt"
	"sync"
)

// Ce fichier n'est pas à modifier.

// ErrNotFound signale une commande inconnue.
var ErrNotFound = errors.New("order not found")

// Store garde des commandes en mémoire.
type Store struct {
	mu     sync.Mutex
	orders map[string]string
}

// NewStore renvoie un Store avec la commande "7".
func NewStore() *Store { return &Store{orders: map[string]string{"7": "café"}} }

// Get renvoie la commande id, ou une erreur qui enveloppe ErrNotFound.
func (s *Store) Get(id string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.orders[id]
	if !ok {
		return "", fmt.Errorf("store: get %q: %w", id, ErrNotFound)
	}
	return o, nil
}

// Delete supprime la commande id.
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.orders[id]; !ok {
		return fmt.Errorf("store: delete %q: %w", id, ErrNotFound)
	}
	delete(s.orders, id)
	return nil
}
