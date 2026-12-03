package lab

import (
	"log/slog"
	"net/http"
)

// Middleware enveloppe un handler pour ajouter un comportement avant et après lui.
type Middleware func(http.Handler) http.Handler

// Chain applique les middlewares à h ; le premier de la liste est le plus extérieur.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for _, mw := range mws {
		h = mw(h)
	}
	return h
}

// RequestID donne un identifiant à chaque requête.
// TODO
func RequestID(gen func() string) Middleware {
	return func(next http.Handler) http.Handler { return next }
}

// AccessLog journalise une ligne par requête.
// TODO : le statut et la taille de la réponse ne sont pas connus ici.
func AccessLog(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r)
			log.Info("request", "method", r.Method, "path", r.URL.Path)
		})
	}
}

// Recover transforme une panique du handler en réponse 500.
// TODO
func Recover(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler { return next }
}
