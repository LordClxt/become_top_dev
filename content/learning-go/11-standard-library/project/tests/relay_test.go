package lab

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 3, 9, 30, 0, 0, time.UTC)

func newAPI() (*API, *bytes.Buffer) {
	var buf bytes.Buffer
	return &API{
		Store: &Store{Now: func() time.Time { return t0 }},
		Log:   slog.New(slog.NewJSONHandler(&buf, nil)),
	}, &buf
}

func do(h http.Handler, method, path, ctype, body string, hdr ...string) *http.Response {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Result()
}

func readAll(res *http.Response) string {
	b, _ := io.ReadAll(res.Body)
	return string(b)
}

func errorBody(t *testing.T, res *http.Response) string {
	t.Helper()
	if ct := res.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("statut %d : Content-Type %q, attendu application/json", res.StatusCode, ct)
	}
	var e struct {
		Error string `json:"error"`
	}
	b := readAll(res)
	if err := json.Unmarshal([]byte(b), &e); err != nil || e.Error == "" {
		t.Errorf("statut %d : corps %q, attendu {\"error\": \"…\"}", res.StatusCode, b)
	}
	return e.Error
}

func logLines(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if l == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("ligne de journal illisible : %q", l)
		}
		out = append(out, m)
	}
	return out
}

func TestM1CreateAndGet(t *testing.T) {
	a, _ := newAPI()
	h := a.Routes()
	res := do(h, "POST", "/jobs", "application/json; charset=utf-8", `{"kind":"email","priority":3,"payload":{"to":"ana@example.com"}}`)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("POST /jobs : statut %d, attendu 201 ; corps %s", res.StatusCode, readAll(res))
	}
	if loc := res.Header.Get("Location"); loc != "/jobs/j1" {
		t.Errorf("Location = %q, attendu /jobs/j1", loc)
	}
	if ct := res.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
	var j Job
	if err := json.Unmarshal([]byte(readAll(res)), &j); err != nil || j.ID != "j1" || j.Kind != "email" || j.Priority != 3 || !j.CreatedAt.Equal(t0) {
		t.Errorf("corps de la réponse = %+v, %v", j, err)
	}
	res = do(h, "GET", "/jobs/j1", "", "")
	var got Job
	json.Unmarshal([]byte(readAll(res)), &got)
	if res.StatusCode != 200 || got.ID != "j1" || string(got.Payload) != `{"to":"ana@example.com"}` {
		t.Errorf("GET /jobs/j1 : %d %+v", res.StatusCode, got)
	}
	res = do(h, "GET", "/jobs/j42", "", "")
	if res.StatusCode != 404 {
		t.Errorf("GET /jobs/j42 : statut %d, attendu 404", res.StatusCode)
	}
	errorBody(t, res)
}

func TestM1Rejects(t *testing.T) {
	cases := []struct {
		name, ctype, body string
		status            int
	}{
		{"pas de Content-Type", "", `{"kind":"email"}`, 415},
		{"text/plain", "text/plain", `{"kind":"email"}`, 415},
		{"JSON cassé", "application/json", `{"kind":`, 400},
		{"champ inconnu", "application/json", `{"kind":"email","prio":3}`, 400},
		{"deux objets", "application/json", `{"kind":"email"}{"kind":"sms"}`, 400},
		{"kind manquant", "application/json", `{"priority":1}`, 422},
		{"priorité hors limites", "application/json", `{"kind":"email","priority":10}`, 422},
		{"priorité négative", "application/json", `{"kind":"email","priority":-1}`, 422},
		{"corps trop gros", "application/json", `{"kind":"email","payload":"` + strings.Repeat("x", MaxBody) + `"}`, 413},
	}
	for _, c := range cases {
		a, _ := newAPI()
		res := do(a.Routes(), "POST", "/jobs", c.ctype, c.body)
		if res.StatusCode != c.status {
			t.Errorf("%s : statut %d, attendu %d", c.name, res.StatusCode, c.status)
			continue
		}
		errorBody(t, res)
		if n := len(a.Store.All()); n != 0 {
			t.Errorf("%s : %d job enregistré malgré l'erreur", c.name, n)
		}
	}
}

