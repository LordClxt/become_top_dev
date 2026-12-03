package lab

// Stack est une pile d'éléments de type T. Sa valeur zéro est une pile vide prête à l'emploi.
type Stack[T any] struct {
	vals []T
}

// Push empile v.
func (s *Stack[T]) Push(v T) { s.vals = append(s.vals, v) }

// Pop dépile le sommet ; false si la pile est vide.
func (s *Stack[T]) Pop() (T, bool) {
	if len(s.vals) == 0 {
		var zero T
		return zero, false
	}
	top := s.vals[len(s.vals)-1]
	s.vals = s.vals[:len(s.vals)-1]
	return top, true
}

// Peek renvoie le sommet sans le retirer ; false si la pile est vide.
func (s *Stack[T]) Peek() (T, bool) {
	if len(s.vals) == 0 {
		var zero T
		return zero, false
	}
	return s.vals[len(s.vals)-1], true
}

// Len renvoie le nombre d'éléments.
func (s *Stack[T]) Len() int { return len(s.vals) }

// Index renvoie la position de la première occurrence de v, ou -1.
func Index[T comparable](s []T, v T) int {
	for i, x := range s {
		if x == v {
			return i
		}
	}
	return -1
}

// Reverse renvoie une nouvelle slice inversée, sans modifier s.
func Reverse[T any](s []T) []T {
	out := make([]T, len(s))
	for i, v := range s {
		out[len(s)-1-i] = v
	}
	return out
}
