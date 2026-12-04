package web_test

import (
	"bufio"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"comptoir/web"
)

// Les tests passent par un vrai serveur : un httptest.ResponseRecorder
// montrerait des en-têtes modifiés après coup, que le réseau ne voit pas.
func serve(t *testing.T, h http.Handler) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv
}

func get(t *testing.T, url string) (*http.Response, string) {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

func TestWriteJSON(t *testing.T) {
	var gotErr error
	srv := serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			gotErr = web.WriteJSON(w, http.StatusCreated, map[string]int{"id": 7})
		case "/bad":
			gotErr = web.WriteJSON(w, http.StatusOK, map[string]float64{"x": math.Inf(1)})
		}
	}))
	resp, body := get(t, srv.URL+"/ok")
	if resp.StatusCode != 201 || body != "{\"id\":7}\n" {
		t.Errorf("/ok : %d %q, want 201 et {\"id\":7} suivi d'un saut de ligne", resp.StatusCode, body)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json (un en-tête se fixe avant WriteHeader)", ct)
	}
	if v := resp.Header.Get("X-Content-Type-Options"); v != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, want nosniff", v)
	}
	if gotErr != nil {
		t.Errorf("WriteJSON(/ok) = %v", gotErr)
	}
	resp, body = get(t, srv.URL+"/bad")
	if resp.StatusCode != 500 {
		t.Errorf("/bad : statut %d, want 500 : encode avant d'envoyer quoi que ce soit", resp.StatusCode)
	}
	if strings.Contains(body, "{") {
		t.Errorf("/bad : corps %q, ne doit pas contenir de JSON partiel", body)
	}
	if gotErr == nil {
		t.Error("/bad : WriteJSON doit renvoyer l'erreur d'encodage")
	}
}

type rec struct {
	mu     sync.Mutex
	status int
	bytes  int
	calls  int
}

func (r *rec) record(status, bytes int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.status, r.bytes = status, bytes
	r.calls++
}

func (r *rec) get() (int, int, int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.status, r.bytes, r.calls
}

func TestMeasure(t *testing.T) {
	cases := []struct {
		name          string
		h             http.HandlerFunc
		status, bytes int
	}{
		{"Write sans WriteHeader", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("hello")) }, 200, 5},
		{"rien du tout", func(w http.ResponseWriter, r *http.Request) {}, 200, 0},
		{"WriteHeader puis deux Write", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(404)
			w.Write([]byte("not "))
			w.Write([]byte("found"))
		}, 404, 9},
		{"deux WriteHeader", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(201)
			w.WriteHeader(500)
		}, 201, 0},
		{"Write puis WriteHeader", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("ok"))
			w.WriteHeader(500)
		}, 200, 2},
		{"http.Error", func(w http.ResponseWriter, r *http.Request) { http.Error(w, "nope", 403) }, 403, 5},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var r rec
			srv := serve(t, web.Measure(c.h, r.record))
			resp, _ := get(t, srv.URL)
			status, bytes, calls := r.get()
			if calls != 1 {
				t.Fatalf("record appelé %d fois, want 1", calls)
			}
			if status != c.status || status != resp.StatusCode || bytes != c.bytes {
				t.Errorf("record(%d, %d), réponse réelle %d ; want record(%d, %d)", status, bytes, resp.StatusCode, c.status, c.bytes)
			}
		})
	}
}

func TestMeasureKeepsFlush(t *testing.T) {
	var r rec
	srv := serve(t, web.Measure(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		rc := http.NewResponseController(w)
		w.Write([]byte("first\n"))
		if err := rc.Flush(); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		time.Sleep(300 * time.Millisecond)
		w.Write([]byte("second\n"))
	}), r.record))
	start := time.Now()
	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	line, err := bufio.NewReader(resp.Body).ReadString('\n')
	if err != nil || line != "first\n" {
		t.Fatalf("première ligne = %q, %v", line, err)
	}
	if d := time.Since(start); d > 250*time.Millisecond {
		t.Errorf("la première ligne est arrivée après %v : Flush n'a pas traversé l'enveloppe (ajoute Unwrap)", d)
	}
}
