package lab

import (
	"iter"
	"slices"
	"testing"
)

func ids(seq iter.Seq[Job]) []string {
	var out []string
	for j := range seq {
		out = append(out, j.ID)
	}
	return out
}

func ring(capacity int, idsIn ...string) *Ring {
	r := NewRing(capacity)
	for i, id := range idsIn {
		r.Push(Job{ID: id, Priority: i + 1})
	}
	return r
}

// naturals produit 1, 2, 3… sans fin et compte les valeurs produites.
func naturals(produced *int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 1; ; i++ {
			*produced++
			if !yield(i) {
				return
			}
		}
	}
}

func TestAllOldestFirst(t *testing.T) {
	r := ring(3, "a", "b", "c", "d", "e") // a et b écrasés
	var pos []int
	var got []string
	for i, j := range r.All() {
		pos = append(pos, i)
		got = append(got, j.ID)
	}
	if !slices.Equal(got, []string{"c", "d", "e"}) || !slices.Equal(pos, []int{0, 1, 2}) {
		t.Fatalf("All = %v aux positions %v ; attendu [c d e] aux positions [0 1 2]", got, pos)
	}
}

func TestBackwardNewestFirst(t *testing.T) {
	r := ring(4, "a", "b", "c", "d", "e")
	if got := ids(r.Backward()); !slices.Equal(got, []string{"e", "d", "c", "b"}) {
		t.Fatalf("Backward = %v ; attendu [e d c b]", got)
	}
	if got := ids(NewRing(2).Backward()); len(got) != 0 {
		t.Fatalf("Backward d'un anneau vide = %v", got)
	}
}

func TestBreakDoesNotPanic(t *testing.T) {
	r := ring(5, "a", "b", "c", "d")
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("break dans une boucle range a paniqué : %v (l'itérateur doit s'arrêter quand yield renvoie false)", p)
		}
	}()
	n := 0
	for range r.All() {
		n++
		if n == 2 {
			break
		}
	}
	for range r.Backward() {
		n++
		break
	}
	for range Filter(r.Backward(), func(Job) bool { return true }) {
		n++
		break
	}
	for range Map(r.Backward(), func(j Job) string { return j.ID }) {
		n++
		break
	}
	for range Zip(r.Backward(), r.Backward()) {
		n++
		break
	}
	if n != 6 {
		t.Fatalf("%d tours de boucle ; attendu 6", n)
	}
}

func TestFilterMapLazy(t *testing.T) {
	produced := 0
	even := Filter(naturals(&produced), func(n int) bool { return n%2 == 0 })
	squares := Map(even, func(n int) int { return n * n })
	if produced != 0 {
		t.Fatalf("Filter et Map ne doivent rien produire avant la boucle (%d valeurs produites)", produced)
	}
	var got []int
	for v := range squares {
		got = append(got, v)
		if len(got) == 3 {
			break
		}
	}
	if !slices.Equal(got, []int{4, 16, 36}) {
		t.Fatalf("carrés des pairs = %v ; attendu [4 16 36]", got)
	}
	if produced != 6 {
		t.Fatalf("%d valeurs produites ; attendu 6 (1 à 6)", produced)
	}
}

func TestTake(t *testing.T) {
	produced := 0
	got := slices.Collect(Take(naturals(&produced), 3))
	if !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("Take(naturals, 3) = %v ; attendu [1 2 3]", got)
	}
	if produced != 3 {
		t.Fatalf("Take a demandé %d valeurs ; attendu 3 (pas une de plus)", produced)
	}
	if got := slices.Collect(Take(slices.Values([]int{1, 2}), 5)); !slices.Equal(got, []int{1, 2}) {
		t.Fatalf("Take d'une séquence courte = %v ; attendu [1 2]", got)
	}
	produced = 0
	if got := slices.Collect(Take(naturals(&produced), 0)); len(got) != 0 || produced != 0 {
		t.Fatalf("Take(…, 0) = %v après %d valeurs produites ; attendu [] et 0", got, produced)
	}
}

func TestZip(t *testing.T) {
	r := ring(5, "a", "b", "c")
	stopped := false
	labels := func(yield func(string) bool) {
		defer func() { stopped = true }()
		for _, l := range []string{"un", "deux", "trois", "quatre"} {
			if !yield(l) {
				return
			}
		}
	}
	var got []string
	for j, l := range Zip(r.Backward(), iter.Seq[string](labels)) {
		got = append(got, j.ID+"="+l)
	}
	if !slices.Equal(got, []string{"c=un", "b=deux", "a=trois"}) {
		t.Fatalf("Zip = %v ; attendu [c=un b=deux a=trois]", got)
	}
	if !stopped {
		t.Fatal("la séquence tirée avec iter.Pull n'a pas été libérée : appelle stop")
	}
	got = nil
	for j, n := range Zip(r.Backward(), slices.Values([]int{1})) {
		got = append(got, j.ID+"=", string(rune('0'+n)))
	}
	if !slices.Equal(got, []string{"c=", "1"}) {
		t.Fatalf("Zip avec b plus courte = %v ; attendu une seule paire", got)
	}
}
