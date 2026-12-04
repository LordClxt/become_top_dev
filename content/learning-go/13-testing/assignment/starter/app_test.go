package calc

import "testing"

// Exercice 1 : complète ces tests jusqu'à couvrir au moins 80 % du code,
// en vérifiant vraiment les résultats. Corrige les bugs que tu trouves.
func TestCalcAdd(t *testing.T) {
	if got, err := Calc(Input{Op: "+", A: 2, B: 2}); got != 4 || err != nil {
		t.Errorf("Calc(2 + 2) = %d, %v", got, err)
	}
}
