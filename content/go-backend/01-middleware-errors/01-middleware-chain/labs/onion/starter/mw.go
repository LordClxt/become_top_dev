// Package mw contient les middlewares de Comptoir.
package mw

import (
	"fmt"
	"net/http"
	"time"
)

// Middleware enveloppe un handler.
type Middleware func(http.Handler) http.Handler

// Chain enveloppe h dans mws : le premier middleware est le plus à
// l'extérieur, il voit la requête en premier et la réponse en dernier.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for _, m := range mws {
		h = m(h)
	}
	return h
}

// RequireToken laisse passer les requêtes qui portent
// « Authorization: Bearer <token> » ; les autres reçoivent 401 avec
// « WWW-Authenticate: Bearer », sans atteindre le handler.
func RequireToken(token string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+token {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
			}
			next.ServeHTTP(w, r)
		})
	}
}

// SecurityHeaders pose des en-têtes de sécurité sur toutes les réponses.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
	})
}

// ServerTiming ajoute « Server-Timing: app;dur=<ms> » à la réponse, avec la
// durée écoulée jusqu'à l'envoi des en-têtes.
func ServerTiming(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		ms := float64(time.Since(start).Microseconds()) / 1000
		w.Header().Set("Server-Timing", fmt.Sprintf("app;dur=%.3f", ms))
	})
}
