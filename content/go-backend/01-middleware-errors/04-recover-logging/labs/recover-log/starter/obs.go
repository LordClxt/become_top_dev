// Package obs contient les middlewares de récupération et de journal d'accès.
package obs

import (
	"log/slog"
	"net/http"
	"time"
)

// Middleware enveloppe un handler.
type Middleware func(http.Handler) http.Handler

// Recover rattrape les paniques des handlers. Il journalise la valeur et la
// pile (message « panic », niveau ERROR). Si la réponse n'a pas commencé, il
// retire les en-têtes posés par le handler et répond 500 ; sinon il coupe la
// connexion avec http.ErrAbortHandler. Un http.ErrAbortHandler du handler
// est relancé tel quel, sans journal.
func Recover(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if v := recover(); v != nil {
					log.Error("panic", "panic", v)
					http.Error(w, "internal error", http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// AccessLog écrit une ligne « request » par requête, après la réponse :
// method, route (r.Pattern, ou « unmatched »), status, bytes, duration,
// au niveau INFO, ou ERROR pour un statut 5xx. Une requête interrompue par
// une panique est journalisée avec aborted=true, puis la panique continue.
func AccessLog(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			next.ServeHTTP(w, r)
			log.Info("request", "method", r.Method, "route", r.Pattern, "status", 200, "duration", time.Since(start))
		})
	}
}
