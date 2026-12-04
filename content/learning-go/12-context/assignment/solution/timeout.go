package lab

import (
	"context"
	"net/http"
	"time"
)

// Timeout renvoie un middleware qui limite chaque requête à ms millisecondes.
func Timeout(ms int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), time.Duration(ms)*time.Millisecond)
			defer cancel()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
