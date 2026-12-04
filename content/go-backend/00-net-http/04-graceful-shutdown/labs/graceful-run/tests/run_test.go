package server_test

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"comptoir/server"
)

type result struct {
	err error
	at  time.Duration
}

func start(t *testing.T, h http.Handler, grace time.Duration) (string, context.CancelFunc, <-chan result, time.Time) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	done := make(chan result, 1)
	t0 := time.Now()
	go func() {
		err := server.Run(ctx, &http.Server{Handler: h}, ln, grace)
		done <- result{err, time.Since(t0)}
	}()
	return "http://" + ln.Addr().String(), cancel, done, t0
}

func client() *http.Client {
	return &http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 5 * time.Second}
}

func wait(t *testing.T, done <-chan result) result {
	t.Helper()
	select {
	case r := <-done:
		return r
	case <-time.After(5 * time.Second):
		t.Fatal("Run n'a pas rendu la main en 5 s")
		return result{}
	}
}

func TestCleanShutdownWaitsForInFlight(t *testing.T) {
	var finished atomic.Int64
	started := make(chan struct{})
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		time.Sleep(400 * time.Millisecond)
		io.WriteString(w, "commande enregistrée")
		finished.Store(time.Now().UnixNano())
	})
	url, cancel, done, _ := start(t, h, 2*time.Second)

	type resp struct {
		status int
		body   string
		err    error
	}
	got := make(chan resp, 1)
	go func() {
		r, err := client().Get(url)
		if err != nil {
			got <- resp{err: err}
			return
		}
		b, _ := io.ReadAll(r.Body)
		r.Body.Close()
		got <- resp{r.StatusCode, string(b), nil}
	}()
	<-started
	cancel()

	time.Sleep(100 * time.Millisecond)
	if _, err := client().Get(url); err == nil {
		t.Error("une nouvelle connexion est acceptée après le début de l'arrêt")
	}

	r := wait(t, done)
	if r.err != nil {
		t.Errorf("arrêt propre : Run = %v, want nil (http.ErrServerClosed n'est pas une erreur ici)", r.err)
	}
	if f := finished.Load(); f == 0 || time.Now().UnixNano() < f {
		t.Error("Run a rendu la main avant la fin de la requête en cours : main se serait terminé et l'aurait coupée")
	}
	c := <-got
	if c.err != nil || c.status != 200 || c.body != "commande enregistrée" {
		t.Errorf("requête en cours : %d %q %v, want 200 \"commande enregistrée\"", c.status, c.body, c.err)
	}
}

func TestIdleServerStopsQuickly(t *testing.T) {
	_, cancel, done, _ := start(t, http.NotFoundHandler(), 2*time.Second)
	time.Sleep(50 * time.Millisecond)
	cancel()
	r := wait(t, done)
	if r.err != nil {
		t.Errorf("Run = %v, want nil", r.err)
	}
	if r.at > time.Second {
		t.Errorf("serveur inactif arrêté en %v, want moins d'une seconde", r.at)
	}
}

func TestForcedShutdownCancelsRequests(t *testing.T) {
	cause := make(chan error, 1)
	started := make(chan struct{})
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-r.Context().Done():
			cause <- context.Cause(r.Context())
		case <-time.After(10 * time.Second):
			cause <- nil
		}
	})
	url, cancel, done, t0 := start(t, h, 300*time.Millisecond)
	go client().Get(url)
	<-started
	cancelAt := time.Since(t0)
	cancel()

	r := wait(t, done)
	if !errors.Is(r.err, context.DeadlineExceeded) {
		t.Errorf("délai de grâce dépassé : Run = %v, want une erreur qui enveloppe context.DeadlineExceeded", r.err)
	}
	if d := r.at - cancelAt; d < 250*time.Millisecond || d > 2*time.Second {
		t.Errorf("Run a rendu la main %v après l'annulation, want environ le délai de grâce (300 ms)", d)
	}
	select {
	case c := <-cause:
		if !errors.Is(c, server.ErrShutdown) {
			t.Errorf("cause d'annulation vue par le handler = %v, want server.ErrShutdown", c)
		}
	case <-time.After(2 * time.Second):
		t.Error("le contexte de la requête restante n'a pas été annulé")
	}
}

func TestServeErrorIsReturned(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ln.Close()
	errc := make(chan error, 1)
	go func() { errc <- server.Run(context.Background(), &http.Server{}, ln, time.Second) }()
	select {
	case err := <-errc:
		if err == nil || errors.Is(err, http.ErrServerClosed) {
			t.Errorf("listener fermé : Run = %v, want l'erreur de Serve", err)
		}
	case <-time.After(2 * time.Second):
		t.Error("Run attend ctx alors que Serve a échoué")
	}
}
