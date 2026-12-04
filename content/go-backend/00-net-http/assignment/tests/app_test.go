package comptoir_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"comptoir"
)

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuf) lines(t *testing.T) []map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(s.b.String()), "\n") {
		if l == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("ligne de journal illisible %q : %v", l, err)
		}
		if m["msg"] == "request" {
			out = append(out, m)
		}
	}
	return out
}

func newApp() (*comptoir.App, *syncBuf) {
	buf := &syncBuf{}
	log := slog.New(slog.NewJSONHandler(buf, nil))
	return comptoir.New(comptoir.NewStore(), log), buf
}

func do(t *testing.T, h http.Handler, method, path, ctype, body string) *http.Response {
	t.Helper()
	srv := httptest.NewServer(h)
	defer srv.Close()
	req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	resp.Body = io.NopCloser(bytes.NewReader(b))
	return resp
}

func text(r *http.Response) string {
	b, _ := io.ReadAll(r.Body)
	return string(b)
}

func TestRoutes(t *testing.T) {
	app, _ := newApp()
	const js = "application/json"
	r := do(t, app, "POST", "/orders", js, `{"item":"café","qty":2}`)
	if r.StatusCode != 201 || r.Header.Get("Location") != "/orders/1" || r.Header.Get("Content-Type") != js {
		t.Fatalf("POST /orders : %d Location=%q Content-Type=%q", r.StatusCode, r.Header.Get("Location"), r.Header.Get("Content-Type"))
	}
	if b := text(r); b != "{\"id\":1,\"item\":\"café\",\"qty\":2}\n" {
		t.Errorf("POST /orders corps = %q", b)
	}
	cases := []struct {
		method, path, ctype, body string
		status                    int
	}{
		{"GET", "/orders/1", "", "", 200},
		{"GET", "/orders/2", "", "", 404},
		{"GET", "/orders/abc", "", "", 404},
		{"DELETE", "/orders/1", "", "", 405},
		{"GET", "/up", "", "", 200},
		{"GET", "/readyz", "", "", 200},
		{"GET", "/nope", "", "", 404},
		{"POST", "/orders", "text/plain", `{"item":"thé","qty":1}`, 415},
		{"POST", "/orders", js, `{"item":"thé","qty":0}`, 422},
		{"POST", "/orders", js, `{"item":"","qty":1}`, 422},
		{"POST", "/orders", js, `{"item":"thé","qty":1,"price":3}`, 400},
		{"POST", "/orders", js, `{"item":"thé",`, 400},
		{"POST", "/orders", js, `{"item":"a","qty":1}{"item":"b","qty":1}`, 400},
		{"POST", "/orders", js, `{"item":"` + strings.Repeat("x", 5000) + `","qty":1}`, 413},
	}
	for _, c := range cases {
		r := do(t, app, c.method, c.path, c.ctype, c.body)
		if r.StatusCode != c.status {
			t.Errorf("%s %s %s : %d, want %d", c.method, c.path, c.body[:min(len(c.body), 30)], r.StatusCode, c.status)
		}
		if b := text(r); c.status >= 400 && strings.Contains(b, "json:") {
			t.Errorf("%s %s : le message brut de encoding/json part chez le client : %q", c.method, c.path, b)
		}
	}
	if r := do(t, app, "GET", "/orders/1", "", ""); text(r) != "{\"id\":1,\"item\":\"café\",\"qty\":2}\n" || r.Header.Get("Content-Type") != js {
		t.Errorf("GET /orders/1 : %q %q", text(r), r.Header.Get("Content-Type"))
	}
}

func TestAccessLog(t *testing.T) {
	app, buf := newApp()
	do(t, app, "POST", "/orders", "application/json", `{"item":"café","qty":2}`)
	do(t, app, "GET", "/orders/1", "", "")
	do(t, app, "GET", "/orders/9", "", "")
	do(t, app, "PUT", "/orders/1", "", "")
	do(t, app, "GET", "/zzz", "", "")
	want := []struct {
		method, route string
		status        float64
		bytes         float64
	}{
		{"POST", "POST /orders", 201, 32},
		{"GET", "GET /orders/{id}", 200, 32},
		{"GET", "GET /orders/{id}", 404, 19},
		{"PUT", "unmatched", 405, 19},
		{"GET", "unmatched", 404, 19},
	}
	lines := buf.lines(t)
	if len(lines) != len(want) {
		t.Fatalf("%d lignes \"request\" dans le journal, want %d : %v", len(lines), len(want), lines)
	}
	for i, w := range want {
		l := lines[i]
		if l["method"] != w.method || l["route"] != w.route || l["status"] != w.status || l["bytes"] != w.bytes {
			t.Errorf("ligne %d = method=%v route=%v status=%v bytes=%v ; want %s %s %v %v", i, l["method"], l["route"], l["status"], l["bytes"], w.method, w.route, w.status, w.bytes)
		}
		if _, ok := l["duration"]; !ok {
			t.Errorf("ligne %d sans attribut duration", i)
		}
	}
}

func TestDrainThenGracefulShutdown(t *testing.T) {
	app, _ := newApp()
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	url := "http://" + ln.Addr().String()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- app.Serve(ctx, ln, 400*time.Millisecond, 2*time.Second) }()
	time.Sleep(50 * time.Millisecond)
	c := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	get := func(p string) int {
		r, err := c.Get(url + p)
		if err != nil {
			return -1
		}
		r.Body.Close()
		return r.StatusCode
	}
	if s := get("/readyz"); s != 200 {
		t.Fatalf("/readyz avant l'arrêt = %d", s)
	}
	cancel()
	time.Sleep(100 * time.Millisecond)
	if s := get("/readyz"); s != 503 {
		t.Errorf("/readyz pendant la vidange = %d, want 503", s)
	}
	if s := get("/up"); s != 200 {
		t.Errorf("/up pendant la vidange = %d, want 200 : l'instance sert encore", s)
	}
	select {
	case err := <-done:
		t.Fatalf("Serve a rendu la main pendant la vidange : %v", err)
	default:
	}
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("arrêt propre : Serve = %v, want nil", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Serve n'a pas rendu la main")
	}
	if s := get("/up"); s != -1 {
		t.Errorf("après l'arrêt, /up = %d, want connexion refusée", s)
	}
}

func TestForcedShutdown(t *testing.T) {
	app, _ := newApp()
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- app.Serve(ctx, ln, 0, 200*time.Millisecond) }()
	// Un client qui envoie un corps qui n'en finit pas : la requête reste active.
	pr, pw := io.Pipe()
	defer pw.Close()
	go func() {
		req, _ := http.NewRequest("POST", "http://"+ln.Addr().String()+"/orders", pr)
		req.Header.Set("Content-Type", "application/json")
		http.DefaultClient.Do(req)
	}()
	pw.Write([]byte(`{"item":`))
	time.Sleep(100 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Serve = %v, want une erreur qui enveloppe context.DeadlineExceeded", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Serve attend indéfiniment la requête restante")
	}
}
