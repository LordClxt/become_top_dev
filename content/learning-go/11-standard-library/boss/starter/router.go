// Package lab contient un routeur HTTP compatible avec les motifs de http.ServeMux.
package lab

import (
	"errors"
	"net/http"
)

var (
	// ErrInvalidPattern signale un motif mal écrit.
	ErrInvalidPattern = errors.New("invalid pattern")
	// ErrConflict signale deux motifs qui se recouvrent sans que l'un soit plus spécifique.
	ErrConflict = errors.New("conflicting patterns")
)

// Router associe des motifs « [MÉTHODE ]/chemin » à des handlers.
type Router struct {
	// À toi de choisir les champs. La valeur zéro doit être utilisable.
}

// Handle enregistre h pour pattern.
func (rt *Router) Handle(pattern string, h http.Handler) error {
	return errors.New("not implemented")
}

// ServeHTTP choisit le motif le plus spécifique et appelle son handler.
func (rt *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	http.NotFound(w, req)
}
