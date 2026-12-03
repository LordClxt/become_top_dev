package lab

import (
	"cmp"
	"slices"
)

// Set est un ensemble d'éléments comparables. Sa valeur zéro est un ensemble vide utilisable.
type Set[T comparable] struct {
	m map[T]struct{}
}

// NewSet crée un ensemble avec ces éléments.
func NewSet[T comparable](items ...T) *Set[T] {
	s := &Set[T]{m: make(map[T]struct{}, len(items))}
	for _, v := range items {
		s.m[v] = struct{}{}
	}
	return s
}

// Add ajoute v.
func (s *Set[T]) Add(v T) {
	if s.m == nil {
		s.m = make(map[T]struct{})
	}
	s.m[v] = struct{}{}
}

// Remove retire v s'il est présent.
func (s *Set[T]) Remove(v T) { delete(s.m, v) }

// Has dit si v est présent.
func (s *Set[T]) Has(v T) bool {
	_, ok := s.m[v]
	return ok
}

// Len renvoie le nombre d'éléments.
func (s *Set[T]) Len() int { return len(s.m) }

// Values renvoie les éléments dans un ordre quelconque.
func (s *Set[T]) Values() []T {
	out := make([]T, 0, len(s.m))
	for v := range s.m {
		out = append(out, v)
	}
	return out
}

// Union renvoie un nouvel ensemble avec les éléments des deux.
func (s *Set[T]) Union(o *Set[T]) *Set[T] {
	out := NewSet[T]()
	for v := range s.m {
		out.m[v] = struct{}{}
	}
	for v := range o.m {
		out.m[v] = struct{}{}
	}
	return out
}

// Intersect renvoie un nouvel ensemble avec les éléments communs.
func (s *Set[T]) Intersect(o *Set[T]) *Set[T] {
	small, big := s, o
	if big.Len() < small.Len() {
		small, big = big, small
	}
	out := NewSet[T]()
	for v := range small.m {
		if big.Has(v) {
			out.m[v] = struct{}{}
		}
	}
	return out
}

// Difference renvoie un nouvel ensemble avec les éléments de s absents de o.
func (s *Set[T]) Difference(o *Set[T]) *Set[T] {
	out := NewSet[T]()
	for v := range s.m {
		if !o.Has(v) {
			out.m[v] = struct{}{}
		}
	}
	return out
}

// Equal dit si les deux ensembles ont les mêmes éléments.
func (s *Set[T]) Equal(o *Set[T]) bool {
	if s.Len() != o.Len() {
		return false
	}
	for v := range s.m {
		if !o.Has(v) {
			return false
		}
	}
	return true
}

// Sorted renvoie les éléments triés d'un ensemble d'éléments ordonnés.
// C'est une fonction et non une méthode : elle exige cmp.Ordered, plus que comparable.
func Sorted[T cmp.Ordered](s *Set[T]) []T {
	out := s.Values()
	slices.Sort(out)
	return out
}

// SortedFunc renvoie les éléments triés avec une fonction de comparaison.
func SortedFunc[T comparable](s *Set[T], cmp func(a, b T) int) []T {
	out := s.Values()
	slices.SortFunc(out, cmp)
	return out
}
