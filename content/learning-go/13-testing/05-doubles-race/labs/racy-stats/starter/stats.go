// Package stats compte les jobs traités par nom, pour le tableau de bord de Relay.
// Les workers appellent Record en parallèle ; le tableau de bord lit Snapshot,
// Names et Total pendant ce temps.
package stats

import (
	"sort"
	"sync"
)

// Stats est sûr pour un usage concurrent.
type Stats struct {
	mu     sync.Mutex
	counts map[string]int
	total  int
}

// New renvoie des statistiques vides.
func New() *Stats {
	return &Stats{counts: map[string]int{}}
}

// Record compte un job de plus pour name.
func (s *Stats) Record(name string) {
	s.counts[name]++
	s.mu.Lock()
	s.total++
	s.mu.Unlock()
}

// Total renvoie le nombre de jobs comptés.
func (s *Stats) Total() int {
	return s.total
}

// Snapshot renvoie les compteurs actuels. L'appelant peut lire et modifier
// la map renvoyée sans gêner les workers.
func (s *Stats) Snapshot() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.counts
}

// Names renvoie les noms vus, triés.
func (s *Stats) Names() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, len(s.counts))
	for name := range s.counts {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
