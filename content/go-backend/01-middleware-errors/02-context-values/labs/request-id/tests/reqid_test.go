package reqid_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"comptoir/reqid"
)

var hex32 = regexp.MustCompile(`^[0-9a-f]{32}$`)

func serve(t *testing.T, h http.Handler, incoming string) (*http.Response, string) {
	t.Helper()
	srv := httptest.NewServer(h)
	defer srv.Close()
	req, _ := http.NewRequest("GET", srv.URL, nil)
	if incoming != "" {
		req.Header.Set(reqid.Header, incoming)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

var echo = reqid.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	id, ok := reqid.FromContext(r.Context())
	if !ok {
		io.WriteString(w, "<aucun>")
		return
	}
	io.WriteString(w, id)
}))

func TestFromContextWithoutID(t *testing.T) {
	if id, ok := reqid.FromContext(context.Background()); ok || id != "" {
		t.Errorf("contexte vide : %q, %v ; want \"\", false (sans paniquer)", id, ok)
	}
	// Une autre bibliothèque qui utilise la clé chaîne "request_id" ne doit pas interférer.
	ctx := context.WithValue(context.Background(), "request_id", "intrus")
	if id, ok := reqid.FromContext(ctx); ok {
		t.Errorf("clé chaîne d'un autre paquet lue comme identifiant : %q (utilise un type de clé non exporté)", id)
	}
	ctx = reqid.WithID(ctx, "abc")
	if id, ok := reqid.FromContext(ctx); !ok || id != "abc" {
		t.Errorf("WithID puis FromContext = %q, %v", id, ok)
	}
	if v := ctx.Value("request_id"); v != "intrus" {
		t.Errorf("WithID a écrasé la valeur d'un autre paquet : %v", v)
	}
}

func TestMiddlewareGenerates(t *testing.T) {
	seen := map[string]bool{}
	for range 20 {
		resp, body := serve(t, echo, "")
		h := resp.Header.Get(reqid.Header)
		if !hex32.MatchString(h) {
			t.Fatalf("identifiant créé = %q, want 32 caractères hexadécimaux (16 octets de crypto/rand)", h)
		}
		if body != h {
			t.Errorf("le handler voit %q, le client reçoit %q", body, h)
		}
		if seen[h] {
			t.Errorf("identifiant %q produit deux fois", h)
		}
		seen[h] = true
	}
}

func TestMiddlewareReusesSafeIncoming(t *testing.T) {
	for _, in := range []string{"lb-7f3a.2", "A_b-C.d", strings.Repeat("x", 64)} {
		resp, body := serve(t, echo, in)
		if resp.Header.Get(reqid.Header) != in || body != in {
			t.Errorf("identifiant reçu %q : réponse %q, handler %q ; want le même", in, resp.Header.Get(reqid.Header), body)
		}
	}
	for _, in := range []string{strings.Repeat("x", 65), "a b", "<script>", "é", "a/b"} {
		resp, body := serve(t, echo, in)
		h := resp.Header.Get(reqid.Header)
		if !hex32.MatchString(h) || body != h {
			t.Errorf("identifiant reçu dangereux %q : réponse %q, handler %q ; want un nouvel identifiant", in, h, body)
		}
	}
}

func TestHeaderOnEveryResponse(t *testing.T) {
	h := reqid.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", 500)
	}))
	resp, _ := serve(t, h, "")
	if !hex32.MatchString(resp.Header.Get(reqid.Header)) {
		t.Errorf("sur une réponse d'erreur, X-Request-Id = %q : il doit être posé avant next", resp.Header.Get(reqid.Header))
	}
}

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }

func (s *syncBuf) records(t *testing.T) []map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(s.b.String()), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("ligne %q : %v", l, err)
		}
		out = append(out, m)
	}
	return out
}

func TestSlogHandler(t *testing.T) {
	buf := &syncBuf{}
	log := slog.New(reqid.NewHandler(slog.NewJSONHandler(buf, nil)))
	ctx := reqid.WithID(context.Background(), "r-1")

	log.InfoContext(ctx, "a", "order", 7)
	log.Info("b")
	log.With("service", "comptoir").InfoContext(ctx, "c")
	log.WithGroup("http").InfoContext(ctx, "d", "status", 200)

	recs := buf.records(t)
	if len(recs) != 4 {
		t.Fatalf("%d lignes, want 4", len(recs))
	}
	if recs[0]["request_id"] != "r-1" || recs[0]["order"] != float64(7) {
		t.Errorf("ligne a = %v, want request_id=r-1 et order=7", recs[0])
	}
	if _, ok := recs[1]["request_id"]; ok {
		t.Errorf("ligne b sans contexte : %v ne doit pas avoir request_id", recs[1])
	}
	if recs[2]["request_id"] != "r-1" || recs[2]["service"] != "comptoir" {
		t.Errorf("ligne c (après With) = %v : WithAttrs doit renvoyer un handler qui ajoute encore request_id", recs[2])
	}
	g, _ := recs[3]["http"].(map[string]any)
	if g == nil || g["status"] != float64(200) || g["request_id"] != "r-1" {
		t.Errorf("ligne d (après WithGroup) = %v, want http.status=200 et http.request_id=r-1", recs[3])
	}
}

func TestEndToEnd(t *testing.T) {
	buf := &syncBuf{}
	log := slog.New(reqid.NewHandler(slog.NewJSONHandler(buf, nil)))
	h := reqid.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.InfoContext(r.Context(), "commande créée")
		w.WriteHeader(201)
	}))
	resp, _ := serve(t, h, "trace-42")
	recs := buf.records(t)
	if resp.StatusCode != 201 || len(recs) != 1 || recs[0]["request_id"] != "trace-42" {
		t.Errorf("journal = %v, want une ligne avec request_id=trace-42", recs)
	}
}
