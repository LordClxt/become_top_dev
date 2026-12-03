package lab

import (
	"iter"
	"maps"
	"math"
	"math/rand"
	"slices"
	"testing"
	"time"
)

func keys[K comparable, V any](seq iter.Seq2[K, V]) []K {
	var out []K
	for k := range seq {
		out = append(out, k)
	}
	return out
}

func TestBasics(t *testing.T) {
	var m OrderedMap[string, int] // valeur zéro utilisable
	if m.Len() != 0 || m.Height() != 0 {
		t.Fatal("une map vide doit avoir Len 0 et Height 0")
	}
	if _, ok := m.Get("x"); ok {
		t.Fatal("Get sur une map vide doit renvoyer false")
	}
	for i, k := range []string{"relay", "go", "laravel", "api", "worker"} {
		if m.Put(k, i) {
			t.Fatalf("Put(%q) sur une nouvelle clé doit renvoyer false", k)
		}
	}
	if !m.Put("go", 42) {
		t.Fatal("Put sur une clé existante doit renvoyer true")
	}
	if v, ok := m.Get("go"); !ok || v != 42 || m.Len() != 5 {
		t.Fatalf("Get(go) = %d, %v (Len %d) ; attendu 42, true, 5", v, ok, m.Len())
	}
	if got := keys(m.All()); !slices.Equal(got, []string{"api", "go", "laravel", "relay", "worker"}) {
		t.Fatalf("All = %v", got)
	}
	if got := keys(m.Backward()); !slices.Equal(got, []string{"worker", "relay", "laravel", "go", "api"}) {
		t.Fatalf("Backward = %v", got)
	}
	if !m.Delete("laravel") || m.Delete("laravel") || m.Len() != 4 {
		t.Fatal("Delete doit renvoyer true puis false, et Len passer à 4")
	}
	if got := keys(m.All()); !slices.Equal(got, []string{"api", "go", "relay", "worker"}) {
		t.Fatalf("All après Delete = %v", got)
	}
}

func TestFloorCeilRange(t *testing.T) {
	var m OrderedMap[int, string]
	for _, k := range []int{10, 20, 30, 40, 50} {
		m.Put(k, "v")
	}
	type fc struct {
		q       int
		floor   int
		floorOK bool
		ceil    int
		ceilOK  bool
	}
	for _, c := range []fc{
		{5, 0, false, 10, true}, {10, 10, true, 10, true}, {25, 20, true, 30, true},
		{50, 50, true, 50, true}, {99, 50, true, 0, false},
	} {
		if k, _, ok := m.Floor(c.q); k != c.floor || ok != c.floorOK {
			t.Errorf("Floor(%d) = %d, %v ; attendu %d, %v", c.q, k, ok, c.floor, c.floorOK)
		}
		if k, _, ok := m.Ceil(c.q); k != c.ceil || ok != c.ceilOK {
			t.Errorf("Ceil(%d) = %d, %v ; attendu %d, %v", c.q, k, ok, c.ceil, c.ceilOK)
		}
	}
	if got := keys(m.Range(20, 40)); !slices.Equal(got, []int{20, 30}) {
		t.Errorf("Range(20, 40) = %v ; attendu [20 30] (hi exclu)", got)
	}
	if got := keys(m.Range(15, 100)); !slices.Equal(got, []int{20, 30, 40, 50}) {
		t.Errorf("Range(15, 100) = %v", got)
	}
	if got := keys(m.Range(40, 40)); len(got) != 0 {
		t.Errorf("Range(40, 40) = %v ; attendu vide", got)
	}
	if got := keys(m.Range(45, 20)); len(got) != 0 {
		t.Errorf("Range(45, 20) = %v ; attendu vide", got)
	}
}

func TestBreakDoesNotPanic(t *testing.T) {
	var m OrderedMap[int, int]
	for i := range 100 {
		m.Put(i, i)
	}
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("break dans un range a paniqué : %v", p)
		}
	}()
	for _, seq := range []iter.Seq2[int, int]{m.All(), m.Backward(), m.Range(10, 90)} {
		n := 0
		for range seq {
			n++
			if n == 3 {
				break
			}
		}
		if n != 3 {
			t.Fatalf("%d tours ; attendu 3", n)
		}
	}
}

func TestMatchesBuiltinMap(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	var m OrderedMap[int, int]
	ref := map[int]int{}
	for i := range 20_000 {
		k := r.Intn(2_000)
		switch r.Intn(3) {
		case 0, 1:
			_, existed := ref[k]
			if m.Put(k, i) != existed {
				t.Fatalf("opération %d : Put(%d) renvoie %v ; attendu %v", i, k, !existed, existed)
			}
			ref[k] = i
		case 2:
			_, existed := ref[k]
			if m.Delete(k) != existed {
				t.Fatalf("opération %d : Delete(%d) renvoie %v ; attendu %v", i, k, !existed, existed)
			}
			delete(ref, k)
		}
	}
	if m.Len() != len(ref) {
		t.Fatalf("Len = %d ; attendu %d", m.Len(), len(ref))
	}
	want := slices.Sorted(maps.Keys(ref))
	if got := keys(m.All()); !slices.Equal(got, want) {
		t.Fatalf("All ne correspond pas aux clés triées (%d contre %d clés)", len(got), len(want))
	}
	for k, v := range ref {
		if got, ok := m.Get(k); !ok || got != v {
			t.Fatalf("Get(%d) = %d, %v ; attendu %d", k, got, ok, v)
		}
	}
}

func maxHeight(n int) int {
	// Un arbre AVL de n nœuds a une hauteur < 1,4405 log2(n+2) - 0,3277.
	return int(1.4405*math.Log2(float64(n+2)) - 0.3277)
}

func TestBalancedOnSortedInserts(t *testing.T) {
	const n = 100_000
	var m OrderedMap[int, struct{}]
	start := time.Now()
	for i := range n {
		m.Put(i, struct{}{})
	}
	if h, limit := m.Height(), maxHeight(n); h == 0 || h > limit {
		t.Fatalf("hauteur %d après %d insertions croissantes ; attendu entre 1 et %d (arbre équilibré)", h, n, limit)
	}
	for i := 0; i < n; i += 2 {
		m.Delete(i)
	}
	if h, limit := m.Height(), maxHeight(n/2); h > limit {
		t.Fatalf("hauteur %d après suppression de la moitié des clés ; attendu au plus %d", h, limit)
	}
	if k, _, ok := m.Floor(50_000); !ok || k != 49_999 {
		t.Fatalf("Floor(50000) = %d, %v ; attendu 49999", k, ok)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("%v pour 150 000 opérations : l'arbre n'est probablement pas équilibré", d)
	}
}
