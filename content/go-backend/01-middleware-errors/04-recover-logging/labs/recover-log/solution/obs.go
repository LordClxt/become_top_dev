// Package obs contient les middlewares de récupération et de journal d'accès.
package obs

import (
	"log/slog"
	"net/http"
	"runtime/debug"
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
			before := w.Header().Clone()
			rw := &recorder{ResponseWriter: w}
			defer func() {
				v := recover()
				if v == nil {
					return
				}
				if v == http.ErrAbortHandler {
					panic(v)
				}
				log.ErrorContext(r.Context(), "panic",
					"panic", v, "method", r.Method, "path", r.URL.Path, "stack", string(debug.Stack()))
				if rw.status != 0 {
					panic(http.ErrAbortHandler)
				}
				h := w.Header()
				for k := range h {
					delete(h, k)
				}
				for k, vs := range before {
					h[k] = vs
				}
				http.Error(rw, "internal error", http.StatusInternalServerError)
			}()
			next.ServeHTTP(rw, r)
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
			rw := &recorder{ResponseWriter: w}
			aborted := true
			defer func() {
				status := rw.status
				if status == 0 {
					status = http.StatusOK
				}
				route := r.Pattern
				if route == "" {
					route = "unmatched"
				}
				level := slog.LevelInfo
				if status >= 500 {
					level = slog.LevelError
				}
				attrs := []slog.Attr{
					slog.String("method", r.Method),
					slog.String("route", route),
					slog.Int("status", status),
					slog.Int("bytes", rw.bytes),
					slog.Duration("duration", time.Since(start)),
				}
				if aborted {
					attrs = append(attrs, slog.Bool("aborted", true))
				}
				log.LogAttrs(r.Context(), level, "request", attrs...)
			}()
			next.ServeHTTP(rw, r)
			aborted = false
		})
	}
}

type recorder struct {
	http.ResponseWriter
	status, bytes int
}

func (rw *recorder) WriteHeader(code int) {
	if rw.status == 0 {
		rw.status = code
	}
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *recorder) Write(b []byte) (int, error) {
	if rw.status == 0 {
		rw.status = http.StatusOK
	}
	n, err := rw.ResponseWriter.Write(b)
	rw.bytes += n
	return n, err
}

func (rw *recorder) Unwrap() http.ResponseWriter { return rw.ResponseWriter }
