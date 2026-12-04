package lab

import (
	"context"
	"errors"
	"testing"
	"time"
)

func near(got, want time.Duration) bool {
	d := got - want
	return d > -50*time.Millisecond && d < 50*time.Millisecond
}

func TestRemaining(t *testing.T) {
	if _, ok := Remaining(context.Background()); ok {
		t.Error("Background n'a pas d'échéance")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if d, ok := Remaining(ctx); !ok || !near(d, 2*time.Second) {
		t.Errorf("Remaining = %v, %v ; attendu environ 2s, true", d, ok)
	}
}

func TestReserveDeadlines(t *testing.T) {
	// Sans échéance parente : max.
	c, cancel, err := Reserve(context.Background(), time.Second, 300*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if d, ok := Remaining(c); !ok || !near(d, 300*time.Millisecond) {
		t.Errorf("sans parent : reste %v, attendu environ 300ms", d)
	}
	cancel()

	// Parent à 2s, on garde 500ms : l'enfant a 1,5s, même si max vaut 10s.
	parent, pc := context.WithTimeout(context.Background(), 2*time.Second)
	defer pc()
	c, cancel, err = Reserve(parent, 500*time.Millisecond, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if d, _ := Remaining(c); !near(d, 1500*time.Millisecond) {
		t.Errorf("parent 2s, keep 500ms : reste %v, attendu environ 1,5s", d)
	}
	cancel()

	// max plus court que le budget : max gagne.
	c, cancel, _ = Reserve(parent, 500*time.Millisecond, 200*time.Millisecond)
	if d, _ := Remaining(c); !near(d, 200*time.Millisecond) {
		t.Errorf("max 200ms : reste %v", d)
	}
	cancel()

	// Plus assez de temps.
	short, sc := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer sc()
	c, cancel, err = Reserve(short, 500*time.Millisecond, time.Second)
	if !errors.Is(err, ErrNoTime) || c != nil || cancel != nil {
		t.Errorf("parent 100ms, keep 500ms : Reserve = %v, %v, %v ; attendu nil, nil, ErrNoTime", c, cancel != nil, err)
	}
}

func TestReserveCause(t *testing.T) {
	parent, pc := context.WithTimeout(context.Background(), time.Second)
	defer pc()
	c, cancel, err := Reserve(parent, 900*time.Millisecond, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	select {
	case <-c.Done():
	case <-time.After(time.Second):
		t.Fatal("l'enfant n'a pas expiré")
	}
	if parent.Err() != nil {
		t.Fatal("le parent ne devrait pas encore avoir expiré")
	}
	if !errors.Is(c.Err(), context.DeadlineExceeded) {
		t.Errorf("Err = %v, attendu context.DeadlineExceeded", c.Err())
	}
	if context.Cause(c) != ErrBudget {
		t.Errorf("Cause = %v, attendu ErrBudget : utilise context.WithDeadlineCause", context.Cause(c))
	}
}

func TestScoreStops(t *testing.T) {
	items := make([]int, 100_000)
	for i := range items {
		items[i] = i
	}
	slow := func(x int) int {
		time.Sleep(50 * time.Microsecond)
		return x % 7
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	sum, n, err := Score(ctx, items, slow)
	if d := time.Since(start); d > 500*time.Millisecond {
		t.Fatalf("Score a tourné %v avec un contexte de 50ms : vérifie context.Cause régulièrement", d.Round(time.Millisecond))
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v", err)
	}
	if n <= 0 || n >= len(items) || n%64 != 0 {
		t.Errorf("n = %d ; attendu un multiple de 64 entre 0 et %d", n, len(items))
	}
	want := 0
	for _, x := range items[:n] {
		want += x % 7
	}
	if sum != want {
		t.Errorf("somme partielle = %d, attendu %d pour les %d premiers éléments", sum, want, n)
	}

	sum, n, err = Score(context.Background(), []int{1, 2, 3}, func(x int) int { return x * 10 })
	if sum != 60 || n != 3 || err != nil {
		t.Errorf("Score complet = %d, %d, %v", sum, n, err)
	}
	done, dc := context.WithCancelCause(context.Background())
	dc(errors.New("shutdown"))
	if _, n, err := Score(done, []int{1, 2}, func(x int) int { return x }); n != 0 || err == nil || err.Error() != "shutdown" {
		t.Errorf("contexte déjà annulé : n = %d, err = %v ; attendu 0 et la cause", n, err)
	}
}
