// Package router est le routeur d'Atelier, écrit sans http.ServeMux.
package router

import (
	"errors"
	"net/http"
)

// Erreurs d'enregistrement.
var (
	ErrBadPattern = errors.New("router: bad pattern")
	ErrConflict   = errors.New("router: conflicting patterns")
)

// Router associe des motifs « MÉTHODE /chemin » à des handlers.
type Router struct{}

// New renvoie un routeur vide.
func New() *Router { return &Router{} }

// Handle enregistre h pour method et path. Rien n'est enregistré en cas d'erreur.
func (rt *Router) Handle(method, path string, h http.Handler) error {
	return nil
}

// ServeHTTP choisit la route la plus précise ; 404 si aucun chemin ne
// correspond, 405 avec Allow si aucune méthode ne correspond.
func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	http.NotFound(w, r)
}
