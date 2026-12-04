package lab

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

var errBoom = errors.New("boom")

// within lance f et échoue si f ne rend pas la main avant d.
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
		t.Fatalf("%s n'a pas rendu la main après %v : la première erreur doit annuler les autres appels", what, d)
	}
}

// slowFetch attend d, ou l'annulation, et compte les appels simultanés.
func slowFetch(d time.Duration, failOn string, running, peak, cancelled *atomic.Int64) func(context.Context, string) (Job, error) {
	return func(ctx context.Context, id string) (Job, error) {
		n := running.Add(1)
		defer running.Add(-1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		if id == failOn {
			time.Sleep(20 * time.Millisecond)
			return Job{}, fmt.Errorf("fetch %s: %w", id, errBoom)
		}
		select {
		case <-time.After(d):
			return Job{ID: id}, nil
		case <-ctx.Done():
			cancelled.Add(1)
			return Job{}, ctx.Err()
		}
	}
}

func TestFetchAllOrderAndLimit(t *testing.T) {
	var running, peak, cancelled atomic.Int64
	ids := []string{"j1", "j2", "j3", "j4", "j5", "j6", "j7"}
	start := time.Now()
	jobs, err := FetchAll(context.Background(), ids, slowFetch(50*time.Millisecond, "", &running, &peak, &cancelled))
	if err != nil {
		t.Fatal(err)
	}
	for i, j := range jobs {
		if j.ID != ids[i] {
			t.Fatalf("jobs = %v, attendu l'ordre de ids", jobs)
		}
	}
	if len(jobs) != len(ids) {
		t.Fatalf("%d jobs", len(jobs))
	}
	if p := peak.Load(); p != 3 {
		t.Errorf("au plus %d appels simultanés, attendu exactement 3 (limite de 3, et du parallélisme)", p)
	}
	if d := time.Since(start); d > 400*time.Millisecond {
		t.Errorf("FetchAll a pris %v : les appels doivent tourner en parallèle", d.Round(time.Millisecond))
	}
}

func TestFirstErrorCancels(t *testing.T) {
	var running, peak, cancelled atomic.Int64
	ids := []string{"j1", "j2", "bad", "j4"}
	var err error
	within(t, time.Second, "FetchAll", func() {
		_, err = FetchAll(context.Background(), ids, slowFetch(5*time.Second, "bad", &running, &peak, &cancelled))
	})
	if !errors.Is(err, errBoom) {
		t.Fatalf("err = %v ; attendu la première erreur (fetch bad: boom), pas une erreur d'annulation", err)
	}
	if cancelled.Load() < 2 {
		t.Errorf("%d appels ont vu l'annulation, attendu au moins 2", cancelled.Load())
	}
}

func TestGroupCause(t *testing.T) {
	g, ctx := WithContext(context.Background())
	g.Go(func() error { return errBoom })
	g.Go(func() error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
			return errors.New("jamais annulé")
		}
	})
	if err := g.Wait(); err != errBoom {
		t.Fatalf("Wait = %v, attendu errBoom", err)
	}
	if c := context.Cause(ctx); c != errBoom {
		t.Errorf("context.Cause(ctx) = %v, attendu errBoom : annule avec WithCancelCause", c)
	}

	g, ctx = WithContext(context.Background())
	g.Go(func() error { return nil })
	if err := g.Wait(); err != nil {
		t.Fatalf("Wait = %v", err)
	}
	if ctx.Err() == nil {
		t.Error("le contexte doit être annulé au retour de Wait, même sans erreur")
	}

	parent, cancel := context.WithCancel(context.Background())
	g, ctx = WithContext(parent)
	g.Go(func() error {
		select {
		case <-ctx.Done():
			return context.Cause(ctx)
		case <-time.After(2 * time.Second):
			return errors.New("jamais annulé")
		}
	})
	cancel()
	if err := g.Wait(); !errors.Is(err, context.Canceled) {
		t.Errorf("annulation du parent : Wait = %v", err)
	}
}

func TestNoLeak(t *testing.T) {
	before := runtime.NumGoroutine()
	var running, peak, cancelled atomic.Int64
	within(t, 2*time.Second, "FetchAll", func() {
		for range 20 {
			FetchAll(context.Background(), []string{"a", "bad", "c", "d", "e"}, slowFetch(time.Hour, "bad", &running, &peak, &cancelled))
		}
	})
	time.Sleep(50 * time.Millisecond)
	if after := runtime.NumGoroutine(); after > before+2 {
		t.Errorf("%d goroutines avant, %d après : des appels n'ont pas été annulés", before, after)
	}
}
