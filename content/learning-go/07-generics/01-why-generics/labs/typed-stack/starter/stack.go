package lab

// Stack est une pile d'annulation. Elle accepte n'importe quoi… y compris des erreurs.
type Stack struct {
	vals []any
}

// Push empile v.
func (s *Stack) Push(v any) { s.vals = append(s.vals, v) }

// Pop dépile le sommet.
func (s *Stack) Pop() (any, bool) {
	if len(s.vals) == 0 {
		return nil, false
	}
	top := s.vals[len(s.vals)-1]
	s.vals = s.vals[:len(s.vals)-1]
	return top, true
}

// Len renvoie le nombre d'éléments.
func (s *Stack) Len() int { return len(s.vals) }
