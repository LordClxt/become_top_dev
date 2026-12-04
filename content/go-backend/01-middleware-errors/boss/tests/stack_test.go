package observe_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"observe"
)

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }
func (s *syncBuf) String() string              { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

type env struct {
	t      *testing.T
	stack  *observe.Stack
	mux    *http.ServeMux
	logs   *syncBuf
	server *syncBuf
	url    string
}

func newEnv(t *testing.T, trust bool) *env {
	logs := &syncBuf{}
	return &env{t: t, logs: logs, server: &syncBuf{}, mux: http.NewServeMux(),
		stack: observe.New(observe.Config{Logger: slog.New(slog.NewJSONHandler(logs, nil)), TrustRequestID: trust})}
}

func (e *env) start() {
	srv := httptest.NewUnstartedServer(e.stack.Wrap(e.mux))
	srv.Config.ErrorLog = log.New(e.server, "", 0)
	srv.Start()
	e.t.Cleanup(srv.Close)
	e.url = srv.URL
}

type reply struct {
	status int
	header http.Header
	body   string
	err    error
}

var client = &http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 5 * time.Second}

func (e *env) do(method, path string, body io.Reader, hdr ...string) reply {
	e.t.Helper()
	req, _ := http.NewRequest(method, e.url+path, body)
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	resp, err := client.Do(req)
	if err != nil {
		return reply{err: err}
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return reply{resp.StatusCode, resp.Header, string(b), err}
}

func (e *env) lines(msg string) []map[string]any {
	e.t.Helper()
	time.Sleep(30 * time.Millisecond)
	var out []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(e.logs.String()), "\n") {
		if l == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			e.t.Fatalf("journal illisible %q : %v", l, err)
		}
		if m["msg"] == msg {
			out = append(out, m)
		}
	}
	return out
}

type problem struct {
	Type, Title, Detail, Instance string
	Status                        int
	RequestID                     string `json:"request_id"`
}

func problemOf(t *testing.T, r reply) problem {
	t.Helper()
	if r.err != nil {
		t.Fatalf("requête : %v", r.err)
	}
	if ct := r.header.Get("Content-Type"); ct != "application/problem+json" {
		t.Fatalf("Content-Type %q (statut %d, corps %q), want application/problem+json", ct, r.status, r.body)
	}
	var p problem
	dec := json.NewDecoder(strings.NewReader(r.body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		t.Fatalf("problème %q : %v", r.body, err)
	}
	if p.Status != r.status || p.Type != "about:blank" || p.Title != http.StatusText(r.status) || p.RequestID == "" || p.RequestID != r.header.Get("X-Request-Id") {
		t.Errorf("problème %+v pour un statut %d, X-Request-Id %q", p, r.status, r.header.Get("X-Request-Id"))
	}
	return p
}

var hexID = regexp.MustCompile(`^[0-9a-f]{32}$`)

func TestRequestID(t *testing.T) {
	for _, trust := range []bool{false, true} {
		t.Run(fmt.Sprint("trust=", trust), func(t *testing.T) {
			e := newEnv(t, trust)
			e.mux.HandleFunc("GET /me", func(w http.ResponseWriter, r *http.Request) {
				l := e.stack.Logger()
				l.InfoContext(r.Context(), "hello")
				l.With("k", "v").WithGroup("g").InfoContext(r.Context(), "derived", "n", 1)
				l.Info("no ctx")
				io.WriteString(w, observe.RequestID(r.Context()))
			})
			e.start()
			r := e.do("GET", "/me", nil, "X-Request-Id", "lb.42_A-b")
			id := r.header.Get("X-Request-Id")
			if trust && id != "lb.42_A-b" || !trust && !hexID.MatchString(id) || r.body != id {
				t.Errorf("X-Request-Id %q, contexte %q", id, r.body)
			}
			if r := e.do("GET", "/me", nil, "X-Request-Id", "bad id"); !hexID.MatchString(r.header.Get("X-Request-Id")) {
				t.Errorf("identifiant invalide gardé : %q", r.header.Get("X-Request-Id"))
			}
			if r := e.do("GET", "/nope", nil); !hexID.MatchString(r.header.Get("X-Request-Id")) {
				t.Errorf("404 sans identifiant : %q", r.header.Get("X-Request-Id"))
			}
			h := e.lines("hello")
			d := e.lines("derived")
			n := e.lines("no ctx")
			if len(h) < 1 || h[0]["request_id"] != id {
				t.Errorf("InfoContext : %v", h)
			}
			if len(d) < 1 || !strings.Contains(fmt.Sprint(d[0]), id) || d[0]["k"] != "v" {
				t.Errorf("logger dérivé : %v", d)
			}
			if len(n) < 1 || n[0]["request_id"] != nil {
				t.Errorf("sans contexte : %v", n)
			}
		})
	}
}

type tooMany struct{}

func (tooMany) Error() string   { return "slow down" }
func (tooMany) StatusCode() int { return http.StatusTooManyRequests }

func TestHandleErrors(t *testing.T) {
	e := newEnv(t, false)
	s := e.stack
	e.mux.Handle("GET /orders/{id}", s.Handle(func(w http.ResponseWriter, r *http.Request) error {
		return fmt.Errorf("tenant acme: %w", &observe.Error{Status: 404, Msg: "order not found", Err: errors.New("sql: no rows")})
	}))
	e.mux.Handle("GET /limited", s.Handle(func(w http.ResponseWriter, r *http.Request) error {
		return fmt.Errorf("rate: %w", tooMany{})
	}))
	e.mux.Handle("POST /upload", s.Handle(func(w http.ResponseWriter, r *http.Request) error {
		_, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 3))
		return fmt.Errorf("upload: %w", err)
	}))
	e.mux.Handle("GET /db", s.Handle(func(w http.ResponseWriter, r *http.Request) error {
		return fmt.Errorf("query: %w", errors.New(`pq: password authentication failed for user "app"`))
	}))
	e.start()

	r := e.do("GET", "/orders/9", nil)
	if p := problemOf(t, r); r.status != 404 || p.Detail != "order not found" || p.Instance != "/orders/9" || strings.Contains(r.body, "acme") || strings.Contains(r.body, "sql") {
		t.Errorf("404 : %d %q", r.status, r.body)
	}
	r = e.do("GET", "/limited", nil)
	if p := problemOf(t, r); r.status != 429 || p.Detail != "slow down" {
		t.Errorf("429 : %d %q", r.status, r.body)
	}
	r = e.do("POST", "/upload", strings.NewReader("abcdef"))
	if p := problemOf(t, r); r.status != 413 || p.Detail != "request body too large" {
		t.Errorf("413 : %d %q", r.status, r.body)
	}
	r = e.do("GET", "/db", nil)
	if p := problemOf(t, r); r.status != 500 || p.Detail != "" || strings.Contains(r.body, "pq") || r.header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("500 : %d %q", r.status, r.body)
	}
	ls := e.lines("request failed")
	if len(ls) != 1 || ls[0]["path"] != "/db" || ls[0]["status"] != 500.0 || ls[0]["request_id"] != r.header.Get("X-Request-Id") || !strings.Contains(fmt.Sprint(ls[0]["error"]), "pq: password") {
		t.Errorf("« request failed » : %v ; seul le 5xx est journalisé, avec l'erreur complète et request_id", ls)
	}
}