func TestM2RequestID(t *testing.T) {
	NewID = func() string { return "gen-1" }
	a, logs := newAPI()
	h := a.Routes()
	res := do(h, "GET", "/jobs/j1", "", "", "X-Request-Id", "lb-7f3a")
	if id := res.Header.Get("X-Request-Id"); id != "lb-7f3a" {
		t.Errorf("un X-Request-Id valide doit être gardé : %q", id)
	}
	for _, bad := range []string{"", "a b", "<script>", strings.Repeat("a", 65)} {
		res = do(h, "GET", "/jobs/j1", "", "", "X-Request-Id", bad)
		if id := res.Header.Get("X-Request-Id"); id != "gen-1" {
			t.Errorf("X-Request-Id reçu %q : renvoyé %q, attendu un nouvel identifiant (gen-1)", bad, id)
		}
	}
	lines := logLines(t, logs)
	if len(lines) != 5 || lines[0]["request_id"] != "lb-7f3a" || lines[1]["request_id"] != "gen-1" {
		t.Errorf("le journal d'accès doit porter le request_id final : %v", lines)
	}
}

func TestM2AccessLog(t *testing.T) {
	a, logs := newAPI()
	h := a.Routes()
	do(h, "POST", "/jobs", "application/json", `{"kind":"email"}`)
	do(h, "GET", "/jobs/nope", "", "")
	panicky := a.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m map[string]int
		m["x"]++
	}))
	res := do(panicky, "GET", "/boom", "", "")
	if res.StatusCode != 500 {
		t.Fatalf("panique : statut %d, attendu 500", res.StatusCode)
	}
	if msg := errorBody(t, res); msg != "internal error" {
		t.Errorf("panique : message %q, attendu \"internal error\" (ne révèle pas le détail au client)", msg)
	}
	lines := logLines(t, logs)
	var access, panics []map[string]any
	for _, l := range lines {
		switch l["msg"] {
		case "request":
			access = append(access, l)
		case "panic":
			panics = append(panics, l)
		}
	}
	if len(access) != 3 {
		t.Fatalf("%d lignes \"request\", attendu 3 (la requête qui panique compte) : %v", len(access), lines)
	}
	want := []struct {
		level  string
		status float64
		path   string
	}{{"INFO", 201, "/jobs"}, {"WARN", 404, "/jobs/nope"}, {"ERROR", 500, "/boom"}}
	for i, w := range want {
		l := access[i]
		if l["level"] != w.level || l["status"] != w.status || l["path"] != w.path {
			t.Errorf("ligne %d = %v ; attendu level=%s status=%v path=%s", i, l, w.level, w.status, w.path)
		}
		for _, k := range []string{"request_id", "method", "bytes", "duration"} {
			if _, ok := l[k]; !ok {
				t.Errorf("ligne %d : champ %s absent", i, k)
			}
		}
	}
	if access[0]["bytes"].(float64) <= 0 {
		t.Errorf("bytes = %v pour une réponse 201 avec un corps", access[0]["bytes"])
	}
	if len(panics) != 1 || panics[0]["level"] != "ERROR" || !strings.Contains(panics[0]["value"].(string), "nil map") || panics[0]["request_id"] == "" {
		t.Errorf("la panique doit être journalisée une fois, au niveau Error, avec value et request_id : %v", panics)
	}
}

func TestM2Server(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	s := NewServer(":8080", http.NotFoundHandler(), log)
	if s.Addr != ":8080" || s.Handler == nil {
		t.Fatalf("Addr %q, Handler %v", s.Addr, s.Handler)
	}
	if s.ReadHeaderTimeout <= 0 || s.ReadTimeout <= 0 || s.WriteTimeout <= 0 || s.IdleTimeout <= 0 {
		t.Errorf("délais : ReadHeader %v, Read %v, Write %v, Idle %v ; aucun ne doit valoir 0", s.ReadHeaderTimeout, s.ReadTimeout, s.WriteTimeout, s.IdleTimeout)
	}
	if s.ErrorLog == nil {
		t.Fatal("ErrorLog est nil : relie-le à slog avec slog.NewLogLogger")
	}
	s.ErrorLog.Print("http: TLS handshake error")
	if !strings.Contains(buf.String(), `"level":"ERROR"`) || !strings.Contains(buf.String(), "TLS handshake error") {
		t.Errorf("ErrorLog doit écrire dans le logger au niveau Error : %q", buf.String())
	}
}

