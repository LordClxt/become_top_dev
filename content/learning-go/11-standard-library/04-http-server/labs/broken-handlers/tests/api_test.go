package lab

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func do(h http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// sent renvoie les en-têtes tels qu'ils sont partis au moment de WriteHeader (rec.Header() montre
// aussi ceux ajoutés trop tard).
func sent(rec *httptest.ResponseRecorder, key string) string { return rec.Result().Header.Get(key) }

func TestCreateAndGet(t *testing.T) {
	s := NewStore()
	h := Routes(s, "t0k3n")
	rec := do(h, "POST", "/jobs", `{"id":"j1","priority":2}`, "t0k3n")
	if rec.Code != 201 || sent(rec, "Location") != "/jobs/j1" || sent(rec, "Content-Type") != "application/json" {
		t.Fatalf("POST = %d, Location %q, Content-Type %q", rec.Code, sent(rec, "Location"), sent(rec, "Content-Type"))
	}
	rec = do(h, "GET", "/jobs/j1", "", "t0k3n")
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"id":"j1","priority":2}` || sent(rec, "Content-Type") != "application/json" {
		t.Fatalf("GET /jobs/j1 = %d %q, Content-Type %q", rec.Code, rec.Body.String(), sent(rec, "Content-Type"))
	}
	if rec := do(h, "GET", "/jobs/nope", "", "t0k3n"); rec.Code != 404 {
		t.Fatalf("GET /jobs/nope = %d", rec.Code)
	}
}

func TestInvalidJob(t *testing.T) {
	s := NewStore()
	h := Routes(s, "t0k3n")
	for _, body := range []string{`{"priority":2}`, `{not json`} {
		rec := do(h, "POST", "/jobs", body, "t0k3n")
		if rec.Code != 400 || strings.TrimSpace(rec.Body.String()) != "invalid job" {
			t.Errorf("POST %s = %d %q ; attendu 400 \"invalid job\" et rien d'autre", body, rec.Code, rec.Body.String())
		}
	}
	if len(s.jobs) != 0 {
		t.Fatalf("un job invalide a été enregistré : %v", s.jobs)
	}
}

func TestToken(t *testing.T) {
	s := NewStore()
	h := Routes(s, "t0k3n")
	for _, tok := range []string{"", "wrong"} {
		rec := do(h, "POST", "/jobs", `{"id":"evil","priority":1}`, tok)
		if rec.Code != 401 || strings.TrimSpace(rec.Body.String()) != "unauthorized" {
			t.Errorf("jeton %q : %d %q ; attendu 401 \"unauthorized\" et rien d'autre", tok, rec.Code, rec.Body.String())
		}
	}
	if _, ok := s.jobs["evil"]; ok {
		t.Fatal("une requête sans jeton valide a créé un job")
	}
}
