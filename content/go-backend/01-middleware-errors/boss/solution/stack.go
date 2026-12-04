// Package observe est une pile d'observation pour net/http : identifiant
// de requête, journal d'accès, récupération des paniques, handlers qui
// renvoient une erreur, et travail en arrière-plan protégé.
package observe

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"
)

// Config règle la pile.
type Config struct {
	Logger         *slog.Logger
	TrustRequestID bool // reprendre un X-Request-Id entrant valide
}

// Stack est une pile d'observation.
type Stack struct {
	log   *slog.Logger
	trust bool
}

// HandlerFunc est un handler qui peut échouer.
type HandlerFunc func(http.ResponseWriter, *http.Request) error

// Error choisit un statut ; Msg est public, Err privé.
type Error struct {
	Status int
	Msg    string
	Err    error
}

func (e *Error) Error() string {
	if e.Err == nil {
		return e.Msg
	}
	return e.Msg + ": " + e.Err.Error()
}
func (e *Error) Unwrap() error   { return e.Err }
func (e *Error) StatusCode() int { return e.Status }

// New crée une pile.
func New(cfg Config) *Stack {
	l := cfg.Logger
	if l == nil {
		l = slog.Default()
	}
	return &Stack{log: slog.New(ctxHandler{l.Handler()}), trust: cfg.TrustRequestID}
}

// Logger renvoie le journal de la pile, qui ajoute request_id.
func (s *Stack) Logger() *slog.Logger { return s.log }

type ridKey struct{}

// RequestID renvoie l'identifiant de requête porté par ctx, ou "".
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(ridKey{}).(string)
	return id
}

type ctxHandler struct{ slog.Handler }

func (h ctxHandler) Handle(ctx context.Context, rec slog.Record) error {
	if id := RequestID(ctx); id != "" {
		rec = rec.Clone()
		rec.AddAttrs(slog.String("request_id", id))
	}
	return h.Handler.Handle(ctx, rec)
}
func (h ctxHandler) WithAttrs(a []slog.Attr) slog.Handler { return ctxHandler{h.Handler.WithAttrs(a)} }
func (h ctxHandler) WithGroup(n string) slog.Handler      { return ctxHandler{h.Handler.WithGroup(n)} }

func validID(id string) bool {
	if len(id) == 0 || len(id) > 64 {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.') {
			return false
		}
	}
	return true
}

type problem struct {
	Type      string `json:"type"`
	Title     string `json:"title"`
	Status    int    `json:"status"`
	Detail    string `json:"detail,omitempty"`
	Instance  string `json:"instance"`
	RequestID string `json:"request_id,omitempty"`
}

func writeProblem(w http.ResponseWriter, r *http.Request, status int, detail string) {
	p := problem{Type: "about:blank", Title: http.StatusText(status), Status: status,
		Instance: r.URL.Path, RequestID: RequestID(r.Context())}
	if status < 500 {
		p.Detail = detail
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(p)
}

// Wrap enveloppe h : identifiant de requête, puis journal d'accès, puis
// récupération des paniques.
func (s *Stack) Wrap(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := ""
		if s.trust {
			if in := r.Header.Get("X-Request-Id"); validID(in) {
				id = in
			}
		}
		if id == "" {
			var b [16]byte
			rand.Read(b[:])
			id = hex.EncodeToString(b[:])
		}
		w.Header().Set("X-Request-Id", id)
		r = r.WithContext(context.WithValue(r.Context(), ridKey{}, id))
		s.access(s.recover(h)).ServeHTTP(w, r)
	})
}

func (s *Stack) access(next http.Handler) http.Handler {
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
			attrs := []slog.Attr{slog.String("method", r.Method), slog.String("route", route),
				slog.Int("status", status), slog.Int("bytes", rw.bytes), slog.Duration("duration", time.Since(start))}
			if aborted {
				attrs = append(attrs, slog.Bool("aborted", true))
			}
			s.log.LogAttrs(r.Context(), level, "request", attrs...)
		}()
		next.ServeHTTP(rw, r)
		aborted = false
	})
}

func (s *Stack) recover(next http.Handler) http.Handler {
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
			s.log.ErrorContext(r.Context(), "panic", "panic", v, "method", r.Method, "path", r.URL.Path, "stack", string(debug.Stack()))
			if rw.status != 0 {
				panic(http.ErrAbortHandler)
			}
			h := w.Header()
			clear(h)
			for k, vs := range before {
				h[k] = vs
			}
			writeProblem(rw, r, http.StatusInternalServerError, "")
		}()
		next.ServeHTTP(rw, r)
	})
}

type statusError interface {
	error
	StatusCode() int
}

// Handle adapte un handler qui peut échouer.
func (s *Stack) Handle(h HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rw := &recorder{ResponseWriter: w}
		err := h(rw, r)
		if err == nil {
			return
		}
		if rw.status != 0 {
			s.log.ErrorContext(r.Context(), "error after response started", "method", r.Method, "path", r.URL.Path, "error", err.Error())
			return
		}
		status, detail := http.StatusInternalServerError, ""
		if se, ok := errors.AsType[statusError](err); ok {
			status, detail = se.StatusCode(), se.Error()
			if e, ok := se.(*Error); ok {
				detail = e.Msg
			}
		} else if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			status, detail = http.StatusRequestEntityTooLarge, "request body too large"
		}
		if status >= 500 {
			s.log.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "status", status, "error", err.Error())
		}
		writeProblem(w, r, status, detail)
	})
}

// Go lance f dans une goroutine protégée. f reçoit un contexte qui garde
// les valeurs de ctx (dont l'identifiant de requête) mais pas son
// annulation. Une panique de f est journalisée (« panic in background
// task », avec task et stack) sans arrêter le processus. Go renvoie un
// canal fermé quand f a terminé.
func (s *Stack) Go(ctx context.Context, task string, f func(context.Context)) <-chan struct{} {
	done := make(chan struct{})
	bg := context.WithoutCancel(ctx)
	go func() {
		defer close(done)
		defer func() {
			if v := recover(); v != nil {
				s.log.ErrorContext(bg, "panic in background task", "task", task, "panic", v, "stack", string(debug.Stack()))
			}
		}()
		f(bg)
	}()
	return done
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
