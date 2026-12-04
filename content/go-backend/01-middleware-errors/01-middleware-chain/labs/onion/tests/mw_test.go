package mw_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"comptoir/mw"
)

func trace(name string) mw.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Add("X-Trace", name)
			next.ServeHTTP(w, r)
		})
	}
}

func get(t *testing.T, h http.Handler, auth string) *http.Response {
	t.Helper()
	srv := httptest.NewServer(h)
	defer srv.Close()
	req, _ := http.NewRequest("GET", srv.URL, nil)
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	resp.Body = io.NopCloser(strings.NewReader(string(b)))
	return resp
}

func body(r *http.Response) string { b, _ := io.ReadAll(r.Body); return string(b) }

var ok = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "commandes") })

func TestChainOrder(t *testing.T) {
	h := mw.Chain(ok, trace("A"), trace("B"), trace("C"))
	got := get(t, h, "").Header.Values("X-Trace")
	if !slices.Equal(got, []string{"A", "B", "C"}) {
		t.Errorf("ordre = %v, want [A B C] : le premier middleware listé est le plus à l'extérieur", got)
	}
	if got := get(t, mw.Chain(ok), ""); body(got) != "commandes" {
		t.Error("Chain sans middleware doit renvoyer le handler tel quel")
	}
}

func TestRequireTokenShortCircuits(t *testing.T) {
	var calls atomic.Int32
	h := mw.Chain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		io.WriteString(w, "secret")
	}), mw.RequireToken("s3cr3t"))
	for _, auth := range []string{"", "Bearer nope", "Bearer s3cr3t2", "bearer s3cr3t", "Basic s3cr3t"} {
		r := get(t, h, auth)
		if r.StatusCode != 401 || r.Header.Get("WWW-Authenticate") != "Bearer" || body(r) != "unauthorized\n" {
			t.Errorf("Authorization %q : %d WWW-Authenticate=%q, want 401 Bearer et le seul corps \"unauthorized\"", auth, r.StatusCode, r.Header.Get("WWW-Authenticate"))
		}
	}
	if n := calls.Load(); n != 0 {
		t.Errorf("le handler a été appelé %d fois sans jeton valide : il faut court-circuiter (return)", n)
	}
	if r := get(t, h, "Bearer s3cr3t"); r.StatusCode != 200 || body(r) != "secret" {
		t.Errorf("jeton valide : %d", r.StatusCode)
	}
}

func TestSecurityHeadersReachClient(t *testing.T) {
	r := get(t, mw.Chain(ok, mw.SecurityHeaders), "")
	for k, v := range map[string]string{"X-Content-Type-Options": "nosniff", "X-Frame-Options": "DENY", "Referrer-Policy": "no-referrer"} {
		if got := r.Header.Get(k); got != v {
			t.Errorf("%s = %q, want %q (un en-tête posé après next arrive trop tard)", k, got, v)
		}
	}
	// Même sur une réponse de refus produite plus loin dans la chaîne.
	r = get(t, mw.Chain(ok, mw.SecurityHeaders, mw.RequireToken("x")), "")
	if r.StatusCode != 401 || r.Header.Get("X-Frame-Options") != "DENY" {
		t.Errorf("sur un 401 : %d X-Frame-Options=%q", r.StatusCode, r.Header.Get("X-Frame-Options"))
	}
}

var timing = regexp.MustCompile(`^app;dur=\d+\.\d{3}$`)

func TestServerTiming(t *testing.T) {
	handlers := map[string]http.Handler{
		"Write direct": ok,
		"WriteHeader puis Write": http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(201)
			io.WriteString(w, "créé")
		}),
		"rien écrit":  http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}),
		"http.Error":  http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "nope", 404) }),
		"refus amont": mw.RequireToken("x")(ok),
	}
	for name, h := range handlers {
		r := get(t, mw.Chain(h, mw.ServerTiming), "")
		if got := r.Header.Get("Server-Timing"); !timing.MatchString(got) {
			t.Errorf("%s : Server-Timing reçu = %q, want app;dur=<ms avec 3 décimales>", name, got)
		}
		if vals := r.Header.Values("Server-Timing"); len(vals) > 1 {
			t.Errorf("%s : %d en-têtes Server-Timing", name, len(vals))
		}
	}
}

func TestServerTimingKeepsFlush(t *testing.T) {
	h := mw.Chain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "a")
		if err := http.NewResponseController(w).Flush(); err != nil {
			http.Error(w, err.Error(), 500)
		}
	}), mw.ServerTiming)
	if r := get(t, h, ""); body(r) != "a" {
		t.Errorf("Flush à travers ServerTiming : corps %q (il manque Unwrap ?)", body(r))
	}
}