func TestStreamingThroughTheStack(t *testing.T) {
	e := newEnv(t, false)
	e.mux.Handle("GET /events", e.stack.Handle(func(w http.ResponseWriter, r *http.Request) error {
		rc := http.NewResponseController(w)
		if err := rc.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
			return fmt.Errorf("deadline: %w", err)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for i := range 3 {
			fmt.Fprintf(w, "data: %d\n\n", i)
			if err := rc.Flush(); err != nil {
				return fmt.Errorf("flush: %w", err)
			}
		}
		return errors.New("upstream closed")
	}))
	e.start()
	resp, err := client.Get(e.url + "/events")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	first := make([]byte, len("data: 0\n\n"))
	if _, err := io.ReadFull(resp.Body, first); err != nil || string(first) != "data: 0\n\n" {
		t.Fatalf("premier événement : %q %v", first, err)
	}
	rest, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || string(rest) != "data: 1\n\ndata: 2\n\n" {
		t.Errorf("flux : %d %q ; rien après le dernier événement", resp.StatusCode, rest)
	}
	ls := e.lines("error after response started")
	if len(ls) != 1 || fmt.Sprint(ls[0]["error"]) != "upstream closed" {
		t.Errorf("erreur tardive : %v ; SetWriteDeadline et Flush doivent traverser chaque enveloppe", ls)
	}
	if s := e.server.String(); s != "" {
		t.Errorf("journal du serveur : %q", s)
	}
}

func TestPanics(t *testing.T) {
	e := newEnv(t, false)
	e.mux.HandleFunc("GET /early", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Set-Cookie", "s=1")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		var p *struct{ N int }
		_ = p.N
	})
	e.mux.HandleFunc("GET /late", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "partial")
		http.NewResponseController(w).Flush()
		panic("late")
	})
	e.mux.HandleFunc("GET /abort", func(w http.ResponseWriter, r *http.Request) { panic(http.ErrAbortHandler) })
	e.start()

	r := e.do("GET", "/early", nil)
	problemOf(t, r)
	if r.status != 500 || r.header.Get("Set-Cookie") != "" || r.header.Get("Cache-Control") != "" {
		t.Errorf("panique avant écriture : %d Set-Cookie=%q Cache-Control=%q", r.status, r.header.Get("Set-Cookie"), r.header.Get("Cache-Control"))
	}
	if r := e.do("GET", "/late", nil); r.err == nil {
		t.Errorf("panique après écriture : réponse complète %q", r.body)
	}
	if r := e.do("GET", "/abort", nil); r.err == nil {
		t.Error("ErrAbortHandler : la connexion doit être coupée")
	}
	ps := e.lines("panic")
	if len(ps) != 2 || ps[0]["request_id"] == nil || !strings.Contains(fmt.Sprint(ps[0]["stack"]), "goroutine") || !strings.Contains(fmt.Sprint(ps[0]["panic"]), "nil pointer") {
		t.Errorf("lignes panic : %v", ps)
	}
	if s := e.server.String(); s != "" {
		t.Errorf("journal du serveur : %q", s)
	}
}

