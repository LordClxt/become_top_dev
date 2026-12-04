package web_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"comptoir/web"
)

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }
func (s *syncBuf) String() string              { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

type declined struct{ reason string }

func (d *declined) Error() string   { return "card declined: " + d.reason }
func (d *declined) StatusCode() int { return http.StatusPaymentRequired }

func run(t *testing.T, h web.HandlerFunc, path string) (*http.Response, string, string) {
	t.Helper()
	buf := &syncBuf{}
	log := slog.New(slog.NewJSONHandler(buf, nil))
	srv := httptest.NewServer(web.Handle(log, h))
	defer srv.Close()
	resp, err := http.Get(srv.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b), buf.String()
}

func problem(t *testing.T, resp *http.Response, body string) map[string]any {
	t.Helper()
	if ct := resp.Header.Get("Content-Type"); ct != "application/problem+json" {
		t.Errorf("Content-Type = %q, want application/problem+json", ct)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		t.Fatalf("corps %q n'est pas du JSON : %v", body, err)
	}
	return m
}

func TestSuccessUntouched(t *testing.T) {
	resp, body, logs := run(t, func(w http.ResponseWriter, r *http.Request) error {
		io.WriteString(w, "ok")
		return nil
	}, "/")
	if resp.StatusCode != 200 || body != "ok" || logs != "" {
		t.Errorf("succès : %d %q, journal %q", resp.StatusCode, body, logs)
	}
}

func TestWrappedWebError(t *testing.T) {
	resp, body, logs := run(t, func(w http.ResponseWriter, r *http.Request) error {
		err := &web.Error{Status: http.StatusNotFound, Msg: "order 7 not found", Err: errors.New("sql: no rows in result set")}
		return fmt.Errorf("loading order 7 for user 12: %w", err)
	}, "/orders/7")
	if resp.StatusCode != 404 {
		t.Fatalf("statut %d, want 404 : une erreur enveloppée par fmt.Errorf garde son statut (errors.As)", resp.StatusCode)
	}
	m := problem(t, resp, body)
	want := map[string]any{"type": "about:blank", "title": "Not Found", "status": float64(404), "detail": "order 7 not found", "instance": "/orders/7"}
	for k, v := range want {
		if m[k] != v {
			t.Errorf("%s = %v, want %v", k, m[k], v)
		}
	}
	if strings.Contains(body, "sql") || strings.Contains(body, "user 12") {
		t.Errorf("le corps révèle la cause ou le contexte interne : %s", body)
	}
	if logs != "" {
		t.Errorf("une erreur 4xx n'est pas journalisée en erreur : %s", logs)
	}
}

func TestOwnStatusCode(t *testing.T) {
	resp, body, _ := run(t, func(w http.ResponseWriter, r *http.Request) error {
		return fmt.Errorf("charging: %w", &declined{reason: "insufficient funds"})
	}, "/pay")
	m := problem(t, resp, body)
	if resp.StatusCode != 402 || m["title"] != "Payment Required" || m["detail"] != "card declined: insufficient funds" {
		t.Errorf("erreur avec StatusCode() : %d %v", resp.StatusCode, m)
	}
}

func TestInternalErrorHidden(t *testing.T) {
	resp, body, logs := run(t, func(w http.ResponseWriter, r *http.Request) error {
		return fmt.Errorf("saving order: %w", errors.New("pq: password authentication failed for user \"comptoir\""))
	}, "/orders")
	m := problem(t, resp, body)
	if resp.StatusCode != 500 || m["title"] != "Internal Server Error" || m["status"] != float64(500) {
		t.Errorf("erreur interne : %d %v", resp.StatusCode, m)
	}
	if _, ok := m["detail"]; ok || strings.Contains(body, "pq") || strings.Contains(body, "password") {
		t.Errorf("le message interne part chez le client : %s", body)
	}
	if !strings.Contains(logs, `"level":"ERROR"`) || !strings.Contains(logs, `password authentication failed`) || !strings.Contains(logs, `"status":500`) || !strings.Contains(logs, `"path":"/orders"`) {
		t.Errorf("journal = %s ; want une ligne ERROR avec l'erreur complète, status 500 et path", logs)
	}
}

func TestServerErrorWithStatus(t *testing.T) {
	resp, body, logs := run(t, func(w http.ResponseWriter, r *http.Request) error {
		return &web.Error{Status: 503, Msg: "search unavailable", Err: errors.New("dial tcp 10.0.0.9:9200: connection refused")}
	}, "/search")
	m := problem(t, resp, body)
	if resp.StatusCode != 503 || m["title"] != "Service Unavailable" || strings.Contains(body, "10.0.0.9") {
		t.Errorf("503 : %d %s", resp.StatusCode, body)
	}
	if !strings.Contains(logs, "10.0.0.9") {
		t.Errorf("la cause d'une 5xx doit être journalisée : %s", logs)
	}
}

func TestMaxBytes(t *testing.T) {
	resp, body, _ := run(t, func(w http.ResponseWriter, r *http.Request) error {
		return fmt.Errorf("decoding: %w", &http.MaxBytesError{Limit: 10})
	}, "/orders")
	m := problem(t, resp, body)
	if resp.StatusCode != 413 || m["title"] != http.StatusText(413) || m["detail"] != "request body too large" {
		t.Errorf("MaxBytesError : %d %v", resp.StatusCode, m)
	}
}

func TestErrorAfterResponseStarted(t *testing.T) {
	resp, body, logs := run(t, func(w http.ResponseWriter, r *http.Request) error {
		io.WriteString(w, "id,item\n1,café\n")
		return errors.New("rows: connection reset")
	}, "/export.csv")
	if resp.StatusCode != 200 || body != "id,item\n1,café\n" {
		t.Errorf("réponse commencée : %d %q ; rien ne doit être ajouté (pas de second statut ni de JSON collé au CSV)", resp.StatusCode, body)
	}
	if !strings.Contains(logs, "error after response started") || !strings.Contains(logs, "connection reset") {
		t.Errorf("journal = %s ; want une ligne « error after response started » avec l'erreur", logs)
	}
}

func TestFlushStillWorks(t *testing.T) {
	resp, body, _ := run(t, func(w http.ResponseWriter, r *http.Request) error {
		io.WriteString(w, "a")
		return http.NewResponseController(w).Flush()
	}, "/stream")
	if resp.StatusCode != 200 || body != "a" {
		t.Errorf("Flush à travers Handle : %d %q", resp.StatusCode, body)
	}
}
