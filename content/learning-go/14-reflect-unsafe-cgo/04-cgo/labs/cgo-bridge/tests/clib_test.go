package clib_test

import (
	"hash/adler32"
	"math/rand/v2"
	"strings"
	"testing"

	"relay/clib"
)

func TestChecksum(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	inputs := [][]byte{nil, {}, []byte("a"), []byte("Wikipedia")}
	for range 200 {
		b := make([]byte, r.IntN(5000))
		for i := range b {
			b[i] = byte(r.Uint32())
		}
		inputs = append(inputs, b)
	}
	for _, in := range inputs {
		if got, want := clib.Checksum(in), adler32.Checksum(in); got != want {
			t.Fatalf("Checksum(%d octets) = %#x, want %#x", len(in), got, want)
		}
	}
	big := make([]byte, 1<<20)
	if got, want := clib.Checksum(big[100:200]), adler32.Checksum(big[100:200]); got != want {
		t.Errorf("Checksum d'une sous-slice = %#x, want %#x (passe le pointeur du premier élément de la slice)", got, want)
	}
}

func TestUpper(t *testing.T) {
	before := clib.Live()
	for _, s := range []string{"", "relay", "Hello, World 42!", "déjà vu", strings.Repeat("abc", 10000)} {
		want := strings.Map(func(r rune) rune {
			if r >= 'a' && r <= 'z' {
				return r - 'a' + 'A'
			}
			return r
		}, s)
		if got := clib.Upper(s); got != want {
			t.Errorf("Upper(%.20q) = %.20q, want %.20q", s, got, want)
		}
	}
	for range 1000 {
		_ = clib.Upper("leak?")
	}
	if after := clib.Live(); after != before {
		t.Errorf("textlib a encore %d bloc(s) alloué(s) après Upper : libère le résultat de tl_upper_dup avec tl_free", after-before)
	}
}

func TestEach(t *testing.T) {
	var seen []int32
	n := clib.Each([]int32{5, -1, 7, 1 << 30}, func(v int32) bool {
		seen = append(seen, v)
		return true
	})
	if n != 4 || len(seen) != 4 || seen[0] != 5 || seen[1] != -1 || seen[2] != 7 || seen[3] != 1<<30 {
		t.Fatalf("Each = %d, valeurs vues %v ; want 4 et [5 -1 7 1073741824]", n, seen)
	}
	sum := int32(0)
	n = clib.Each([]int32{1, 2, 3, 4, 5}, func(v int32) bool {
		sum += v
		return v < 3
	})
	if n != 3 || sum != 6 {
		t.Errorf("arrêt anticipé : Each = %d, somme %d ; want 3 appels et 6", n, sum)
	}
	if n := clib.Each(nil, func(int32) bool { t.Error("appel sur une slice vide"); return true }); n != 0 {
		t.Errorf("Each(nil) = %d, want 0", n)
	}
	// Deux parcours imbriqués : chaque appel doit avoir son propre handle.
	total := 0
	clib.Each([]int32{1, 2}, func(a int32) bool {
		clib.Each([]int32{10, 20, 30}, func(b int32) bool {
			total += int(a * b)
			return true
		})
		return true
	})
	if total != 180 {
		t.Errorf("parcours imbriqués : total %d, want 180", total)
	}
}
