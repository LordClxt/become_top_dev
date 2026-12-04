package lab

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type traceKey struct{}

// slowStore attend delay, ou l'annulation de ctx, et note ce qu'il a vu.
type slowStore struct {
	delay     time.Duration
	sawTrace  atomic.Value
	cancelled atomic.Bool
}

func (s *slowStore) Find(ctx context.Context, id string) (Job, error) {
	if v, ok := ctx.Value(traceKey{}).(string); ok {
		s.sawTrace.Store(v)
	}
	select {
	case <-time.After(s.delay):
	case <-ctx.Done():
		s.cancelled.Store(true)
		return Job{}, ctx.Err()
	}
	if id == "missing" {
		return Job{}, ErrNotFound
	}
	return Job{ID: id, Kind: "email"}, nil
}

func remote(t *testing.T, delay time.Duration) (*httptest.Server, *atomic.Value) {
	var sawTrace atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawTrace.Store(r.Header.Get("X-Trace"))
		select {
		case <-time.After(delay):
			w.WriteHeader(http.StatusAccepted)
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &sawTrace
}

func TestRetryOK(t *testing.T) {
	srv, _ := remote(t, 0)
	s := Service{Store: &slowStore{}, Notifier: Notifier{Client: &http.Client{Timeout: 5 * time.Second}, URL: srv.URL}}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("POST", "/jobs/j1/retry", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("statut %d, attendu 204 : %s", rec.Code, rec.Body)
	}
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("POST", "/jobs/missing/retry", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("job inconnu : statut %d, attendu 404", rec.Code)
	}
}

func TestStoreSeesRequestContext(t *testing.T) {
	srv, _ := remote(t, 0)
	store := &slowStore{}
	s := Service{Store: store, Notifier: Notifier{Client: &http.Client{Timeout: 5 * time.Second}, URL: srv.URL}}
	req := httptest.NewRequest("POST", "/jobs/j1/retry", nil)
	req = req.WithContext(context.WithValue(req.Context(), traceKey{}, "trace-42"))
	s.Handler().ServeHTTP(httptest.NewRecorder(), req)
	if got, _ := store.sawTrace.Load().(string); got != "trace-42" {
		t.Fatalf("le Store n'a pas reçu le contexte de la requête (valeur vue : %q) : passe r.Context() à Retry, puis ctx à Find", got)
	}
}

func TestCancelStopsStore(t *testing.T) {
	srv, _ := remote(t, 0)
	store := &slowStore{delay: 5 * time.Second}
	s := Service{Store: store, Notifier: Notifier{Client: &http.Client{Timeout: 5 * time.Second}, URL: srv.URL}}
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	req := httptest.NewRequest("POST", "/jobs/j1/retry", nil).WithContext(ctx)
	rec := httptest.NewRecorder()
	start := time.Now()
	s.Handler().ServeHTTP(rec, req)
	if d := time.Since(start); d > time.Second {
		t.Fatalf("le handler a mis %v après l'annulation de la requête : le Store n'a pas reçu son contexte", d.Round(time.Millisecond))
	}
	if !store.cancelled.Load() {
		t.Error("le Store n'a pas vu l'annulation")
	}
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("requête annulée : statut %d, attendu 503", rec.Code)
	}
}

func TestCancelStopsNotify(t *testing.T) {
	srv, _ := remote(t, 5*time.Second)
	n := Notifier{Client: &http.Client{}, URL: srv.URL}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := n.Notify(ctx, Job{ID: "j1"})
	if d := time.Since(start); d > time.Second {
		t.Fatalf("Notify a attendu %v malgré un contexte de 100 ms : construis la requête avec http.NewRequestWithContext", d.Round(time.Millisecond))
	}
	if !errors.Is(err, context.DeadlineExceeded) || !strings.HasPrefix(err.Error(), "notify j1: ") {
		t.Errorf("err = %v ; attendu une erreur « notify j1: … » qui enveloppe context.DeadlineExceeded", err)
	}
}
