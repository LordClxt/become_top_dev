package lab

// StringSet est un ensemble de chaînes. Il en faudrait un par type…
type StringSet map[string]bool

// Add ajoute v.
func (s StringSet) Add(v string) { s[v] = true }

// Has dit si v est présent.
func (s StringSet) Has(v string) bool { return s[v] }
