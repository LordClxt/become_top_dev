package comptoir_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"comptoir"
)

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }
func (s *syncBuf) String() string              { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

type app struct {
	t     *testing.T
	url   string
	store *comptoir.Store
	logs  *syncBuf
}

func newApp(t *testing.T) *app {
	t.Helper()
	logs := &syncBuf{}
	st := comptoir.NewStore()
	log := slog.New(comptoir.LogHandler{Handler: slog.NewJSONHandler(logs, nil)})
	srv := httptest.NewServer(comptoir.NewApp(log, st))
	t.Cleanup(srv.Close)
	return &app{t, srv.URL, st, logs}
}

type reply struct {
	status int
	header http.Header
	body   string
	err    error
}

var client = &http.Client{Timeout: 5 * time.Second}

func (a *app) do(method, path, body string) reply {
	a.t.Helper()
	req, _ := http.NewRequest(method, a.url+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return reply{err: err}
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return reply{resp.StatusCode, resp.Header, string(b), err}
}

// lines renvoie les lignes de journal de message msg, après un court délai
// (la ligne d'accès est écrite après la réponse).
func (a *app) lines(msg string) []map[string]any {
	a.t.Helper()
	time.Sleep(30 * time.Millisecond)
	var out []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(a.logs.String()), "\n") {
		if l == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			a.t.Fatalf("journal illisible %q : %v", l, err)
		}
		if m["msg"] == msg {
			out = append(out, m)
		}
	}
	return out
}

type problem struct {
	Type, Title, Detail, Instance string
	Status                        int
	RequestID                     string `json:"request_id"`
}

func trunc(s string) string {
	if len(s) > 160 {
		return s[:160] + "…"
	}
	return s
}

