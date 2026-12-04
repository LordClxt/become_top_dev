package atelier_test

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

	"atelier"
)

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }
func (s *syncBuf) String() string              { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

type harness struct {
	t      *testing.T
	app    *atelier.App
	logs   *syncBuf
	server *syncBuf
	url    string
}

func newHarness(t *testing.T, mws ...atelier.Middleware) *harness {
	t.Helper()
	h := &harness{t: t, app: atelier.New(mws...), logs: &syncBuf{}, server: &syncBuf{}}
	h.app.SetLogger(slog.New(slog.NewJSONHandler(h.logs, nil)))
	return h
}

func (h *harness) start() {
	h.t.Helper()
	if err := h.app.Err(); err != nil {
		h.t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(h.app)
	srv.Config.ErrorLog = log.New(h.server, "", 0)
	srv.Start()
	h.t.Cleanup(srv.Close)
	h.url = srv.URL
}

type reply struct {
	status int
	header http.Header
	body   string
	err    error
}

var client = &http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 5 * time.Second}

func (h *harness) do(method, path string, hdr ...string) reply {
	h.t.Helper()
	req, _ := http.NewRequest(method, h.url+path, nil)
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

func (h *harness) lines(msg string) []map[string]any {
	h.t.Helper()
	time.Sleep(30 * time.Millisecond)
	var out []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(h.logs.String()), "\n") {
		if l == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			h.t.Fatalf("journal illisible %q : %v", l, err)
		}
		if m["msg"] == msg {
			out = append(out, m)
		}
	}
	return out
}

func problemOf(t *testing.T, r reply) atelier.Problem {
	t.Helper()
	if r.err != nil {
		t.Fatalf("requête : %v", r.err)
	}
	if ct := r.header.Get("Content-Type"); ct != "application/problem+json" {
		t.Fatalf("Content-Type %q, want application/problem+json (statut %d, corps %q)", ct, r.status, r.body)
	}
	var p atelier.Problem
	if err := json.Unmarshal([]byte(r.body), &p); err != nil {
		t.Fatalf("problem+json %q : %v", r.body, err)
	}
	if p.Status != r.status {
		t.Errorf("status %d dans le corps, %d dans la réponse", p.Status, r.status)
	}
	return p
}

// --- Jalon 1 ---

func TestM1ErrorsBecomeProblems(t *testing.T) {
	h := newHarness(t)
	h.app.Get("/ok", func(w http.ResponseWriter, r *http.Request) error {
		_, err := io.WriteString(w, "fine")
		return err
	})
	h.app.Get("/orders/{id}", func(w http.ResponseWriter, r *http.Request) error {
		err := &atelier.Error{Status: 404, Msg: "order " + r.PathValue("id") + " not found", Err: errors.New("sql: no rows in result set")}
		return fmt.Errorf("show order for tenant acme: %w", err)
	})
	h.app.Get("/declined", func(w http.ResponseWriter, r *http.Request) error {
		return fmt.Errorf("checkout: %w", declined{})
	})
	h.app.Get("/db", func(w http.ResponseWriter, r *http.Request) error {
		return fmt.Errorf("load: %w", errors.New(`pq: password authentication failed for user "atelier"`))
	})
	h.app.Post("/upload", func(w http.ResponseWriter, r *http.Request) error {
		_, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4))
		return err
	})
	h.start()

	if r := h.do("GET", "/ok"); r.status != 200 || r.body != "fine" {
		t.Errorf("/ok : %d %q", r.status, r.body)
	}
	p := problemOf(t, h.do("GET", "/orders/7"))
	if p.Type != "about:blank" || p.Title != "Not Found" || p.Status != 404 || p.Detail != "order 7 not found" || p.Instance != "/orders/7" {
		t.Errorf("/orders/7 : %+v", p)
	}
	if p := problemOf(t, h.do("GET", "/declined")); p.Status != 402 || p.Detail != "card declined" {
		t.Errorf("/declined (erreur avec StatusCode, enveloppée) : %+v", p)
	}
	r := h.do("GET", "/db")
	if p := problemOf(t, r); p.Status != 500 || p.Detail != "" || p.Title != "Internal Server Error" || strings.Contains(r.body, "pq") {
		t.Errorf("/db : %+v %q", p, r.body)
	}
	req, _ := http.NewRequest("POST", h.url+"/upload", strings.NewReader("too long"))
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 413 || !strings.Contains(string(b), `"detail":"request body too large"`) {
		t.Errorf("/upload : %d %s", resp.StatusCode, b)
	}
	ls := h.lines("request failed")
	if len(ls) != 1 || ls[0]["level"] != "ERROR" || !strings.Contains(fmt.Sprint(ls[0]["error"]), "pq: password") || ls[0]["status"] != 500.0 || ls[0]["path"] != "/db" {
		t.Errorf("journal des 5xx : %v", ls)
	}
	for _, m := range []string{"pq", "acme", "sql:"} {
		for _, path := range []string{"/orders/7", "/db"} {
			if strings.Contains(h.do("GET", path).body, m) {
				t.Errorf("%s : %q fuit chez le client", path, m)
			}
		}
	}
}

