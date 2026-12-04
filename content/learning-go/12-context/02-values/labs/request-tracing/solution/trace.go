package lab

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
)

type ctxKey int

const (
	_ ctxKey = iota
	requestIDKey
	userKey
)

// User est l'utilisateur authentifié d'une requête.
type User struct {
	ID    string
	Admin bool
}

// ContextWithRequestID renvoie un contexte enfant qui porte l'identifiant de requête.
func ContextWithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

// RequestIDFromContext lit l'identifiant de requête.
func RequestIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(requestIDKey).(string)
	return id, ok
}

// ContextWithUser renvoie un contexte enfant qui porte l'utilisateur.
func ContextWithUser(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, userKey, u)
}

// UserFromContext lit l'utilisateur.
func UserFromContext(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(userKey).(User)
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
		next.ServeHTTP(w, r.WithContext(ContextWithRequestID(r.Context(), id)))
	})
}

// Decorate ajoute l'en-tête X-Request-Id à une requête sortante, d'après son contexte.
func Decorate(req *http.Request) *http.Request {
	if id, ok := RequestIDFromContext(req.Context()); ok {
		req.Header.Set("X-Request-Id", id)
	}
	return req
}

// Detach renvoie un contexte qui garde les valeurs de ctx mais n'est jamais annulé avec lui.
func Detach(ctx context.Context) context.Context {
	return context.WithoutCancel(ctx)
}

// ContextHandler ajoute request_id à chaque ligne de journal écrite avec un contexte qui en porte un.
type ContextHandler struct {
	slog.Handler
}

// Handle ajoute l'attribut avant de passer la ligne au handler enveloppé.
func (h ContextHandler) Handle(ctx context.Context, r slog.Record) error {
	if id, ok := RequestIDFromContext(ctx); ok {
		r.AddAttrs(slog.String("request_id", id))
	}
	return h.Handler.Handle(ctx, r)
}

// WithAttrs garde l'enveloppe autour du nouveau handler.
func (h ContextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return ContextHandler{h.Handler.WithAttrs(attrs)}
}

// WithGroup garde l'enveloppe autour du nouveau handler.
func (h ContextHandler) WithGroup(name string) slog.Handler {
	return ContextHandler{h.Handler.WithGroup(name)}
}
