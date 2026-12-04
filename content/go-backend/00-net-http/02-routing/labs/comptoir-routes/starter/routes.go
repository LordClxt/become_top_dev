// Package api déclare les routes HTTP de Comptoir.
package api

import (
	"net/http"
	"strings"
)

// Routes renvoie le routeur de Comptoir. Ce code date d'avant Go 1.22 : un
// préfixe par ressource, et le découpage du chemin à la main.
func Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			home(w, r)
			return
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			create(w, r)
			return
		}
		list(w, r)
	})
	mux.HandleFunc("/orders/", func(w http.ResponseWriter, r *http.Request) {
		rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/orders/"), "/")
		parts := strings.Split(rest, "/")
		switch {
		case len(parts) == 1 && parts[0] == "latest":
			latest(w, r)
		case len(parts) == 1:
			r.SetPathValue("id", parts[0])
			if r.Method == http.MethodDelete {
				cancel(w, r)
				return
			}
			show(w, r)
		case len(parts) == 3 && parts[1] == "lines":
			r.SetPathValue("id", parts[0])
			r.SetPathValue("n", parts[2])
			line(w, r)
		default:
			http.NotFound(w, r)
		}
	})
	mux.HandleFunc("/docs/", func(w http.ResponseWriter, r *http.Request) {
		r.SetPathValue("path", strings.TrimPrefix(r.URL.Path, "/docs/"))
		docs(w, r)
	})
	return mux
}

// Count enveloppe next et compte chaque requête dans hits.
func Count(next http.Handler, hits *Hits) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(r.Method + " " + r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