type declined struct{}

func (declined) Error() string   { return "card declined" }
func (declined) StatusCode() int { return http.StatusPaymentRequired }

func TestM1GroupMiddlewareSeesErrorStatus(t *testing.T) {
	h := newHarness(t)
	var mu sync.Mutex
	var seen []int
	spy := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sw := &statusSpy{ResponseWriter: w}
			next.ServeHTTP(sw, r)
			mu.Lock()
			seen = append(seen, sw.status)
			mu.Unlock()
		})
	}
	api := h.app.Group("/api", spy)
	api.Get("/missing", func(w http.ResponseWriter, r *http.Request) error {
		return &atelier.Error{Status: 404, Msg: "missing"}
	})
	api.Get("/stream", func(w http.ResponseWriter, r *http.Request) error {
		rc := http.NewResponseController(w)
		for i := range 2 {
			fmt.Fprintf(w, "data: %d\n\n", i)
			if err := rc.Flush(); err != nil {
				return err
			}
		}
		return errors.New("stream source closed")
	})
	h.start()
	h.do("GET", "/api/missing")
	r := h.do("GET", "/api/stream")
	mu.Lock()
	defer mu.Unlock()
	if len(seen) != 2 || seen[0] != 404 {
		t.Errorf("statuts vus par le middleware du groupe : %v ; il doit envelopper l'adaptateur et voir le 404", seen)
	}
	if r.status != 200 || r.body != "data: 0\n\ndata: 1\n\n" {
		t.Errorf("flux : %d %q ; Flush doit traverser l'adaptateur, et rien ne s'ajoute après une erreur tardive", r.status, r.body)
	}
	if ls := h.lines("error after response started"); len(ls) != 1 || !strings.Contains(fmt.Sprint(ls[0]["error"]), "stream source closed") {
		t.Errorf("erreur après le début de la réponse : %v", ls)
	}
	if s := h.server.String(); strings.Contains(s, "superfluous") {
		t.Errorf("journal du serveur : %q", s)
	}
}

type statusSpy struct {
	http.ResponseWriter
	status int
}

