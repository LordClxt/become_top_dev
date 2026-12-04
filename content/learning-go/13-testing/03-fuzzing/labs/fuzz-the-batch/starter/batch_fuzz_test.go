package batch

import "testing"

// FuzzRoundTrip vérifie une propriété vraie pour toutes les entrées :
// un lot que Decode accepte doit se ré-encoder, puis se relire à l'identique.
func FuzzRoundTrip(f *testing.F) {
	f.Add([]byte("2\n3|send-email\n0|resize image\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		// À toi : décoder data ; si Decode renvoie une erreur, t.Skip.
		// Sinon, Encode puis Decode à nouveau, et comparer les deux lots.
	})
}
