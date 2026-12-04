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
	body, err := json.Marshal(v)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return err
	}
	h := w.Header()
	h.Set("Content-Type", "application/json")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_, err = w.Write(append(body, '\n'))
	return err
}

// Measure enveloppe next et appelle record une fois la réponse terminée,
// avec le statut réellement envoyé et le nombre d'octets du corps.
func Measure(next http.Handler, record func(status, bytes int)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mw := &measuredWriter{ResponseWriter: w}
		next.ServeHTTP(mw, r)
		if mw.status == 0 {
			mw.status = http.StatusOK
		}
		record(mw.status, mw.bytes)
	})
}

type measuredWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (m *measuredWriter) WriteHeader(code int) {
	if m.status == 0 {
		m.status = code
	}
	m.ResponseWriter.WriteHeader(code)
}

func (m *measuredWriter) Write(b []byte) (int, error) {
	if m.status == 0 {
		m.status = http.StatusOK
	}
	n, err := m.ResponseWriter.Write(b)
	m.bytes += n
	return n, err
}

// Unwrap permet à http.ResponseController d'atteindre le ResponseWriter
// d'origine (Flush, délais…).
func (m *measuredWriter) Unwrap() http.ResponseWriter { return m.ResponseWriter }
