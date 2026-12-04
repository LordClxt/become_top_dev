package atelier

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

// HandlerFunc est un handler Atelier : il renvoie une erreur au lieu de
// l'écrire.
type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

// Error est une erreur qui choisit son statut. Msg est public, Err privé.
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

// Problem est la réponse d'erreur (RFC 9457) d'Atelier.
type Problem struct {
	Type      string `json:"type"`
	Title     string `json:"title"`
	Status    int    `json:"status"`
	Detail    string `json:"detail,omitempty"`
	Instance  string `json:"instance"`
	RequestID string `json:"request_id,omitempty"`
}

// Renderer écrit une réponse d'erreur. Il ne reçoit que le Problem, déjà
// débarrassé de tout ce qui est interne.
type Renderer func(w http.ResponseWriter, r *http.Request, p Problem)

type webState struct {
	log    *slog.Logger
	render Renderer
}

// SetLogger choisit le journal de l'application. Les messages écrits avec
// un contexte de requête reçoivent l'attribut request_id.
func (a *App) SetLogger(l *slog.Logger) {
	a.web.log = slog.New(&ridHandler{inner: l.Handler()})
}

// Logger renvoie le journal de l'application (slog.Default, avec
// request_id, si SetLogger n'a pas été appelé).
func (a *App) Logger() *slog.Logger {
	if a.web.log == nil {
		return slog.New(&ridHandler{inner: slog.Default().Handler()})
	}
	return a.web.log
}

// RenderErrors remplace l'écriture des réponses d'erreur.
func (a *App) RenderErrors(f Renderer) { a.web.render = f }

func (a *App) problem(w http.ResponseWriter, r *http.Request, status int, detail string) {
	p := Problem{Type: "about:blank", Title: http.StatusText(status), Status: status,
		Instance: r.URL.Path, RequestID: RequestID(r.Context())}
	if status < 500 {
		p.Detail = detail
	}
	if a.web.render != nil {
		a.web.render(w, r, p)
		return
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(p)
}

type statusError interface {
	error
	StatusCode() int
}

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

// endpoint construit le handler d'une route : la route est notée pour le
// journal d'accès, puis les middlewares du groupe enveloppent l'adaptateur
// d'erreurs.
func (a *App) endpoint(pattern string, h HandlerFunc, mws []Middleware) http.Handler {
	inner := chain(a.adapt(h), mws)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if info, ok := r.Context().Value(infoKey{}).(*reqInfo); ok {
			info.route = pattern
		}
		inner.ServeHTTP(w, r)
	})
}

func (a *App) adapt(h HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rw := &recorder{ResponseWriter: w}
		err := h(rw, r)
		if err == nil {
			return
		}
		log := a.Logger()
		if rw.status != 0 {
			log.ErrorContext(r.Context(), "error after response started", "method", r.Method, "path", r.URL.Path, "error", err.Error())
			return
		}
		status, detail := statusOf(err)
		if status >= 500 {
			log.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "status", status, "error", err.Error())
		}
		a.problem(w, r, status, detail)
	})
}

// --- identifiant de requête ---

type ridKey struct{}

// RequestID renvoie l'identifiant de la requête dont ctx est le contexte.
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(ridKey{}).(string)
	return id
}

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

type ridHandler struct{ inner slog.Handler }

func (h *ridHandler) Enabled(ctx context.Context, l slog.Level) bool { return h.inner.Enabled(ctx, l) }
func (h *ridHandler) Handle(ctx context.Context, rec slog.Record) error {
	if id := RequestID(ctx); id != "" {
		rec = rec.Clone()
		rec.AddAttrs(slog.String("request_id", id))
	}
	return h.inner.Handle(ctx, rec)
}
func (h *ridHandler) WithAttrs(as []slog.Attr) slog.Handler {
	return &ridHandler{h.inner.WithAttrs(as)}
}
func (h *ridHandler) WithGroup(n string) slog.Handler { return &ridHandler{h.inner.WithGroup(n)} }

// --- la pile ---

type infoKey struct{}

type reqInfo struct{ route string }

// stack enveloppe les middlewares globaux et le routeur : identifiant de
// requête, puis journal d'accès, puis récupération des paniques.
func (a *App) stack(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if !validID(id) {
			var b [16]byte
			rand.Read(b[:])
			id = hex.EncodeToString(b[:])
		}
		w.Header().Set("X-Request-Id", id)
		info := &reqInfo{}
		ctx := context.WithValue(context.WithValue(r.Context(), ridKey{}, id), infoKey{}, info)
		r = r.WithContext(ctx)
		rw := &recorder{ResponseWriter: w}
		start := time.Now()
		aborted := true
		defer func() {
			status := rw.status
			if status == 0 {
				status = http.StatusOK
			}
			route := info.route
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
			a.Logger().LogAttrs(r.Context(), level, "request", attrs...)
		}()
		a.recover(h).ServeHTTP(rw, r)
		aborted = false
	})
}

func (a *App) recover(next http.Handler) http.Handler {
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
			a.Logger().ErrorContext(r.Context(), "panic", "panic", v, "method", r.Method, "path", r.URL.Path, "stack", string(debug.Stack()))
			if rw.status != 0 {
				panic(http.ErrAbortHandler)
			}
			h := w.Header()
			clear(h)
			for k, vs := range before {
				h[k] = vs
			}
			a.problem(rw, r, http.StatusInternalServerError, "")
		}()
		next.ServeHTTP(rw, r)
	})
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
