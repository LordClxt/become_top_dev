// Package comptoir est l'API de commandes de Comptoir.
package comptoir

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

const maxBody = 4 << 10

// App est l'application HTTP de Comptoir.
type App struct {
	store    *Store
	log      *slog.Logger
	mux      *http.ServeMux
	draining atomic.Bool
}

// New construit l'application.
func New(store *Store, log *slog.Logger) *App {
	a := &App{store: store, log: log, mux: http.NewServeMux()}
	a.mux.HandleFunc("GET /up", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") })
	a.mux.HandleFunc("GET /readyz", a.ready)
	a.mux.HandleFunc("POST /orders", a.create)
	a.mux.HandleFunc("GET /orders/{id}", a.show)
	return a
}

// ServeHTTP fait passer chaque requête par le journal d'accès, puis le routeur.
func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	mw := &measuredWriter{ResponseWriter: w}
	a.mux.ServeHTTP(mw, r)
	if mw.status == 0 {
		mw.status = http.StatusOK
	}
	route := r.Pattern
	if route == "" {
		route = "unmatched"
	}
	a.log.LogAttrs(r.Context(), slog.LevelInfo, "request",
		slog.String("method", r.Method),
		slog.String("route", route),
		slog.Int("status", mw.status),
		slog.Int("bytes", mw.bytes),
		slog.Duration("duration", time.Since(start)),
	)
}

func (a *App) ready(w http.ResponseWriter, r *http.Request) {
	if a.draining.Load() {
		http.Error(w, "draining", http.StatusServiceUnavailable)
		return
	}
	io.WriteString(w, "ready")
}

func (a *App) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Item string `json:"item"`
		Qty  int    `json:"qty"`
	}
	if status, msg := decode(w, r, &in); status != 0 {
		http.Error(w, msg, status)
		return
	}
	if strings.TrimSpace(in.Item) == "" || in.Qty <= 0 {
		http.Error(w, "item is required and qty must be positive", http.StatusUnprocessableEntity)
		return
	}
	o := a.store.Add(Order{Item: in.Item, Qty: in.Qty})
	w.Header().Set("Location", fmt.Sprintf("/orders/%d", o.ID))
	writeJSON(w, http.StatusCreated, o)
}

func (a *App) show(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	o, ok := a.store.Get(id)
	if !ok {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(append(body, '\n'))
}

// decode lit un corps JSON strict. Il renvoie un statut non nul et un
// message sûr en cas d'erreur.
func decode(w http.ResponseWriter, r *http.Request, dst any) (int, string) {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		return http.StatusUnsupportedMediaType, "Content-Type must be application/json"
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(dst)
	if err == nil {
		if err = dec.Decode(&struct{}{}); errors.Is(err, io.EOF) {
			return 0, ""
		}
	}
	var mbe *http.MaxBytesError
	if errors.As(err, &mbe) {
		return http.StatusRequestEntityTooLarge, "body too large"
	}
	return http.StatusBadRequest, "malformed JSON"
}

type measuredWriter struct {
	http.ResponseWriter
	status, bytes int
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

func (m *measuredWriter) Unwrap() http.ResponseWriter { return m.ResponseWriter }

// Serve sert l'application sur ln jusqu'à l'annulation de ctx. Puis :
// /readyz répond 503 pendant drain (le répartiteur retire l'instance, les
// autres routes servent toujours), Shutdown a grace pour finir les requêtes,
// et au-delà les connexions sont fermées et Serve renvoie une erreur qui
// enveloppe context.DeadlineExceeded. Un arrêt propre renvoie nil.
func (a *App) Serve(ctx context.Context, ln net.Listener, drain, grace time.Duration) error {
	base, cancelBase := context.WithCancel(context.Background())
	defer cancelBase()
	srv := &http.Server{
		Handler:           a,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    32 << 10,
		BaseContext:       func(net.Listener) context.Context { return base },
	}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()

	select {
	case err := <-served:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	a.draining.Store(true)
	a.log.Info("draining", slog.Duration("drain", drain))
	time.Sleep(drain)

	sctx, cancel := context.WithTimeout(context.Background(), grace)
	defer cancel()
	err := srv.Shutdown(sctx)
	<-served
	if err != nil {
		cancelBase()
		srv.Close()
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	return nil
}
