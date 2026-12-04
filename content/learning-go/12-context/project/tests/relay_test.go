package lab

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

// syncBuf est un tampon de journal sûr en concurrence.
type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func logger(buf io.Writer) *slog.Logger {
	return slog.New(ContextHandler{slog.NewJSONHandler(buf, nil)})
}

func within(t *testing.T, d time.Duration, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("%s n'a pas rendu la main après %v", what, d)
	}
}

func handler(ctx context.Context, j Job) error {
	switch j.ID {
	case "fail":
		return errors.New("smtp down")
	case "slow", "hang":
		<-ctx.Done()
		return ctx.Err()
	}
	return nil
}

func TestM1PoolRunsJobs(t *testing.T) {
	var logs syncBuf
	p := &Pool{Workers: 3, DefaultTimeout: 100 * time.Millisecond, Handle: handler, Log: logger(&logs)}
	jobs := make(chan Job, 10)
	out := make(chan Outcome, 10)
	for _, id := range []string{"a", "b", "fail", "slow", "c"} {
		jobs <- Job{ID: id}
	}
	jobs <- Job{ID: "hang", Timeout: 30 * time.Millisecond}
	close(jobs)
	var err error
	within(t, 2*time.Second, "Run", func() { err = p.Run(context.Background(), jobs, out) })
	if err != nil {
		t.Fatalf("Run = %v, attendu nil quand la file est fermée", err)
	}
	close(out)
	got := map[string]error{}
	for o := range out {
		got[o.ID] = o.Err
	}
	if len(got) != 6 {
		t.Fatalf("%d résultats, attendu 6 : %v", len(got), got)
	}
	for _, id := range []string{"a", "b", "c"} {
		if got[id] != nil {
			t.Errorf("%s : %v", id, got[id])
		}
	}
	if got["fail"] == nil || got["fail"].Error() != "smtp down" {
		t.Errorf("fail : %v, attendu l'erreur du handler telle quelle", got["fail"])
	}
	for _, id := range []string{"slow", "hang"} {
		if !errors.Is(got[id], ErrJobTimeout) || !strings.HasPrefix(got[id].Error(), "job "+id+": ") {
			t.Errorf("%s : %v ; attendu « job %s: … » qui enveloppe ErrJobTimeout", id, got[id], id)
		}
	}
	if n := strings.Count(logs.String(), `"msg":"job done"`); n != 6 {
		t.Errorf("%d lignes « job done », attendu 6", n)
	}
}

func TestM1PoolStopsOnCancel(t *testing.T) {
	before := runtime.NumGoroutine()
	var logs syncBuf
	p := &Pool{Workers: 4, DefaultTimeout: time.Hour, Handle: handler, Log: logger(&logs)}
	jobs := make(chan Job)    // jamais fermé
	out := make(chan Outcome) // jamais lu
	ctx, cancel := context.WithCancelCause(context.Background())
	go func() {
		jobs <- Job{ID: "hang"}
		jobs <- Job{ID: "a"}
		time.Sleep(30 * time.Millisecond)
		cancel(errors.New("deploy"))
	}()
	var err error
	within(t, time.Second, "Run après annulation", func() { err = p.Run(ctx, jobs, out) })
	if err == nil || err.Error() != "deploy" {
		t.Errorf("Run = %v, attendu la cause de l'annulation (deploy)", err)
	}
	time.Sleep(20 * time.Millisecond)
	if after := runtime.NumGoroutine(); after > before+1 {
		t.Errorf("%d goroutines avant, %d après Run : un envoi sur out ou une lecture de jobs ne surveille pas ctx", before, after)
	}
}

