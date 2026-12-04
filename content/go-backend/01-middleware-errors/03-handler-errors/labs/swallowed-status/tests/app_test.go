package app_test

import (
	"bufio"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"comptoir/app"
)

func setup(t *testing.T) (string, *app.Metrics) {
	t.Helper()
	m := &app.Metrics{}
	srv := httptest.NewServer(app.Routes(app.NewStore(), m))
	t.Cleanup(srv.Close)
	return srv.URL, m
}

func do(t *testing.T, method, url string) (int, string) {
	t.Helper()
	req, _ := http.NewRequest(method, url, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestSymptoms(t *testing.T) {
	url, m := setup(t)
	cases := []struct {
		method, path string
		status       int
		body         string
	}{
		{"GET", "/orders/7", 200, "café\n"},
		{"GET", "/orders/42", 404, "order not found\n"},
		{"DELETE", "/orders/42", 404, "order not found\n"},
		{"DELETE", "/orders/7", 204, ""},
		{"GET", "/orders/7", 404, "order not found\n"},
	}
	for _, c := range cases {
		if s, b := do(t, c.method, url+c.path); s != c.status || b != c.body {
			t.Errorf("%s %s = %d %q, want %d %q", c.method, c.path, s, b, c.status, c.body)
		}
	}
	want := map[string]int{
		"GET /orders/{id} 200":    1,
		"GET /orders/{id} 404":    2,
		"DELETE /orders/{id} 404": 1,
		"DELETE /orders/{id} 204": 1,
	}
	if got := m.Snapshot(); !maps.Equal(got, want) {
		t.Errorf("métriques = %v\nwant %v", got, want)
	}
}

func TestEventsStream(t *testing.T) {
	url, m := setup(t)
	resp, err := http.Get(url + "/orders/events")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("flux : %d %q, want 200 text/event-stream", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	br := bufio.NewReader(resp.Body)
	line, _ := br.ReadString('\n')
	if line != "data: tick 1\n" {
		t.Errorf("première ligne = %q", line)
	}
	rest, _ := io.ReadAll(br)
	if strings.Contains(string(rest), "streaming unsupported") || strings.Count(string(rest), "data: tick") != 2 {
		t.Errorf("suite du flux = %q", rest)
	}
	if got := m.Snapshot()["GET /orders/events 200"]; got != 1 {
		t.Errorf("métriques du flux = %v", m.Snapshot())
	}
}
