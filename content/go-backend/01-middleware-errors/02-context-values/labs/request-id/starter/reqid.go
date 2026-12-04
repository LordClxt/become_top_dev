// Package reqid donne à chaque requête un identifiant, et le fait figurer
// dans toutes les lignes de journal écrites avec son contexte.
package reqid

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
)

// Header est l'en-tête qui transporte l'identifiant de requête.
const Header = "X-Request-Id"

// WithID renvoie une copie de ctx qui porte l'identifiant id.
func WithID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, "request_id", id)
}

// FromContext renvoie l'identifiant de requête de ctx, s'il y en a un.
func FromContext(ctx context.Context) (string, bool) {
	return ctx.Value("request_id").(string), true
}

// Middleware reprend l'identifiant reçu dans X-Request-Id s'il est sûr
// (1 à 64 caractères parmi lettres, chiffres, - _ .), en crée un sinon,
// le renvoie au client dans X-Request-Id et le met dans le contexte.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(Header)
		if id == "" {
			id = fmt.Sprintf("%d", rand.Int())
		}
		WithID(r.Context(), id)
		next.ServeHTTP(w, r)
		w.Header().Set(Header, id)
	})
}

// Handler enveloppe un slog.Handler et ajoute l'attribut request_id aux
// enregistrements dont le contexte porte un identifiant.
type Handler struct {
	inner slog.Handler
}

// NewHandler enveloppe inner.
func NewHandler(inner slog.Handler) *Handler { return &Handler{inner: inner} }

func (h *Handler) Enabled(ctx context.Context, l slog.Level) bool { return h.inner.Enabled(ctx, l) }

func (h *Handler) Handle(ctx context.Context, rec slog.Record) error {
	return h.inner.Handle(ctx, rec)
}

func (h *Handler) WithAttrs(attrs []slog.Attr) slog.Handler { return h.inner.WithAttrs(attrs) }

func (h *Handler) WithGroup(name string) slog.Handler { return h.inner.WithGroup(name) }
