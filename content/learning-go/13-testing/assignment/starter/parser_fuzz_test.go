package calc

import "testing"

// Exercice 3 : une cible de fuzz pour Parse. Garde la forme
// f.Fuzz(func(t *testing.T, data []byte) { … }).
func FuzzParse(f *testing.F) {
	f.Add([]byte("*\n6\n7\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
	})
}
