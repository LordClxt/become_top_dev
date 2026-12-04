package pricing

import "testing"

// Ce test passe, et couvre déjà une bonne partie du code.
// Transforme-le en test de table, puis ajoute les cas qui éliminent les mutants.
func TestPrice(t *testing.T) {
	got, err := Price(2, 2, "")
	if err != nil || got != 4+Shipping {
		t.Errorf("Price(2, 2, \"\") = %d, %v ; want %d, nil", got, err, 4+Shipping)
	}
}