func TestAccessLog(t *testing.T) {
	e := newEnv(t, false)
	e.mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "item") })
	e.mux.Handle("GET /missing/{id}", e.stack.Handle(func(w http.ResponseWriter, r *http.Request) error {
		return &observe.Error{Status: 404, Msg: "no"}
	}))
	e.mux.HandleFunc("GET /boom", func(w http.ResponseWriter, r *http.Request) { panic("boom") })
	e.mux.HandleFunc("GET /cut", func(w http.ResponseWriter, r *http.Request) { panic(http.ErrAbortHandler) })
	e.start()
	var ids []string
	for _, c := range [][2]string{{"GET", "/items/1"}, {"GET", "/missing/2"}, {"GET", "/boom"}, {"GET", "/zzz"}, {"DELETE", "/items/1"}, {"GET", "/cut"}} {
		ids = append(ids, e.do(c[0], c[1], nil).header.Get("X-Request-Id"))
	}
	want := []struct {
		route   string
		status  float64
		level   string
		aborted bool
	}{
		{"GET /items/{id}", 200, "INFO", false},
		{"GET /missing/{id}", 404, "INFO", false},
		{"GET /boom", 500, "ERROR", false},
		{"unmatched", 404, "INFO", false},
		{"unmatched", 405, "INFO", false},
		{"GET /cut", 200, "INFO", true},
	}
	ls := e.lines("request")
	if len(ls) != len(want) {
		t.Fatalf("%d lignes d'accès, want %d : %s", len(ls), len(want), e.logs.String())
	}
	for i, l := range ls {
		w := want[i]
		if l["route"] != w.route || l["status"] != w.status || l["level"] != w.level || (l["aborted"] == true) != w.aborted || l["method"] == nil || l["duration"] == nil || l["bytes"] == nil {
			t.Errorf("ligne %d : %v\n want route %q status %v level %s aborted %v", i, l, w.route, w.status, w.level, w.aborted)
		}
		if ids[i] != "" && l["request_id"] != ids[i] {
			t.Errorf("ligne %d : request_id %v, want %q", i, l["request_id"], ids[i])
		}
	}
	if ls[0]["bytes"] != 4.0 {
		t.Errorf("bytes : %v, want 4", ls[0]["bytes"])
	}
}

func TestBackgroundWork(t *testing.T) {
	e := newEnv(t, false)
	done := make(chan (<-chan struct{}), 1)
	var ctxErr error
	e.mux.HandleFunc("POST /signup", func(w http.ResponseWriter, r *http.Request) {
		done <- e.stack.Go(r.Context(), "welcome-email", func(ctx context.Context) {
			time.Sleep(100 * time.Millisecond) // la réponse est partie
			ctxErr = ctx.Err()
			e.stack.Logger().InfoContext(ctx, "sending email")
			var m map[string]bool
			m["sent"] = true
		})
		w.WriteHeader(http.StatusAccepted)
	})
	e.mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "pong") })
	e.start()
	r := e.do("POST", "/signup", nil)
	if r.status != 202 {
		t.Fatalf("signup : %d", r.status)
	}
	id := r.header.Get("X-Request-Id")
	select {
	case ch := <-done:
		select {
		case <-ch:
		case <-time.After(3 * time.Second):
			t.Fatal("la tâche ne s'est jamais terminée")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Go n'a pas été appelé")
	}
	if ctxErr != nil {
		t.Errorf("le contexte de la tâche est annulé (%v) : il ne doit pas suivre la fin de la requête", ctxErr)
	}
	if l := e.lines("sending email"); len(l) != 1 || l[0]["request_id"] != id {
		t.Errorf("journal de la tâche : %v ; il garde request_id", l)
	}
	ps := e.lines("panic in background task")
	if len(ps) != 1 || ps[0]["task"] != "welcome-email" || ps[0]["request_id"] != id || ps[0]["level"] != "ERROR" || !strings.Contains(fmt.Sprint(ps[0]["stack"]), "goroutine") {
		t.Errorf("panique de la tâche : %v", ps)
	}
	if r := e.do("GET", "/ping", nil); r.body != "pong" {
		t.Errorf("le serveur ne répond plus : %v", r.err)
	}
}
