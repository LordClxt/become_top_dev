// Package observe est une pile d'observation pour net/http : identifiant
// de requête, journal d'accès, récupération des paniques, handlers qui
// renvoient une erreur, et travail en arrière-plan protégé.
package observe

import (
	"context"
	"log/slog"
	"net/http"
)

// Config règle la pile.
type Config struct {
	Logger         *slog.Logger
	TrustRequestID bool // reprendre un X-Request-Id entrant valide
}

// Stack est une pile d'observation.
type Stack struct {
	// TODO
}

// HandlerFunc est un handler qui peut échouer.
type HandlerFunc func(http.ResponseWriter, *http.Request) error

// Error choisit un statut ; Msg est public, Err privé.
type Error struct {
	Status int
	Msg    string
	Err    error
}

func (e *Error) Error() string { return e.Msg }

// New crée une pile.
func New(cfg Config) *Stack { return &Stack{} }

// Logger renvoie le journal de la pile, qui ajoute request_id.
func (s *Stack) Logger() *slog.Logger { return slog.Default() }

// RequestID renvoie l'identifiant de requête porté par ctx, ou "".
func RequestID(ctx context.Context) string { return "" }

// Wrap enveloppe h avec toute la pile.
func (s *Stack) Wrap(h http.Handler) http.Handler { return h }

// Handle adapte un handler qui peut échouer.
func (s *Stack) Handle(h HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
}

// Go lance f dans une goroutine protégée et renvoie un canal fermé quand
// f a terminé.
func (s *Stack) Go(ctx context.Context, task string, f func(context.Context)) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		f(ctx)
	}()
	return done
}