// flushCounter compte les appels à Flush.
type flushCounter struct {
	*httptest.ResponseRecorder
	flushes   int
	lastLines int
}

func (f *flushCounter) Flush() {
	f.flushes++
	f.lastLines = strings.Count(f.Body.String(), "\n")
}

func TestM3Export(t *testing.T) {
	a, _ := newAPI()
	a.Store.Add(Job{Kind: "email"}, Job{Kind: "sms", Priority: 2}, Job{Kind: "email", Priority: 5})
	fc := &flushCounter{ResponseRecorder: httptest.NewRecorder()}
	a.Routes().ServeHTTP(fc, httptest.NewRequest("GET", "/jobs/export", nil))
	res := fc.Result()
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "application/x-ndjson" {
		t.Fatalf("GET /jobs/export : %d %q", res.StatusCode, res.Header.Get("Content-Type"))
	}
	lines := strings.Split(strings.TrimSuffix(readAll(res), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("%d lignes, attendu 3 : %q", len(lines), lines)
	}
	for i, l := range lines {
		var j Job
		if err := json.Unmarshal([]byte(l), &j); err != nil || j.ID != []string{"j1", "j2", "j3"}[i] {
			t.Errorf("ligne %d = %q", i, l)
		}
	}
	if fc.flushes != 3 || fc.lastLines != 3 {
		t.Errorf("%d appels à Flush, attendu un par ligne écrite (3) ; passe par http.NewResponseController(w), et garde Unwrap dans tes enveloppes", fc.flushes)
	}
	fc = &flushCounter{ResponseRecorder: httptest.NewRecorder()}
	a.Routes().ServeHTTP(fc, httptest.NewRequest("GET", "/jobs/export?kind=email", nil))
	if n := strings.Count(fc.Body.String(), "\n"); n != 2 || strings.Contains(fc.Body.String(), "sms") {
		t.Errorf("?kind=email : %q", fc.Body.String())
	}
}

func TestM3Import(t *testing.T) {
	a, _ := newAPI()
	h := a.Routes()
	body := "{\"kind\":\"email\"}\n\n{\"kind\":\"sms\",\"priority\":4}\n{\"kind\":\"push\"}"
	res := do(h, "POST", "/jobs/import", "application/x-ndjson", body)
	if b := readAll(res); res.StatusCode != 200 || strings.TrimSpace(b) != `{"imported":3}` {
		t.Fatalf("import : %d %s", res.StatusCode, b)
	}
	if all := a.Store.All(); len(all) != 3 || all[1].Kind != "sms" || all[1].Priority != 4 {
		t.Errorf("jobs enregistrés : %+v", all)
	}
	cases := []struct {
		name, ctype, body string
		status            int
		msg               string
	}{
		{"ligne invalide", "application/x-ndjson", "{\"kind\":\"a\"}\n{\"kind\":\"b\",\"priority\":12}\n", 400, "line 2: "},
		{"champ inconnu", "application/x-ndjson", "{\"kind\":\"a\"}\n{\"kind\":\"b\"}\n{\"knd\":\"c\"}", 400, "line 3: "},
		{"mauvais type", "application/json", "{\"kind\":\"a\"}", 415, ""},
		{"trop gros", "application/x-ndjson", strings.Repeat("{\"kind\":\"email\"}\n", MaxBody/17+10), 413, ""},
	}
	for _, c := range cases {
		res := do(h, "POST", "/jobs/import", c.ctype, c.body)
		if res.StatusCode != c.status {
			t.Errorf("%s : statut %d, attendu %d", c.name, res.StatusCode, c.status)
			continue
		}
		if msg := errorBody(t, res); !strings.HasPrefix(msg, c.msg) {
			t.Errorf("%s : message %q, attendu le préfixe %q", c.name, msg, c.msg)
		}
	}
	if n := len(a.Store.All()); n != 3 {
		t.Errorf("%d jobs après des imports refusés, attendu 3 : un import refusé n'ajoute rien", n)
	}
}
