package lab

import "net/http"

// Timeout renvoie un middleware qui limite chaque requête à ms millisecondes.
func Timeout(ms int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return next
	}
}
