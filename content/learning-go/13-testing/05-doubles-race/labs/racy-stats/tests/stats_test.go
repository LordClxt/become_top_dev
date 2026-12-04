package stats

import (
	"fmt"
	"slices"
	"sync"
	"testing"
)

func TestNames(t *testing.T) {
	s := New()
	for _, n := range []string{"resize", "email", "resize", "backup"} {
		s.Record(n)
	}
	if got, want := s.Names(), []string{"backup", "email", "resize"}; !slices.Equal(got, want) {
		t.Errorf("Names() = %q, want %q", got, want)
	}
	if got := New().Names(); len(got) != 0 {
		t.Errorf("Names() d'un Stats vide = %q, want []", got)
	}
}

func TestSnapshotIsACopy(t *testing.T) {
	s := New()
	s.Record("email")
	snap := s.Snapshot()
	snap["email"] = 100
	snap["hacked"] = 1
	if got := s.Snapshot(); got["email"] != 1 || len(got) != 1 {
		t.Errorf("modifier la map renvoyée a changé les statistiques : %v", got)
	}
}

// Avec -race, ce test échoue dès que deux goroutines touchent la même donnée sans verrou.
func TestConcurrentUse(t *testing.T) {
	s := New()
	const workers, perWorker = 8, 500
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			for i := range perWorker {
				s.Record(fmt.Sprintf("job-%d", (w+i)%5))
			}
		})
	}
	done := make(chan struct{})
	go func() { // le tableau de bord lit pendant que les workers écrivent
		defer close(done)
		for range 200 {
			for name, n := range s.Snapshot() {
				_, _ = name, n
			}
			_ = s.Total()
			_ = s.Names()
		}
	}()
	wg.Wait()
	<-done
	if got := s.Total(); got != workers*perWorker {
		t.Errorf("Total() = %d, want %d", got, workers*perWorker)
	}
	sum := 0
	for _, n := range s.Snapshot() {
		sum += n
	}
	if sum != workers*perWorker {
		t.Errorf("somme des compteurs = %d, want %d", sum, workers*perWorker)
	}
}
