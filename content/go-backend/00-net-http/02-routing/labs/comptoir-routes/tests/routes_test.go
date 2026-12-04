package api_test

import (
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"comptoir/api"
)

func call(t *testing.T, h http.Handler, method, path string) (int, string, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	res := rec.Result()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, strings.TrimSpace(string(b)), res.Header.Get("Allow")
}

func TestRoutes(t *testing.T) {
	mux := api.Routes()
	cases := []struct {
		method, path string
		status       int
		body, allow  string
	}{
		{"GET", "/", 200, "home", ""},
		{"GET", "/about", 404, "404 page not found", ""},
		{"GET", "/orders", 200, "list", ""},
		{"HEAD", "/orders", 200, "list", ""}, // GET couvre HEAD ; le recorder garde le corps, un vrai serveur ne l'envoie pas
		{"POST", "/orders", 201, "create", ""},
		{"PUT", "/orders", 405, "Method Not Allowed", "GET, HEAD, POST"},
		{"GET", "/orders/latest", 200, "latest", ""},
		{"GET", "/orders/7", 200, "show 7", ""},
		{"DELETE", "/orders/7", 200, "cancel 7", ""},
		{"PATCH", "/orders/7", 405, "Method Not Allowed", "DELETE, GET, HEAD"},
		{"DELETE", "/orders/latest", 200, "cancel latest", ""},
		{"GET", "/orders/7/", 404, "404 page not found", ""},
		{"GET", "/orders/7/lines/2", 200, "line 7/2", ""},
		{"GET", "/orders/7/lines", 404, "404 page not found", ""},
		{"POST", "/orders/7/lines/2", 405, "Method Not Allowed", "GET, HEAD"},
		{"GET", "/docs/guide/intro.md", 200, "docs guide/intro.md", ""},
		{"POST", "/docs/guide/intro.md", 405, "Method Not Allowed", "GET, HEAD"},
	}
	for _, c := range cases {
		status, body, allow := call(t, mux, c.method, c.path)
		if status != c.status || body != c.body || allow != c.allow {
			t.Errorf("%s %s = %d %q Allow=%q ; want %d %q Allow=%q", c.method, c.path, status, body, allow, c.status, c.body, c.allow)
		}
	}
}

func TestCountByPattern(t *testing.T) {
	var hits api.Hits
	h := api.Count(api.Routes(), &hits)
	reqs := []string{"GET /orders/1", "GET /orders/2", "GET /orders/3", "DELETE /orders/3", "GET /orders/latest", "GET /nope", "GET /x/y"}
	var wg sync.WaitGroup
	for _, rq := range reqs {
		m, p, _ := strings.Cut(rq, " ")
		wg.Go(func() { call(t, h, m, p) })
	}
	wg.Wait()
	want := map[string]int{
		"GET /orders/{id}":    3,
		"DELETE /orders/{id}": 1,
		"GET /orders/latest":  1,
		"unmatched":           2,
	}
	if got := hits.Snapshot(); !maps.Equal(got, want) {
		t.Errorf("compteurs = %v\nwant %v\n(étiquette = motif de la route, pas le chemin : un compteur par commande ferait exploser les métriques)", got, want)
	}
}
