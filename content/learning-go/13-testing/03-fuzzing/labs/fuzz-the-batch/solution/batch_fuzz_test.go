package batch

import (
	"slices"
	"testing"
)

// FuzzRoundTrip vérifie une propriété vraie pour toutes les entrées :
// un lot que Decode accepte doit se ré-encoder, puis se relire à l'identique.
func FuzzRoundTrip(f *testing.F) {
	f.Add([]byte("2\n3|send-email\n0|resize image\n"))
	f.Add([]byte("0\n"))
	f.Add([]byte("1\n9|a|b c\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		jobs, err := Decode(data)
		if err != nil {
			t.Skip("erreur gérée")
		}
		encoded, err := Encode(jobs)
		if err != nil {
			t.Fatalf("Encode(%#v) : %v", jobs, err)
		}
		again, err := Decode(encoded)
		if err != nil {
			t.Fatalf("Decode(Encode(%#v)) : %v", jobs, err)
		}
		if !slices.Equal(jobs, again) {
			t.Errorf("aller-retour : %#v devient %#v", jobs, again)
		}
	})
}
