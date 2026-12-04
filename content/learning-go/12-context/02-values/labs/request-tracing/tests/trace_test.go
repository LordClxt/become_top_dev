package lab

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestKeysDoNotCollide(t *testing.T) {
	ctx := ContextWithRequestID(context.Background(), "r1")
	ctx = ContextWithUser(ctx, User{ID: "ana", Admin: true})
	// Un autre package qui utiliserait des clés « évidentes »…
	for _, k := range []any{"request_id", "requestID", "user", 0, 1, 2, 3} {
		ctx = context.WithValue(ctx, k, "intrus")
	}
	if id, ok := RequestIDFromContext(ctx); !ok || id != "r1" {
		t.Errorf("RequestIDFromContext = %q, %v ; une clé d'un autre package a écrasé la tienne : utilise un type de clé non exporté", id, ok)
	}
	if u, ok := UserFromContext(ctx); !ok || u != (User{ID: "ana", Admin: true}) {
		t.Errorf("UserFromContext = %+v, %v", u, ok)
	}
	if _, ok := RequestIDFromContext(context.Background()); ok {
		t.Error("un contexte vide ne doit pas avoir d'identifiant")
	}
	if _, ok := UserFromContext(ContextWithRequestID(context.Background(), "x")); ok {
		t.Error("l'identifiant de requête ne doit pas être lu comme un utilisateur")
	}
}

func TestTraceMiddleware(t *testing.T) {
	NewID = func() string { return "gen-1" }
	var seen []string
	h := Trace(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, _ := RequestIDFromContext(r.Context())
		seen = append(seen, id)
	}))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Request-Id", "lb-9")
	h.ServeHTTP(rec, req)
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if strings.Join(seen, ",") != "lb-9,gen-1" {
		t.Errorf("identifiants vus par le handler : %q, attendu [lb-9 gen-1] : passe r.WithContext(...) à next", seen)
	}
	if rec.Header().Get("X-Request-Id") != "lb-9" {
		t.Errorf("en-tête de réponse : %q", rec.Header().Get("X-Request-Id"))
	}
}

func TestDecorate(t *testing.T) {
	ctx := ContextWithRequestID(context.Background(), "r7")
	req, _ := http.NewRequestWithContext(ctx, "GET", "http://example.com", nil)
	if got := Decorate(req).Header.Get("X-Request-Id"); got != "r7" {
		t.Errorf("X-Request-Id sortant = %q, attendu r7", got)
	}
	req, _ = http.NewRequest("GET", "http://example.com", nil)
	if _, ok := Decorate(req).Header["X-Request-Id"]; ok {
		t.Error("sans identifiant dans le contexte, Decorate ne doit pas ajouter l'en-tête")
	}
}

func TestDetach(t *testing.T) {
	parent, cancel := context.WithTimeout(ContextWithRequestID(context.Background(), "r3"), time.Hour)
	d := Detach(parent)
	cancel()
	if parent.Err() == nil {
		t.Fatal("le parent devrait être annulé")
	}
	if d.Err() != nil {
		t.Errorf("Detach : Err = %v après l'annulation du parent, attendu nil", d.Err())
	}
	if _, ok := d.Deadline(); ok {
		t.Error("Detach : le contexte détaché ne doit pas hériter de l'échéance")
	}
	if id, _ := RequestIDFromContext(d); id != "r3" {
		t.Errorf("Detach : request ID = %q, attendu r3 (les valeurs sont gardées)", id)
	}
}

func TestContextHandler(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(ContextHandler{slog.NewJSONHandler(&buf, nil)})
	ctx := ContextWithRequestID(context.Background(), "r9")
	log.InfoContext(ctx, "one")
	log.With("job", "j1").InfoContext(ctx, "two")
	log.WithGroup("g").InfoContext(ctx, "three", "k", 1)
	log.InfoContext(context.Background(), "four")
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("%d lignes : %s", len(lines), buf.String())
	}
	for i, l := range lines[:3] {
		if !strings.Contains(l, `"request_id":"r9"`) {
			t.Errorf("ligne %d sans request_id : %s (après With ou WithGroup, le handler doit rester enveloppé)", i+1, l)
		}
	}
	if !strings.Contains(lines[1], `"job":"j1"`) {
		t.Errorf("ligne 2 : l'attribut de With a disparu : %s", lines[1])
	}
	if strings.Contains(lines[3], "request_id") {
		t.Errorf("ligne 4 : pas de request_id sans identifiant dans le contexte : %s", lines[3])
	}
}
