package lab

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
)

// User est l'utilisateur authentifié d'une requête.
type User struct {
	ID    string
	Admin bool
}

// ContextWithRequestID renvoie un contexte enfant qui porte l'identifiant de requête.
func ContextWithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, "request_id", id)
}

// RequestIDFromContext lit l'identifiant de requête.
func RequestIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value("request_id").(string)
	return id, ok
}

// ContextWithUser renvoie un contexte enfant qui porte l'utilisateur.
func ContextWithUser(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, "user", u)
}

// UserFromContext lit l'utilisateur.
func UserFromContext(ctx context.Context) (User, bool) {
	u, ok := ctx.Value("user").(User)
	return u, ok
}

// NewID crée un identifiant de requête. Les tests le remplacent.
var NewID = func() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Trace place un identifiant de requête dans le contexte : celui de l'en-tête X-Request-Id, ou un nouveau.
func Trace(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if id == "" {
			id = NewID()
		}
		w.Header().Set("X-Request-Id", id)
		next.ServeHTTP(w, r)
	})
}

// Decorate ajoute l'en-tête X-Request-Id à une requête sortante, d'après son contexte.
func Decorate(req *http.Request) *http.Request {
	return req
}

// Detach renvoie un contexte qui garde les valeurs de ctx mais n'est jamais annulé avec lui.
func Detach(ctx context.Context) context.Context {
	return ctx
}

// ContextHandler ajoute request_id à chaque ligne de journal écrite avec un contexte qui en porte un.
type ContextHandler struct {
	slog.Handler
}

// Handle ajoute l'attribut avant de passer la ligne au handler enveloppé.
func (h ContextHandler) Handle(ctx context.Context, r slog.Record) error {
	return h.Handler.Handle(ctx, r)
}
