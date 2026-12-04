package relay

import "testing"

// Étape 1 : protège Validate et Backoff.
func TestValidateOK(t *testing.T) {
	if err := Validate(Job{Kind: "email"}); err != nil {
		t.Error(err)
	}
}
