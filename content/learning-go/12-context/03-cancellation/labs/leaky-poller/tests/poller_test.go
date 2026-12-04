package lab

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
	"time"
)

func five(ctx context.Context) ([]string, error) {
	return []string{"j1", "j2", "j3", "j4", "j5"}, nil
}

func waitGoroutines(t *testing.T, want int) int {
	t.Helper()
	deadline := time.Now().Add(500 * time.Millisecond)
	for {
		n := runtime.NumGoroutine()
		if n <= want || time.Now().After(deadline) {
			return n
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestStartDelivers(t *testing.T) {
	p := &Poller{Source: five, Interval: 10 * time.Millisecond}
	ids, stop := p.Start(context.Background())
	defer stop()
	for i := range 8 { // deux tours de la boucle
		select {
		case id, ok := <-ids:
			if !ok {
				t.Fatalf("le canal s'est fermé après %d identifiants : le poller s'est arrêté tout seul (que fait un defer dans Start ?)", i)
			}
			if id == "" {
				t.Fatal("identifiant vide")
			}
		case <-time.After(time.Second):
			t.Fatal("aucun identifiant reçu")
		}
	}
}

func TestStopDoesNotLeak(t *testing.T) {
	before := runtime.NumGoroutine()
	for range 10 {
		p := &Poller{Source: five, Interval: time.Millisecond}
		ids, stop := p.Start(context.Background())
		<-ids // le consommateur lit un seul identifiant, puis s'en va
		stop()
	}
	if after := waitGoroutines(t, before); after > before {
		t.Errorf("%d goroutines avant, %d après stop : la boucle reste bloquée sur un envoi que personne ne lira", before, after)
	}
}

func TestDrainStopsOnCancel(t *testing.T) {
	in := make(chan string) // personne n'y écrira, personne ne le fermera
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	done := make(chan struct{})
	go func() {
		Drain(ctx, in, func(string) {})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Drain ne s'arrête pas quand ctx est annulé")
	}
	got := []string{}
	in2 := make(chan string, 2)
	in2 <- "a"
	in2 <- "b"
	close(in2)
	Drain(context.Background(), in2, func(s string) { got = append(got, s) })
	if len(got) != 2 {
		t.Errorf("Drain a traité %v, attendu [a b]", got)
	}
}

func TestFetchStopped(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ok" {
			w.Write([]byte(`["j1","j2"]`))
			return
		}
		<-r.Context().Done()
	}))
	defer srv.Close()
	ids, err := Fetch(context.Background(), srv.Client(), srv.URL+"/ok")
	if err != nil || len(ids) != 2 {
		t.Fatalf("Fetch = %v, %v", ids, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	_, err = Fetch(ctx, srv.Client(), srv.URL+"/slow")
	if !errors.Is(err, ErrStopped) {
		t.Errorf("Fetch annulé : err = %v (%T) ; attendu une erreur qui enveloppe ErrStopped. Regarde le type de l'erreur renvoyée par Do", err, err)
	}
}
