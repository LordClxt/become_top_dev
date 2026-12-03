package lab

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func tag(name string, trace *[]string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			*trace = append(*trace, name+">")
			next.ServeHTTP(w, r)
			*trace = append(*trace, "<"+name)
		})
	}
}

func TestChainOrder(t *testing.T) {
	var trace []string
	h := Chain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { trace = append(trace, "handler") }),
		tag("a", &trace), tag("b", &trace), tag("c", &trace))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if got := strings.Join(trace, " "); got != "a> b> c> handler <c <b <a" {
		t.Fatalf("ordre = %s ; attendu a> b> c> handler <c <b <a", got)
	}
}

func TestRequestID(t *testing.T) {
	n := 0
	gen := func() string { n++; return fmt.Sprintf("gen-%d", n) }
	var seen string
	h := Chain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { seen = r.Header.Get("X-Request-ID") }), RequestID(gen))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if seen != "gen-1" || rec.Header().Get("X-Request-ID") != "gen-1" {
		t.Fatalf("id généré : requête %q, réponse %q", seen, rec.Header().Get("X-Request-ID"))
	}
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Request-ID", "client-42")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if seen != "client-42" || rec.Header().Get("X-Request-ID") != "client-42" || n != 1 {
		t.Fatalf("id du client : requête %q, réponse %q, %d générés", seen, rec.Header().Get("X-Request-ID"), n)
	}
}

func logger() (*slog.Logger, *bytes.Buffer) {
	var buf bytes.Buffer
	return slog.New(slog.NewJSONHandler(&buf, nil)), &buf
}

func entries(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	dec := json.NewDecoder(buf)
	for dec.More() {
		var m map[string]any
		if err := dec.Decode(&m); err != nil {
			t.Fatal(err)
		}
		out = append(out, m)
	}
	return out
}

func TestAccessLog(t *testing.T) {
	log, buf := logger()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /jobs/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") == "404" {
			http.Error(w, "no such job", http.StatusNotFound)
			return
		}
		w.Write([]byte("job "))
		w.Write([]byte(r.PathValue("id")))
	})
	mux.HandleFunc("GET /empty", func(w http.ResponseWriter, r *http.Request) {})
	h := Chain(mux, RequestID(func() string { return "r1" }), AccessLog(log))
	for _, p := range []string{"/jobs/7", "/jobs/404", "/empty"} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", p, nil))
	}
	got := entries(t, buf)
	if len(got) != 3 {
		t.Fatalf("%d lignes de journal ; attendu 3", len(got))
	}
	want := []struct {
		path          string
		status, bytes float64
	}{{"/jobs/7", 200, 5}, {"/jobs/404", 404, 12}, {"/empty", 200, 0}}
	for i, w := range want {
		e := got[i]
		if e["msg"] != "request" || e["method"] != "GET" || e["path"] != w.path || e["status"] != w.status || e["bytes"] != w.bytes || e["request_id"] != "r1" {
			t.Errorf("ligne %d = %v ; attendu path %s, status %v, bytes %v, request_id r1", i+1, e, w.path, w.status, w.bytes)
		}
		if _, ok := e["duration"].(float64); !ok {
			t.Errorf("ligne %d : duration absente", i+1)
		}
	}
}

func TestFlushStillWorks(t *testing.T) {
	log, _ := logger()
	var flushErr error
	h := Chain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("part 1\n"))
		flushErr = http.NewResponseController(w).Flush()
	}), AccessLog(log), Recover(log))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if errors.Is(flushErr, http.ErrNotSupported) || flushErr != nil {
		t.Fatalf("Flush à travers les middlewares : %v ; ton enveloppe de ResponseWriter doit avoir Unwrap", flushErr)
	}
}

func TestRecover(t *testing.T) {
	log, buf := logger()
	mux := http.NewServeMux()
	mux.HandleFunc("/boom", func(w http.ResponseWriter, r *http.Request) {
		var m map[string]int
		m["x"] = 1
	})
	mux.HandleFunc("/late", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("partial"))
		panic("after write")
	})
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	h := Chain(mux, Recover(log))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/boom", nil))
	if rec.Code != 500 || rec.Header().Get("Content-Type") != "application/json" || strings.TrimSpace(rec.Body.String()) != `{"error":"internal error"}` {
		t.Fatalf("/boom = %d %q %q", rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/late", nil))
	if rec.Code != 200 || rec.Body.String() != "partial" {
		t.Fatalf("/late = %d %q ; une réponse déjà commencée ne peut plus devenir un 500", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/ok", nil))
	if rec.Code != 200 || rec.Body.String() != "ok" {
		t.Fatalf("/ok = %d %q", rec.Code, rec.Body.String())
	}
	got := entries(t, buf)
	if len(got) != 2 || got[0]["level"] != "ERROR" || got[0]["path"] != "/boom" || !strings.Contains(fmt.Sprint(got[0]["value"]), "nil map") {
		t.Fatalf("journal = %v ; attendu deux lignes ERROR, la première pour /boom avec la valeur de la panique", got)
	}
	func() {
		defer func() {
			if p := recover(); p != http.ErrAbortHandler {
				t.Fatalf("http.ErrAbortHandler doit être relancée, obtenu %v", p)
			}
		}()
		Chain(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }), Recover(log)).
			ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	}()
}