func (s *statusSpy) WriteHeader(c int) {
	if s.status == 0 {
		s.status = c
	}
	s.ResponseWriter.WriteHeader(c)
}
func (s *statusSpy) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = 200
	}
	return s.ResponseWriter.Write(b)
}
func (s *statusSpy) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func TestM1CustomRenderer(t *testing.T) {
	h := newHarness(t)
	var got []atelier.Problem
	var mu sync.Mutex
	h.app.RenderErrors(func(w http.ResponseWriter, r *http.Request, p atelier.Problem) {
		mu.Lock()
		got = append(got, p)
		mu.Unlock()
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(p.Status)
		fmt.Fprintf(w, "%d %s", p.Status, p.Title)
	})
	h.app.Get("/gone", func(w http.ResponseWriter, r *http.Request) error {
		return &atelier.Error{Status: 410, Msg: "this page moved away"}
	})
	h.app.Get("/boom", func(w http.ResponseWriter, r *http.Request) error {
		return errors.New("disk full at /var/lib/atelier")
	})
	h.start()
	if r := h.do("GET", "/gone"); r.status != 410 || r.body != "410 Gone" {
		t.Errorf("/gone : %d %q", r.status, r.body)
	}
	if r := h.do("GET", "/boom"); r.status != 500 || r.body != "500 Internal Server Error" {
		t.Errorf("/boom : %d %q", r.status, r.body)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 2 || got[0].Detail != "this page moved away" || got[0].Instance != "/gone" || got[1].Detail != "" {
		t.Errorf("Problem reçus par le renderer : %+v ; un 5xx n'a pas de detail", got)
	}
}

// --- Jalon 2 ---

var hexID = regexp.MustCompile(`^[0-9a-f]{32}$`)

func TestM2RequestIDs(t *testing.T) {
	h := newHarness(t)
	h.app.Get("/me", func(w http.ResponseWriter, r *http.Request) error {
		_, err := io.WriteString(w, atelier.RequestID(r.Context()))
		return err
	})
	h.app.Get("/fail", func(w http.ResponseWriter, r *http.Request) error {
		return &atelier.Error{Status: 409, Msg: "conflict"}
	})
	h.start()

	r := h.do("GET", "/me")
	id := r.header.Get("X-Request-Id")
	if !hexID.MatchString(id) || r.body != id {
		t.Errorf("identifiant créé : en-tête %q, contexte %q ; want 32 caractères hexadécimaux, les mêmes", id, r.body)
	}
	if r2 := h.do("GET", "/me"); r2.header.Get("X-Request-Id") == id {
		t.Error("deux requêtes ont le même identifiant")
	}
	if r := h.do("GET", "/me", "X-Request-Id", "lb-7f3a.9_X"); r.header.Get("X-Request-Id") != "lb-7f3a.9_X" || r.body != "lb-7f3a.9_X" {
		t.Errorf("identifiant reçu valide non repris : %q %q", r.header.Get("X-Request-Id"), r.body)
	}
	for _, bad := range []string{"a b", strings.Repeat("x", 65), "<script>"} {
		if r := h.do("GET", "/me", "X-Request-Id", bad); !hexID.MatchString(r.header.Get("X-Request-Id")) {
			t.Errorf("identifiant reçu %q : %q ; un identifiant invalide est remplacé", bad, r.header.Get("X-Request-Id"))
		}
	}
	r = h.do("GET", "/fail")
	if p := problemOf(t, r); p.RequestID == "" || p.RequestID != r.header.Get("X-Request-Id") {
		t.Errorf("request_id du problème %q, en-tête %q", p.RequestID, r.header.Get("X-Request-Id"))
	}
	if r := h.do("GET", "/nope"); !hexID.MatchString(r.header.Get("X-Request-Id")) {
		t.Error("un 404 du routeur doit aussi avoir un identifiant")
	}
}

func TestM2LoggerAddsRequestID(t *testing.T) {
	h := newHarness(t)
	h.app.Get("/work", func(w http.ResponseWriter, r *http.Request) error {
		l := h.app.Logger()
		l.InfoContext(r.Context(), "with ctx")
		l.With("tenant", "acme").WithGroup("job").InfoContext(r.Context(), "derived", "n", 1)
		l.Info("without ctx")
		return nil
	})
	h.start()
	id := h.do("GET", "/work").header.Get("X-Request-Id")
	if l := h.lines("with ctx"); len(l) != 1 || l[0]["request_id"] != id {
		t.Errorf("InfoContext : %v ; want request_id %q", l, id)
	}
	l := h.lines("derived")
	if len(l) != 1 || l[0]["tenant"] != "acme" {
		t.Fatalf("logger dérivé : %v", l)
	}
	job, _ := l[0]["job"].(map[string]any)
	if job == nil || job["n"] != 1.0 || (l[0]["request_id"] != id && job["request_id"] != id) {
		t.Errorf("logger dérivé (With, WithGroup) : %v ; request_id doit rester", l[0])
	}
	if l := h.lines("without ctx"); len(l) != 1 || l[0]["request_id"] != nil {
		t.Errorf("Info sans contexte : %v", l)
	}

}

// --- Jalon 3 ---

func TestM3Panics(t *testing.T) {
	h := newHarness(t)
	h.app.Get("/early", func(w http.ResponseWriter, r *http.Request) error {
		w.Header().Set("Set-Cookie", "session=abc")
		var m map[string]int
		m["x"]++
		return nil
	})
	h.app.Get("/late", func(w http.ResponseWriter, r *http.Request) error {
		io.WriteString(w, "id,item\n")
		http.NewResponseController(w).Flush()
		panic("export broke")
	})
	h.app.Get("/abort", func(w http.ResponseWriter, r *http.Request) error {
		panic(http.ErrAbortHandler)
	})
	h.start()

	r := h.do("GET", "/early")
	p := problemOf(t, r)
	if r.status != 500 || p.RequestID != r.header.Get("X-Request-Id") || p.RequestID == "" || r.header.Get("Set-Cookie") != "" {
		t.Errorf("panique avant écriture : %d %+v Set-Cookie=%q", r.status, p, r.header.Get("Set-Cookie"))
	}
	ps := h.lines("panic")
	if len(ps) != 1 || ps[0]["level"] != "ERROR" || ps[0]["request_id"] != p.RequestID || !strings.Contains(fmt.Sprint(ps[0]["stack"]), "goroutine") {
		t.Errorf("ligne panic : %v", ps)
	}
	if r := h.do("GET", "/late"); r.err == nil {
		t.Errorf("panique après écriture : réponse complète %q ; la connexion doit être coupée", r.body)
	}
	if r := h.do("GET", "/abort"); r.err == nil {
		t.Error("ErrAbortHandler doit couper la connexion")
	}
	if n := len(h.lines("panic")); n != 2 {
		t.Errorf("%d lignes panic, want 2 (early, late ; pas abort)", n)
	}
	if s := h.server.String(); s != "" {
		t.Errorf("journal du serveur : %q", s)
	}
}

func TestM3AccessLog(t *testing.T) {
	retag := func(next http.Handler) http.Handler { // copie la requête, comme beaucoup de middlewares
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), struct{}{}, 1)))
		})
	}
	auth := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") == "" && strings.HasPrefix(r.URL.Path, "/admin") {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
	h := newHarness(t, retag, auth)
	h.app.Get("/orders/{id}", func(w http.ResponseWriter, r *http.Request) error {
		_, err := io.WriteString(w, "order")
		return err
	})
	h.app.Group("/api").Get("/panic", func(w http.ResponseWriter, r *http.Request) error { panic("bug") })
	h.app.Get("/admin/stats", func(w http.ResponseWriter, r *http.Request) error { return nil })
	h.start()

	var ids []string
	for _, c := range [][2]string{{"GET", "/orders/7"}, {"GET", "/api/panic"}, {"GET", "/nope"}, {"POST", "/orders/7"}, {"GET", "/admin/stats"}} {
		ids = append(ids, h.do(c[0], c[1]).header.Get("X-Request-Id"))
	}
	want := []struct {
		route  string
		status float64
		level  string
		bytes  float64
	}{
		{"GET /orders/{id}", 200, "INFO", 5},
		{"GET /api/panic", 500, "ERROR", -1},
		{"unmatched", 404, "INFO", 19},
		{"unmatched", 405, "INFO", 19},
		{"unmatched", 401, "INFO", 13},
	}
	ls := h.lines("request")
	if len(ls) != len(want) {
		t.Fatalf("%d lignes d'accès, want %d : %s", len(ls), len(want), h.logs.String())
	}
	for i, l := range ls {
		w := want[i]
		if l["route"] != w.route || l["status"] != w.status || l["level"] != w.level || l["request_id"] != ids[i] || l["duration"] == nil || l["aborted"] != nil {
			t.Errorf("ligne %d : %v\n want route %q status %v level %s request_id %q", i, l, w.route, w.status, w.level, ids[i])
		}
		if w.bytes >= 0 && l["bytes"] != w.bytes {
			t.Errorf("ligne %d : bytes %v, want %v", i, l["bytes"], w.bytes)
		}
	}
}

func TestM3UpStaysOutside(t *testing.T) {
	h := newHarness(t)
	h.start()
	r := h.do("GET", "/up")
	if r.status != 200 || r.body != "ok" || r.header.Get("X-Request-Id") != "" {
		t.Errorf("/up : %d %q X-Request-Id=%q ; la sonde passe avant la pile", r.status, r.body, r.header.Get("X-Request-Id"))
	}
	if n := len(h.lines("request")); n != 0 {
		t.Errorf("/up a produit %d lignes d'accès", n)
	}

}
