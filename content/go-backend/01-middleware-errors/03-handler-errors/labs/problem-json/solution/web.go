// Package web permet aux handlers de Comptoir de renvoyer une error, et
// traduit cette erreur en réponse application/problem+json (RFC 9457).
package web

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

// HandlerFunc est un handler qui peut échouer.
type HandlerFunc func(http.ResponseWriter, *http.Request) error

// Error associe un statut HTTP et un message public à une erreur.
type Error struct {
	Status int    // statut HTTP
	Msg    string // message montré au client pour un statut 4xx
	Err    error  // cause, pour les journaux ; peut être nil
}

func (e *Error) Error() string {
	if e.Err != nil {
		return e.Msg + ": " + e.Err.Error()
	}
	return e.Msg
}

func (e *Error) Unwrap() error   { return e.Err }
func (e *Error) StatusCode() int { return e.Status }

// Problem est le corps d'une réponse d'erreur (RFC 9457).
type Problem struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail,omitempty"`
	Instance string `json:"instance,omitempty"`
}

type statusError interface {
	error
	StatusCode() int
}

// statusOf renvoie le statut de err et le message public éventuel.
func statusOf(err error) (int, string) {
	if se, ok := errors.AsType[statusError](err); ok {
		msg := se.Error()
		if e, ok := se.(*Error); ok {
			msg = e.Msg
		}
		return se.StatusCode(), msg
	}
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return http.StatusRequestEntityTooLarge, "request body too large"
	}
	return http.StatusInternalServerError, ""
}

// Handle adapte h en http.Handler. Une erreur renvoyée devient une réponse
// problem+json ; le message n'est montré que pour un statut 4xx, et les
// erreurs 5xx sont journalisées en entier. Si h avait déjà commencé sa
// réponse, l'erreur est seulement journalisée.
func Handle(log *slog.Logger, h HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tw := &trackingWriter{ResponseWriter: w}
		err := h(tw, r)
		if err == nil {
			return
		}
		if tw.started {
			log.ErrorContext(r.Context(), "error after response started",
				"method", r.Method, "path", r.URL.Path, "error", err.Error())
			return
		}
		status, msg := statusOf(err)
		p := Problem{Type: "about:blank", Title: http.StatusText(status), Status: status, Instance: r.URL.Path}
		if status < 500 {
			p.Detail = msg
		} else {
			log.ErrorContext(r.Context(), "request failed",
				"method", r.Method, "path", r.URL.Path, "status", status, "error", err.Error())
		}
		body, _ := json.Marshal(p)
		w.Header().Set("Content-Type", "application/problem+json")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(status)
		w.Write(append(body, '\n'))
	})
}

type trackingWriter struct {
	http.ResponseWriter
	started bool
}

func (t *trackingWriter) WriteHeader(code int) {
	t.started = true
	t.ResponseWriter.WriteHeader(code)
}

func (t *trackingWriter) Write(b []byte) (int, error) {
	t.started = true
	return t.ResponseWriter.Write(b)
}

func (t *trackingWriter) Unwrap() http.ResponseWriter { return t.ResponseWriter }
