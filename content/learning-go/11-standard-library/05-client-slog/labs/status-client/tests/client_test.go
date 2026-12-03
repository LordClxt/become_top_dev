package lab

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var opened, closed atomic.Int64

// spy compte les corps de réponse ouverts et fermés.
type spy struct{ base http.RoundTripper }

type spyBody struct{ io.ReadCloser }

func (b spyBody) Close() error { closed.Add(1); return b.ReadCloser.Close() }

func (s spy) RoundTrip(r *http.Request) (*http.Response, error) {
	res, err := s.base.RoundTrip(r)
	if err == nil {
		opened.Add(1)
		res.Body = spyBody{res.Body}
	}
	return res, err
}

func server(t *testing.T) (*httptest.Server, *[]*http.Request) {
	var seen []*http.Request
	mux := http.NewServeMux()
	mux.HandleFunc("GET /jobs/{id}/status", func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r)
		switch r.PathValue("id") {
		case "j1", "a b/c":
			json.NewEncoder(w).Encode(Status{ID: r.PathValue("id"), State: "running", Progress: 0.5})
		case "boom":
			http.Error(w, strings.Repeat("x", 500), http.StatusBadGateway)
		case "slow":
			select {
			case <-time.After(2 * time.Second):
			case <-r.Context().Done():
			}
		case "garbage":
			w.Write([]byte("<html>"))
		default:
			http.NotFound(w, r)
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, &seen
}

func client(t *testing.T, base string, timeout time.Duration) (*Client, *bytes.Buffer) {
	var buf bytes.Buffer
	c := New(base, timeout, slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	if c.HTTP == nil || c.HTTP == http.DefaultClient || c.HTTP.Timeout != timeout {
		t.Fatalf("New doit créer son propre http.Client avec Timeout = %v", timeout)
	}
	c.HTTP.Transport = spy{http.DefaultTransport}
	return c, &buf
}

func TestJobStatus(t *testing.T) {
	srv, seen := server(t)
	c, logs := client(t, srv.URL, time.Second)
	s, err := c.JobStatus(context.Background(), "j1")
	if err != nil || s != (Status{ID: "j1", State: "running", Progress: 0.5}) {
		t.Fatalf("JobStatus(j1) = %+v, %v", s, err)
	}
	r := (*seen)[0]
	if r.Header.Get("Accept") != "application/json" || r.Header.Get("User-Agent") != "relay-client/1.0" {
		t.Errorf("en-têtes envoyés : Accept %q, User-Agent %q", r.Header.Get("Accept"), r.Header.Get("User-Agent"))
	}
	s, err = c.JobStatus(context.Background(), "a b/c")
	if err != nil || s.ID != "a b/c" {
		t.Fatalf("JobStatus(\"a b/c\") = %+v, %v ; l'identifiant doit être échappé dans l'URL", s, err)
	}
	var e map[string]any
	line, _, _ := strings.Cut(logs.String(), "\n")
	if err := json.Unmarshal([]byte(line), &e); err != nil {
		t.Fatalf("journal : %q", logs.String())
	}
	if e["level"] != "DEBUG" || e["msg"] != "http request" || e["method"] != "GET" || e["status"] != float64(200) || !strings.HasSuffix(e["url"].(string), "/jobs/j1/status") {
		t.Errorf("ligne de journal = %v", e)
	}
	if _, ok := e["duration"]; !ok {
		t.Error("duration absente du journal")
	}
}

func TestErrors(t *testing.T) {
	srv, _ := server(t)
	c, _ := client(t, srv.URL, time.Second)
	_, err := c.JobStatus(context.Background(), "nope")
	if !errors.Is(err, ErrNotFound) || !strings.HasPrefix(err.Error(), "job nope: ") {
		t.Errorf("404 : err = %v", err)
	}
	_, err = c.JobStatus(context.Background(), "boom")
	he, ok := errors.AsType[*HTTPError](err)
	if !ok || he.Code != 502 || len(he.Body) != 200 {
		t.Errorf("502 : err = %v ; attendu un *HTTPError avec 200 octets de corps", err)
	}
	_, err = c.JobStatus(context.Background(), "garbage")
	if err == nil || !strings.HasPrefix(err.Error(), "job garbage: decode: ") {
		t.Errorf("JSON invalide : err = %v", err)
	}
	if o, cl := opened.Load(), closed.Load(); o == 0 || o != cl {
		t.Errorf("%d corps de réponse ouverts, %d fermés : ferme toujours res.Body", o, cl)
	}
}

func TestTimeout(t *testing.T) {
	srv, _ := server(t)
	c, logs := client(t, srv.URL, 100*time.Millisecond)
	start := time.Now()
	_, err := c.JobStatus(context.Background(), "slow")
	var te interface{ Timeout() bool }
	if !errors.As(err, &te) || !te.Timeout() || !strings.HasPrefix(err.Error(), "job slow: ") {
		t.Fatalf("délai dépassé : err = %v", err)
	}
	if d := time.Since(start); d > time.Second {
		t.Fatalf("le client a attendu %v malgré un délai de 100ms", d)
	}
	if !strings.Contains(logs.String(), `"level":"WARN"`) || !strings.Contains(logs.String(), `"msg":"http request failed"`) {
		t.Errorf("un échec réseau doit être journalisé au niveau Warn : %s", logs.String())
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c2, _ := client(t, srv.URL, time.Second)
	if _, err := c2.JobStatus(ctx, "j1"); !errors.Is(err, context.Canceled) {
		t.Fatalf("contexte annulé : err = %v ; la requête doit utiliser ctx", err)
	}
}
