package lab

import (
	"log/slog"
	"net/http"
	"time"
)

// Middleware enveloppe un handler pour ajouter un comportement avant et après lui.
type Middleware func(http.Handler) http.Handler

// Chain applique les middlewares à h ; le premier de la liste est le plus extérieur, donc le
// premier à voir la requête.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// recorder retient le statut et la taille de la réponse.
type recorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (r *recorder) WriteHeader(code int) {
	if r.status == 0 {
		r.status = code
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *recorder) Write(p []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	n, err := r.ResponseWriter.Write(p)
	r.bytes += n
	return n, err
}

// Unwrap permet à http.ResponseController d'atteindre le ResponseWriter d'origine (Flush…).
func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// RequestID donne un identifiant à chaque requête : celui de l'en-tête X-Request-ID s'il est
// présent, sinon un nouveau tiré de gen. Il est recopié dans la requête et dans la réponse.
func RequestID(gen func() string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get("X-Request-ID")
			if id == "" {
				id = gen()
				r.Header.Set("X-Request-ID", id)
			}
			w.Header().Set("X-Request-ID", id)
			next.ServeHTTP(w, r)
		})
	}
}

// AccessLog journalise une ligne par requête, après le handler : méthode, chemin, statut,
// octets écrits et durée.
func AccessLog(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &recorder{ResponseWriter: w}
			next.ServeHTTP(rec, r)
			if rec.status == 0 {
				rec.status = http.StatusOK
			}
			log.Info("request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", rec.status,
				"bytes", rec.bytes,
				"request_id", r.Header.Get("X-Request-ID"),
				"duration", time.Since(start),
			)
		})
	}
}

// Recover transforme une panique du handler en réponse 500, si rien n'a encore été écrit, et la
// journalise au niveau Error. Une panique http.ErrAbortHandler est relancée telle quelle.
func Recover(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rec := &recorder{ResponseWriter: w}
			defer func() {
				p := recover()
				if p == nil {
					return
				}
				if p == http.ErrAbortHandler {
					panic(p)
				}
				log.Error("panic", "path", r.URL.Path, "value", p)
				if rec.status == 0 {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusInternalServerError)
					w.Write([]byte(`{"error":"internal error"}` + "\n"))
				}
			}()
			next.ServeHTTP(rec, r)
		})
	}
}
