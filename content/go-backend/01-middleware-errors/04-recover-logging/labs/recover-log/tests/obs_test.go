package obs_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"comptoir/obs"
)

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }
func (s *syncBuf) String() string              { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

func (s *syncBuf) lines(t *testing.T, msg string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(s.String()), "\n") {
		if l == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("ligne %q : %v", l, err)
		}
		if m["msg"] == msg {
			out = append(out, m)
		}
	}
	return out
}

type env struct {
	url    string
	logs   *syncBuf
	server *syncBuf
}

func start(t *testing.T, h func(*slog.Logger) http.Handler) env {
	t.Helper()
	logs, server := &syncBuf{}, &syncBuf{}
	srv := httptest.NewUnstartedServer(h(slog.New(slog.NewJSONHandler(logs, nil))))
	srv.Config.ErrorLog = log.New(server, "", 0)
	srv.Start()
	t.Cleanup(srv.Close)
	return env{srv.URL, logs, server}
}

var client = &http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 5 * time.Second}

func get(t *testing.T, url string) (*http.Response, string, error) {
	t.Helper()
	resp, err := client.Get(url)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return resp, string(b), err
}

func routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ok", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "fine") })
	mux.HandleFunc("GET /early/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Set-Cookie", "session=abc")
		w.Header().Set("Content-Type", "application/json")
		var m map[string]int
		m["boom"]++
	})
	mux.HandleFunc("GET /late", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "id,item\n1,café\n")
		panic("export broke")
	})
	mux.HandleFunc("GET /abort", func(w http.ResponseWriter, r *http.Request) {
		panic(http.ErrAbortHandler)
	})
	return mux
}

func tagged(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", "r-1")
		next.ServeHTTP(w, r)
	})
}

func TestRecoverEarlyPanic(t *testing.T) {
	e := start(t, func(l *slog.Logger) http.Handler { return tagged(obs.Recover(l)(routes())) })
	resp, body, err := get(t, e.url+"/early/7")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 500 || body != "internal error\n" {
		t.Errorf("panique avant écriture : %d %q, want 500 \"internal error\"", resp.StatusCode, body)
	}
	if resp.Header.Get("Set-Cookie") != "" || resp.Header.Get("Content-Type") != "text/plain; charset=utf-8" {
		t.Errorf("en-têtes du handler restés sur le 500 : Set-Cookie=%q Content-Type=%q", resp.Header.Get("Set-Cookie"), resp.Header.Get("Content-Type"))
	}
	if resp.Header.Get("X-Request-Id") != "r-1" {
		t.Error("les en-têtes posés avant Recover (X-Request-Id) doivent rester")
	}
	ls := e.logs.lines(t, "panic")
	if len(ls) != 1 {
		t.Fatalf("lignes « panic » = %d, want 1 : %s", len(ls), e.logs.String())
	}
	l := ls[0]
	stack, _ := l["stack"].(string)
	if l["level"] != "ERROR" || !strings.Contains(l["panic"].(string), "nil map") || l["path"] != "/early/7" || !strings.Contains(stack, "goroutine") {
		t.Errorf("ligne panic = level %v panic %v path %v, pile de %d octets", l["level"], l["panic"], l["path"], len(stack))
	}
	if s := e.server.String(); s != "" {
		t.Errorf("journal du serveur : %q", s)
	}
}

func TestRecoverLatePanicAborts(t *testing.T) {
	e := start(t, func(l *slog.Logger) http.Handler { return obs.Recover(l)(routes()) })
	_, body, err := get(t, e.url+"/late")
	if err == nil {
		t.Errorf("panique après écriture : le client a reçu une réponse complète %q ; la connexion doit être coupée", body)
	}
	if strings.Contains(body, "internal error") {
		t.Errorf("message d'erreur collé au CSV : %q", body)
	}
	if n := len(e.logs.lines(t, "panic")); n != 1 {
		t.Errorf("lignes « panic » = %d, want 1", n)
	}
	if s := e.server.String(); strings.Contains(s, "superfluous") || strings.Contains(s, "panic serving") {
		t.Errorf("journal du serveur : %q ; ErrAbortHandler coupe sans trace", s)
	}
}

func TestRecoverPassesAbort(t *testing.T) {
	e := start(t, func(l *slog.Logger) http.Handler { return obs.Recover(l)(routes()) })
	if _, _, err := get(t, e.url+"/abort"); err == nil {
		t.Error("panic(http.ErrAbortHandler) doit couper la connexion")
	}
	if n := len(e.logs.lines(t, "panic")); n != 0 {
		t.Errorf("ErrAbortHandler est une interruption voulue : %d lignes « panic »", n)
	}
}

func TestAccessLog(t *testing.T) {
	e := start(t, func(l *slog.Logger) http.Handler { return obs.AccessLog(l)(obs.Recover(l)(routes())) })
	get(t, e.url+"/ok")
	get(t, e.url+"/early/7")
	get(t, e.url+"/nope")
	get(t, e.url+"/late")
	time.Sleep(50 * time.Millisecond)
	ls := e.logs.lines(t, "request")
	if len(ls) != 4 {
		t.Fatalf("%d lignes « request », want 4 : %s", len(ls), e.logs.String())
	}
	byRoute := map[string]map[string]any{}
	for _, l := range ls {
		byRoute[l["route"].(string)] = l
	}
	check := func(route string, status float64, level string, bytes float64, aborted bool) {
		t.Helper()
		l := byRoute[route]
		if l == nil {
			t.Errorf("pas de ligne pour la route %q : %v", route, ls)
			return
		}
		_, ab := l["aborted"]
		if l["status"] != status || l["level"] != level || l["bytes"] != bytes || ab != aborted || l["method"] != "GET" {
			t.Errorf("%s : %v ; want status %v level %s bytes %v aborted %v", route, l, status, level, bytes, aborted)
		}
		if _, ok := l["duration"]; !ok {
			t.Errorf("%s : pas de duration", route)
		}
	}
	check("GET /ok", 200, "INFO", 4, false)
	check("GET /early/{id}", 500, "ERROR", 15, false)
	check("unmatched", 404, "INFO", 19, false)
	check("GET /late", 200, "INFO", 16, true)
}

func TestAccessLogWithoutRecover(t *testing.T) {
	e := start(t, func(l *slog.Logger) http.Handler { return obs.AccessLog(l)(routes()) })
	get(t, e.url+"/abort")
	time.Sleep(50 * time.Millisecond)
	ls := e.logs.lines(t, "request")
	if len(ls) != 1 || ls[0]["aborted"] != true || ls[0]["route"] != "GET /abort" {
		t.Errorf("requête interrompue sans Recover : %v ; want une ligne aborted=true (defer)", ls)
	}
}
