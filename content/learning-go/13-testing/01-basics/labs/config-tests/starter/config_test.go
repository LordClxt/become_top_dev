package config_test

import (
	"testing"

	"relay/config"
)

// Un premier test, trop pauvre : il ne protège qu'une seule valeur.
// Complète ce fichier jusqu'à ce que chaque mutant soit éliminé.
func TestDefault(t *testing.T) {
	if got := config.Default().Port; got != 8080 {
		t.Errorf("Default().Port = %d, want 8080", got)
	}
}
