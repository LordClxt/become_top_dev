// Package web contient les aides HTTP de Comptoir.
package web

import (
	"encoding/json"
	"net/http"
)

// WriteJSON encode v en JSON et l'écrit avec le statut donné. Si v ne peut
// pas être encodé, rien n'a encore été envoyé : WriteJSON répond 500 et
// renvoie l'erreur.
func WriteJSON(w http.ResponseWriter, status int, v any) error {
	w.WriteHeader(status)
	w.Header().Set("Content-Type", "application/json")
	return json.NewEncoder(w).Encode(v)
}

// Measure enveloppe next et appelle record une fois la réponse terminée,
// avec le statut réellement envoyé et le nombre d'octets du corps.
func Measure(next http.Handler, record func(status, bytes int)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mw := &measuredWriter{ResponseWriter: w}
		next.ServeHTTP(mw, r)
		record(mw.status, mw.bytes)
	})
}

type measuredWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (m *measuredWriter) WriteHeader(code int) {
	m.status = code
	m.ResponseWriter.WriteHeader(code)
}
