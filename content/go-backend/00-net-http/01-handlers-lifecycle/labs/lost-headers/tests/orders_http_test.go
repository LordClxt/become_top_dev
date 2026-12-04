package orders_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"comptoir/orders"
)

func server(t *testing.T) *httptest.Server {
	t.Helper()
	s := orders.NewStore()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", s.Create)
	mux.HandleFunc("GET /orders", s.Show)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func do(t *testing.T, method, url, body string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest(method, url, strings.NewReader(body))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

func TestCreateHeadersReachClient(t *testing.T) {
	srv := server(t)
	resp, body := do(t, "POST", srv.URL+"/orders", `{"item":"café","qty":2}`)
	if resp.StatusCode != 201 {
		t.Fatalf("statut %d, want 201", resp.StatusCode)
	}
	if got := resp.Header.Get("Location"); got != "/orders/1" {
		t.Errorf("Location reçu par le client = %q, want /orders/1", got)
	}
	if got := resp.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type reçu = %q, want application/json", got)
	}
	if got := resp.Header.Get("Server-Timing"); !regexp.MustCompile(`^app;dur=\d+\.\d{3}$`).MatchString(got) {
		t.Errorf("Server-Timing reçu = %q, want app;dur=<ms>", got)
	}
	if body != "{\"id\":1,\"item\":\"café\",\"qty\":2}\n" {
		t.Errorf("corps = %q", body)
	}
}

func TestCreateInvalidJSONStopsThere(t *testing.T) {
	srv := server(t)
	resp, body := do(t, "POST", srv.URL+"/orders", `{"item":`)
	if resp.StatusCode != 400 || body != "invalid JSON\n" {
		t.Errorf("JSON invalide : %d %q, want 400 \"invalid JSON\\n\" et rien d'autre", resp.StatusCode, body)
	}
	resp, body = do(t, "POST", srv.URL+"/orders", `{"item":"thé","qty":0}`)
	if resp.StatusCode != 422 || body != "qty must be positive\n" {
		t.Errorf("qty 0 : %d %q, want 422", resp.StatusCode, body)
	}
}

func TestShow(t *testing.T) {
	srv := server(t)
	do(t, "POST", srv.URL+"/orders", `{"item":"café","qty":2}`)
	resp, body := do(t, "GET", srv.URL+"/orders?id=1", "")
	if resp.StatusCode != 200 || resp.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("commande 1 : %d, Cache-Control %q, want 200 et no-store", resp.StatusCode, resp.Header.Get("Cache-Control"))
	}
	if !strings.Contains(body, `"item":"café"`) {
		t.Errorf("corps = %q", body)
	}
	resp, body = do(t, "GET", srv.URL+"/orders?id=42", "")
	if resp.StatusCode != 404 {
		t.Errorf("commande inconnue : statut %d, want 404", resp.StatusCode)
	}
	if body != "order not found\n" {
		t.Errorf("commande inconnue : corps %q", body)
	}
}

func TestConcurrentCreates(t *testing.T) {
	srv := server(t)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { do(t, "POST", srv.URL+"/orders", `{"item":"x","qty":1}`) })
	}
	wg.Wait()
	resp, _ := do(t, "GET", srv.URL+"/orders?id=20", "")
	if resp.StatusCode != 200 {
		t.Errorf("après 20 créations, commande 20 : %d", resp.StatusCode)
	}
}