func checkProblem(t *testing.T, r reply, status int, detail, instance string) {
	t.Helper()
	if r.err != nil {
		t.Fatalf("requête : %v", r.err)
	}
	if r.status != status {
		t.Errorf("statut %d, want %d (corps %q)", r.status, status, trunc(r.body))
		return
	}
	if ct := r.header.Get("Content-Type"); ct != "application/problem+json" {
		t.Errorf("Content-Type %q, want application/problem+json (corps %q)", ct, trunc(r.body))
		return
	}
	var p problem
	dec := json.NewDecoder(strings.NewReader(r.body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		t.Fatalf("problem+json %q : %v", r.body, err)
	}
	want := problem{Type: "about:blank", Title: http.StatusText(status), Status: status, Detail: detail,
		Instance: instance, RequestID: r.header.Get("X-Request-Id")}
	if p != want || want.RequestID == "" {
		t.Errorf("problème %+v\n want %+v", p, want)
	}
}

func TestShowOrder(t *testing.T) {
	a := newApp(t)
	r := a.do("GET", "/orders/1", "")
	if r.status != 200 || r.header.Get("Content-Type") != "application/json" || r.body != `{"id":1,"sku":"mug","qty":1,"status":"placed"}`+"\n" {
		t.Errorf("GET /orders/1 : %d %q %q", r.status, r.header.Get("Content-Type"), r.body)
	}
	checkProblem(t, a.do("GET", "/orders/99", ""), 404, "order 99 not found", "/orders/99")
	checkProblem(t, a.do("GET", "/orders/abc", ""), 404, `order "abc" not found`, "/orders/abc")
}

func TestPlaceOrder(t *testing.T) {
	a := newApp(t)
	r := a.do("POST", "/orders", `{"sku":"tee","qty":1}`)
	if r.status != 201 || r.header.Get("Location") != "/orders/3" || r.body != `{"id":3,"sku":"tee","qty":1,"status":"placed"}`+"\n" {
		t.Errorf("POST /orders : %d %q %q", r.status, r.header.Get("Location"), r.body)
	}
	checkProblem(t, a.do("POST", "/orders", `{"sku":"tee","qty":5}`), 409, `only 1 left of "tee"`, "/orders")
	checkProblem(t, a.do("POST", "/orders", `{"sku":"hat","qty":1}`), 409, `only 0 left of "hat"`, "/orders")
	checkProblem(t, a.do("POST", "/orders", `{"sku":"mug","qty":1,"admin":true}`), 400, "invalid JSON body", "/orders")
	checkProblem(t, a.do("POST", "/orders", `{"sku":`), 400, "invalid JSON body", "/orders")
	checkProblem(t, a.do("POST", "/orders", `{"sku":"","qty":1}`), 422, "sku is required", "/orders")
	checkProblem(t, a.do("POST", "/orders", `{"sku":"mug","qty":0}`), 422, "qty must be positive", "/orders")
	checkProblem(t, a.do("POST", "/orders", `{"sku":"`+strings.Repeat("x", 2000)+`","qty":1}`), 413, "request body too large", "/orders")
}

func TestCancelOrder(t *testing.T) {
	a := newApp(t)
	r := a.do("POST", "/orders/1/cancel", "")
	if r.status != 200 || !strings.Contains(r.body, `"status":"cancelled"`) {
		t.Errorf("annulation : %d %q", r.status, r.body)
	}
	checkProblem(t, a.do("POST", "/orders/1/cancel", ""), 409, "order 1 is already cancelled", "/orders/1/cancel")
	checkProblem(t, a.do("POST", "/orders/42/cancel", ""), 404, "order 42 not found", "/orders/42/cancel")
}

func TestServerErrorsDoNotLeak(t *testing.T) {
	a := newApp(t)
	a.store.SetDown(errors.New(`pq: password authentication failed for user "comptoir"`))
	for _, c := range []struct{ method, path, body string }{
		{"GET", "/orders/1", ""},
		{"POST", "/orders", `{"sku":"mug","qty":1}`},
		{"POST", "/orders/1/cancel", ""},
		{"GET", "/orders.csv", ""},
	} {
		r := a.do(c.method, c.path, c.body)
		checkProblem(t, r, 500, "", c.path)
		for _, secret := range []string{"pq", "password", "store", "comptoir"} {
			if strings.Contains(r.body, secret) {
				t.Errorf("%s %s : %q fuit dans %q", c.method, c.path, secret, r.body)
			}
		}
	}
	ls := a.lines("request failed")
	if len(ls) != 4 {
		t.Fatalf("%d lignes « request failed », want 4 : %s", len(ls), a.logs.String())
	}
	for _, l := range ls {
		e, _ := l["error"].(string)
		if l["level"] != "ERROR" || !strings.Contains(e, "pq: password") || l["status"] != 500.0 || l["method"] == nil || l["path"] == nil || l["request_id"] == nil {
			t.Errorf("ligne d'erreur incomplète : %v (il faut level ERROR, error complète, status, method, path et le contexte de la requête)", l)
		}
	}
}

func TestPanicGivesProblemAndLogs(t *testing.T) {
	a := newApp(t)
	r := a.do("GET", "/orders/2/invoice", "")
	checkProblem(t, r, 500, "", "/orders/2/invoice")
	id := r.header.Get("X-Request-Id")
	ok := a.do("GET", "/orders/1/invoice", "")
	if ok.status != 200 || ok.body != "Invoice #1 for Ana: 1 x mug\n" {
		t.Errorf("facture 1 : %d %q", ok.status, ok.body)
	}
	ps := a.lines("panic")
	if len(ps) != 1 || ps[0]["request_id"] != id {
		t.Errorf("ligne panic : %v ; want une ligne avec request_id %q", ps, id)
	}
	var access map[string]any
	for _, l := range a.lines("request") {
		if l["request_id"] == id {
			access = l
		}
	}
	if access == nil {
		t.Fatalf("pas de ligne d'accès avec request_id %q : %s", id, a.logs.String())
	}
	if access["status"] != 500.0 || access["route"] != "GET /orders/{id}/invoice" || access["aborted"] != nil {
		t.Errorf("ligne d'accès de la panique : %v ; want status 500, route GET /orders/{id}/invoice, sans aborted", access)
	}
}

func TestAccessLogEveryRequest(t *testing.T) {
	a := newApp(t)
	var ids []string
	for _, p := range []string{"/orders/1", "/orders/99", "/nope"} {
		ids = append(ids, a.do("GET", p, "").header.Get("X-Request-Id"))
	}
	ls := a.lines("request")
	if len(ls) != 3 {
		t.Fatalf("%d lignes d'accès, want 3 : %s", len(ls), a.logs.String())
	}
	want := []struct {
		route  string
		status float64
	}{{"GET /orders/{id}", 200}, {"GET /orders/{id}", 404}, {"unmatched", 404}}
	for i, l := range ls {
		if l["request_id"] != ids[i] || l["route"] != want[i].route || l["status"] != want[i].status {
			t.Errorf("ligne %d : %v ; want request_id %q route %q status %v", i, l, ids[i], want[i].route, want[i].status)
		}
	}
}

func TestExport(t *testing.T) {
	a := newApp(t)
	r := a.do("GET", "/orders.csv", "")
	if r.status != 200 || r.header.Get("Content-Type") != "text/csv; charset=utf-8" || r.body != "id,sku,qty,status\n1,mug,1,placed\n2,tee,1,placed\n" {
		t.Errorf("export : %d %q %q", r.status, r.header.Get("Content-Type"), r.body)
	}
	if strings.Contains(a.logs.String(), `"level":"ERROR"`) {
		t.Errorf("export sans erreur, mais le journal contient : %s", a.logs.String())
	}

	a.store.FailExportAfter(1)
	r = a.do("GET", "/orders.csv", "")
	if r.status != 200 || r.body != "id,sku,qty,status\n1,mug,1,placed\n" {
		t.Errorf("export interrompu : %d %q ; rien ne doit suivre la dernière ligne", r.status, r.body)
	}
	ls := a.lines("error after response started")
	if len(ls) != 1 || !strings.Contains(ls[0]["error"].(string), "connection reset") || ls[0]["request_id"] != r.header.Get("X-Request-Id") {
		t.Errorf("lignes « error after response started » : %v", ls)
	}
}
