package lab

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

var paris = time.FixedZone("CEST", 2*60*60)

func newServer() (*Server, *bytes.Buffer) {
	var buf bytes.Buffer
	return &Server{
		Now: func() time.Time { return time.Date(2023, time.April, 10, 20, 15, 20, 999, paris) },
		Log: slog.New(slog.NewJSONHandler(&buf, nil)),
	}, &buf
}

func get(h http.Handler, method, accept string) *http.Response {
	req := httptest.NewRequest(method, "/time", nil)
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Result()
}

func body(res *http.Response) string {
	var b bytes.Buffer
	b.ReadFrom(res.Body)
	return b.String()
}

func TestText(t *testing.T) {
	s, _ := newServer()
	h := s.Routes()
	for _, accept := range []string{"", "text/plain", "*/*", "text/html, application/xml;q=0.9"} {
		res := get(h, "GET", accept)
		if got := body(res); res.StatusCode != 200 || got != "2023-04-10T20:15:20+02:00" {
			t.Errorf("Accept %q : %d %q ; attendu 200 \"2023-04-10T20:15:20+02:00\" (l'heure vient de s.Now, au format RFC 3339)", accept, res.StatusCode, got)
		}
		if ct := res.Header.Get("Content-Type"); ct != "text/plain; charset=utf-8" {
			t.Errorf("Accept %q : Content-Type %q", accept, ct)
		}
	}
	if res := get(h, "POST", ""); res.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST /time : statut %d, attendu 405", res.StatusCode)
	}
}

func TestJSON(t *testing.T) {
	s, _ := newServer()
	h := s.Routes()
	want := map[string]any{
		"day_of_week": "Monday", "day_of_month": float64(10), "month": "April", "year": float64(2023),
		"hour": float64(20), "minute": float64(15), "second": float64(20),
	}
	for _, accept := range []string{"application/json", "text/html, application/json;q=0.9", "Application/JSON"} {
		res := get(h, "GET", accept)
		if ct := res.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("Accept %q : Content-Type %q, attendu application/json", accept, ct)
		}
		var got map[string]any
		if err := json.Unmarshal([]byte(body(res)), &got); err != nil {
			t.Fatalf("Accept %q : corps illisible : %v", accept, err)
		}
		if len(got) != len(want) {
			t.Errorf("Accept %q : champs %v, attendu %v", accept, got, want)
		}
		for k, v := range want {
			if got[k] != v {
				t.Errorf("Accept %q : %s = %v, attendu %v", accept, k, got[k], v)
			}
		}
	}
}

func TestLogIP(t *testing.T) {
	s, logs := newServer()
	h := s.Routes()
	for _, addr := range []string{"192.0.2.1:1234", "[2001:db8::1]:5000"} {
		req := httptest.NewRequest("GET", "/time", nil)
		req.RemoteAddr = addr
		h.ServeHTTP(httptest.NewRecorder(), req)
	}
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/missing", nil))
	lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("%d lignes de journal, attendu 3 (une par requête, même en 404) :\n%s", len(lines), logs.String())
	}
	wantIP := []string{"192.0.2.1", "2001:db8::1", "192.0.2.1"}
	wantPath := []string{"/time", "/time", "/missing"}
	for i, line := range lines {
		var e map[string]any
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatalf("ligne %d n'est pas du JSON : %q", i, line)
		}
		if e["msg"] != "request" || e["level"] != "INFO" || e["ip"] != wantIP[i] || e["method"] != "GET" || e["path"] != wantPath[i] {
			t.Errorf("ligne %d = %v ; attendu msg=request ip=%s method=GET path=%s", i, e, wantIP[i], wantPath[i])
		}
	}
	// Le middleware doit fonctionner autour de n'importe quel handler.
	var buf bytes.Buffer
	called := false
	mw := LogIP(slog.New(slog.NewJSONHandler(&buf, nil)))(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
	mw.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("DELETE", "/x", nil))
	if !called || !strings.Contains(buf.String(), `"method":"DELETE"`) {
		t.Errorf("LogIP doit journaliser puis appeler next : appelé=%v, journal=%q", called, buf.String())
	}
}