func TestM2GracefulShutdown(t *testing.T) {
	started := make(chan struct{}, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		select {
		case <-time.After(150 * time.Millisecond):
			w.Write([]byte("done"))
		case <-r.Context().Done():
			http.Error(w, "cancelled", 503)
		}
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() { served <- Serve(ctx, &http.Server{Handler: mux}, ln, time.Second) }()

	resc := make(chan string, 1)
	go func() {
		res, err := http.Get("http://" + ln.Addr().String() + "/slow")
		if err != nil {
			resc <- "error: " + err.Error()
			return
		}
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
		resc <- string(b)
	}()
	<-started
	stop() // le signal d'arrêt arrive pendant la requête
	if got := <-resc; got != "done" {
		t.Errorf("requête en cours au signal d'arrêt : %q, attendu \"done\" : elle doit pouvoir finir pendant le délai de grâce", got)
	}
	select {
	case err := <-served:
		if err != nil {
			t.Errorf("Serve = %v, attendu nil après un arrêt propre", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Serve ne rend pas la main")
	}
	if _, err := http.Get("http://" + ln.Addr().String() + "/slow"); err == nil {
		t.Error("le serveur accepte encore des requêtes après l'arrêt")
	}
}

func TestM2ForcedShutdown(t *testing.T) {
	started := make(chan struct{}, 1)
	cause := make(chan error, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/hang", func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		<-r.Context().Done()
		cause <- context.Cause(r.Context())
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	type k struct{}
	ctx, stop := context.WithCancel(context.WithValue(context.Background(), k{}, "app"))
	served := make(chan error, 1)
	srv := &http.Server{Handler: mux}
	go func() { served <- Serve(ctx, srv, ln, 100*time.Millisecond) }()
	go http.Get("http://" + ln.Addr().String() + "/hang")
	<-started
	start := time.Now()
	stop()
	select {
	case err := <-served:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Serve = %v, attendu une erreur qui enveloppe context.DeadlineExceeded", err)
		}
		if d := time.Since(start); d < 80*time.Millisecond || d > time.Second {
			t.Errorf("Serve a rendu la main après %v, attendu environ le délai de grâce (100ms)", d.Round(time.Millisecond))
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Serve ne rend pas la main après le délai de grâce")
	}
	select {
	case c := <-cause:
		if c != ErrShutdown {
			t.Errorf("cause vue par la requête bloquée : %v, attendu ErrShutdown", c)
		}
	case <-time.After(time.Second):
		t.Fatal("la requête bloquée n'a jamais vu son contexte annulé")
	}
	if srv.BaseContext == nil || srv.BaseContext(ln).Value(k{}) != "app" {
		t.Error("le contexte des requêtes doit garder les valeurs de ctx (BaseContext)")
	}
}

func TestM3EnqueueKeepsRequestID(t *testing.T) {
	q := make(chan Job, 1)
	api := &API{Queue: q, NewID: func() string { return "gen-1" }}
	h := http.HandlerFunc(api.Enqueue)

	req := httptest.NewRequest("POST", "/jobs", strings.NewReader(`{"id":"j1","timeout_ms":250}`))
	req.Header.Set("X-Request-Id", "lb-5")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted || rec.Header().Get("X-Request-Id") != "lb-5" {
		t.Fatalf("POST /jobs : %d, X-Request-Id %q", rec.Code, rec.Header().Get("X-Request-Id"))
	}
	if j := <-q; j != (Job{ID: "j1", Timeout: 250 * time.Millisecond, RequestID: "lb-5"}) {
		t.Errorf("job en file = %+v", j)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/jobs", strings.NewReader(`{"id":"j2"}`)))
	if j := <-q; rec.Code != 202 || j.RequestID != "gen-1" {
		t.Errorf("sans en-tête : statut %d, RequestID %q, attendu gen-1", rec.Code, j.RequestID)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/jobs", strings.NewReader(`{"name":"x"}`)))
	if rec.Code != 400 {
		t.Errorf("corps sans id : statut %d, attendu 400", rec.Code)
	}
}

func TestM3EnqueueFullQueue(t *testing.T) {
	q := make(chan Job, 1)
	q <- Job{ID: "busy"}
	api := &API{Queue: q, NewID: func() string { return "x" }}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	req := httptest.NewRequest("POST", "/jobs", strings.NewReader(`{"id":"j9"}`)).WithContext(ctx)
	rec := httptest.NewRecorder()
	within(t, time.Second, "Enqueue sur une file pleine", func() { api.Enqueue(rec, req) })
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("file pleine et requête terminée : statut %d, attendu 503", rec.Code)
	}
	if len(q) != 1 || (<-q).ID != "busy" {
		t.Error("le job ne doit pas avoir été ajouté")
	}
}

func TestM3WorkerLogsRequestID(t *testing.T) {
	var logs syncBuf
	var seen []string
	var mu sync.Mutex
	p := &Pool{Workers: 2, DefaultTimeout: time.Second, Log: logger(&logs), Handle: func(ctx context.Context, j Job) error {
		id, _ := RequestIDFromContext(ctx)
		mu.Lock()
		seen = append(seen, j.ID+"="+id)
		mu.Unlock()
		return nil
	}}
	jobs := make(chan Job, 3)
	jobs <- Job{ID: "a", RequestID: "r-1"}
	jobs <- Job{ID: "b", RequestID: "r-2"}
	jobs <- Job{ID: "c"}
	close(jobs)
	out := make(chan Outcome, 3)
	within(t, time.Second, "Run", func() { p.Run(context.Background(), jobs, out) })
	sort.Strings(seen)
	if strings.Join(seen, " ") != "a=r-1 b=r-2 c=" {
		t.Errorf("identifiants vus par le handler : %v ; attendu a=r-1 b=r-2 c= : le contexte du job doit porter son RequestID", seen)
	}
	for _, want := range []string{`"job":"a","duration"`, `"request_id":"r-1"`, `"request_id":"r-2"`} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("journal sans %s :\n%s", want, logs.String())
		}
	}
	for _, l := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		if strings.Contains(l, `"job":"c"`) && strings.Contains(l, "request_id") {
			t.Errorf("le job c n'a pas d'identifiant, sa ligne ne doit pas en avoir : %s", l)
		}
	}
}
