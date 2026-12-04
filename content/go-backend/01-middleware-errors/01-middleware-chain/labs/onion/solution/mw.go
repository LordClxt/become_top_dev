// Package mw contient les middlewares de Comptoir.
package mw

import (
	"crypto/subtle"
	"fmt"
	"net/http"
	"time"
)

// Middleware enveloppe un handler.
type Middleware func(http.Handler) http.Handler

// Chain enveloppe h dans mws : le premier middleware est le plus à
// l'extérieur, il voit la requête en premier et la réponse en dernier.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// RequireToken laisse passer les requêtes qui portent
// « Authorization: Bearer <token> » ; les autres reçoivent 401 avec
// « WWW-Authenticate: Bearer », sans atteindre le handler.
func RequireToken(token string) Middleware {
	want := []byte("Bearer " + token)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got := []byte(r.Header.Get("Authorization"))
			if subtle.ConstantTimeCompare(got, want) != 1 {
				w.Header().Set("WWW-Authenticate", "Bearer")
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// SecurityHeaders pose des en-têtes de sécurité sur toutes les réponses.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

// ServerTiming ajoute « Server-Timing: app;dur=<ms> » à la réponse, avec la
// durée écoulée jusqu'à l'envoi des en-têtes.
func ServerTiming(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tw := &timingWriter{ResponseWriter: w, start: time.Now()}
		next.ServeHTTP(tw, r)
		tw.stamp() // le handler n'a rien écrit : les en-têtes partent après nous
	})
}

type timingWriter struct {
	http.ResponseWriter
	start   time.Time
	stamped bool
}

func (t *timingWriter) stamp() {
	if t.stamped {
		return
	}
	t.stamped = true
	ms := float64(time.Since(t.start).Microseconds()) / 1000
	t.Header().Set("Server-Timing", fmt.Sprintf("app;dur=%.3f", ms))
}

func (t *timingWriter) WriteHeader(code int) {
	t.stamp()
	t.ResponseWriter.WriteHeader(code)
}

func (t *timingWriter) Write(b []byte) (int, error) {
	t.stamp()
	return t.ResponseWriter.Write(b)
}

func (t *timingWriter) Unwrap() http.ResponseWriter { return t.ResponseWriter }
