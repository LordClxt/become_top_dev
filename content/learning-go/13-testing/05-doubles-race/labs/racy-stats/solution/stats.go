// Package stats compte les jobs traités par nom, pour le tableau de bord de Relay.
// Les workers appellent Record en parallèle ; le tableau de bord lit Snapshot,
// Names et Total pendant ce temps.
package stats

import (
	"maps"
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
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counts[name]++ // bug 1 : la map était modifiée hors du verrou
	s.total++
}

// Total renvoie le nombre de jobs comptés.
func (s *Stats) Total() int {
	s.mu.Lock() // bug 2 : la lecture doit prendre le même verrou que l'écriture
	defer s.mu.Unlock()
	return s.total
}

// Snapshot renvoie les compteurs actuels. L'appelant peut lire et modifier
// la map renvoyée sans gêner les workers.
func (s *Stats) Snapshot() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.counts) // bug 3 : renvoyer la map interne la partage hors du verrou
}

// Names renvoie les noms vus, triés.
func (s *Stats) Names() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, 0, len(s.counts)) // bug 4 : longueur 0, capacité len
	for name := range s.counts {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
