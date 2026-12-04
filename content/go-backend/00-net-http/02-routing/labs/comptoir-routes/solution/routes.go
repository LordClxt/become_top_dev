// Package api déclare les routes HTTP de Comptoir.
package api

import "net/http"

// Routes renvoie le routeur de Comptoir, avec les motifs de Go 1.22 : la
// méthode et les jokers sont dans le motif, le ServeMux répond 404 et 405.
func Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", home)
	mux.HandleFunc("GET /orders", list)
	mux.HandleFunc("POST /orders", create)
	mux.HandleFunc("GET /orders/latest", latest)
	mux.HandleFunc("GET /orders/{id}", show)
	mux.HandleFunc("DELETE /orders/{id}", cancel)
	mux.HandleFunc("GET /orders/{id}/lines/{n}", line)
	mux.HandleFunc("GET /docs/{path...}", docs)
	return mux
}

// Count enveloppe next et compte chaque requête dans hits, par motif de
// route : le ServeMux renseigne r.Pattern pendant ServeHTTP. Une requête
// sans route est comptée sous "unmatched".
func Count(next http.Handler, hits *Hits) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		label := r.Pattern
		if label == "" {
			label = "unmatched"
		}
		hits.Add(label)
	})
}
