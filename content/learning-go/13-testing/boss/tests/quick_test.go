package quick

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"
)

// within fait échouer le test au lieu de le laisser tourner indéfiniment.
func within[T any](t *testing.T, f func() T) T {
	t.Helper()
	done := make(chan T, 1)
	go func() { done <- f() }()
	select {
	case v := <-done:
		return v
	case <-time.After(10 * time.Second):
		t.Fatal("plus de 10 s : une boucle de réduction qui ne termine pas ?")
		panic("unreachable")
	}
}

func TestIntRange(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for _, rg := range [][2]int{{0, 1000}, {-100, 100}, {10, 20}, {-30, -5}, {7, 7}} {
		g := Int(rg[0], rg[1])
		seen := map[int]bool{}
		for i := range 2000 {
			v := g.Generate(r, 1+i%100)
			if v < rg[0] || v > rg[1] {
				t.Fatalf("Int(%d, %d) a généré %d", rg[0], rg[1], v)
			}
			seen[v] = true
		}
		if rg[1]-rg[0] >= 20 && len(seen) < 15 {
			t.Errorf("Int(%d, %d) : seulement %d valeurs différentes en 2000 tirages", rg[0], rg[1], len(seen))
		}
	}
}

func TestIntShrinkCandidates(t *testing.T) {
	g := Int(-1000, 1000)
	for _, v := range []int{1000, 37, -512, 1} {
		var got []int
		for c := range g.Shrink(v) {
			got = append(got, c)
			if abs(c) >= abs(v) {
				t.Errorf("Shrink(%d) propose %d, qui n'est pas plus proche de 0", v, c)
			}
		}
		if len(got) == 0 || got[0] != 0 {
			t.Errorf("Shrink(%d) = %v : le premier candidat doit être la cible, 0", v, got)
		}
	}
	for range Int(-5, 5).Shrink(0) {
		t.Fatal("Shrink(0) ne doit rien proposer")
	}
	for c := range Int(10, 20).Shrink(17) {
		if c < 10 || c > 20 {
			t.Fatalf("Int(10, 20).Shrink(17) propose %d, hors de l'intervalle", c)
		}
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func TestSliceGenerate(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	g := SliceOf(Int(0, 9), 5)
	lens := map[int]bool{}
	for i := range 1000 {
		s := g.Generate(r, 1+i%100)
		if len(s) > 5 {
			t.Fatalf("SliceOf(…, 5) a généré %d éléments", len(s))
		}
		lens[len(s)] = true
	}
	if len(lens) != 6 {
		t.Errorf("longueurs générées : %v ; toutes celles de 0 à 5 sont attendues", lens)
	}
}

func TestSliceShrinkDoesNotAlias(t *testing.T) {
	v := []int{5, 6, 7, 8}
	for c := range SliceOf(Int(0, 9), 10).Shrink(v) {
		for i := range c {
			c[i] = -1
		}
	}
	if !slices.Equal(v, []int{5, 6, 7, 8}) {
		t.Errorf("modifier un candidat a modifié la slice d'origine : %v", v)
	}
}

func TestMinimalCounterexamples(t *testing.T) {
	cfg := Config{Tests: 200, Seed: 42}
	t.Run("int below 500", func(t *testing.T) {
		res := within(t, func() Result[int] { return Run(Int(0, 1000), func(x int) bool { return x < 500 }, cfg) })
		if !res.Failed || res.Counterexample != 500 {
			t.Errorf("Run = %+v ; want contre-exemple 500", res)
		}
	})
	t.Run("negative target", func(t *testing.T) {
		res := within(t, func() Result[int] { return Run(Int(-1000, 1000), func(x int) bool { return x > -50 }, cfg) })
		if !res.Failed || res.Counterexample != -50 {
			t.Errorf("Run = %+v ; want contre-exemple -50", res)
		}
	})
	t.Run("range without zero", func(t *testing.T) {
		res := within(t, func() Result[int] { return Run(Int(10, 20), func(x int) bool { return x < 15 }, cfg) })
		if !res.Failed || res.Counterexample != 15 {
			t.Errorf("Run = %+v ; want contre-exemple 15", res)
		}
	})
	t.Run("all elements below 100", func(t *testing.T) {
		res := within(t, func() Result[[]int] {
			return Run(SliceOf(Int(0, 1000), 20), func(s []int) bool {
				for _, x := range s {
					if x >= 100 {
						return false
					}
				}
				return true
			}, cfg)
		})
		if !res.Failed || !slices.Equal(res.Counterexample, []int{100}) {
			t.Errorf("Run = %+v ; want contre-exemple [100]", res)
		}
	})
	t.Run("sorted", func(t *testing.T) {
		res := within(t, func() Result[[]int] {
			return Run(SliceOf(Int(0, 1000), 20), func(s []int) bool { return slices.IsSorted(s) }, cfg)
		})
		if !res.Failed || !slices.Equal(res.Counterexample, []int{1, 0}) {
			t.Errorf("Run = %+v ; want contre-exemple [1 0]", res)
		}
	})
	t.Run("panic counts as failure", func(t *testing.T) {
		res := within(t, func() Result[[]int] {
			return Run(SliceOf(Int(-50, 50), 20), func(s []int) bool {
				_ = s[2] // panique dès qu'il y a moins de 3 éléments
				return true
			}, Config{Tests: 200, Seed: 7})
		})
		if !res.Failed || len(res.Counterexample) != 0 || res.Panic == nil {
			t.Errorf("Run = %+v ; want contre-exemple [] avec une panique", res)
		}
	})
}

func TestPassingProperty(t *testing.T) {
	calls := 0
	res := Run(SliceOf(Int(0, 9), 10), func(s []int) bool { calls++; return len(s) <= 10 }, Config{Tests: 150, Seed: 1})
	if res.Failed || res.Tests != 150 || calls != 150 {
		t.Errorf("Run = %+v, %d appels ; want aucun échec et 150 essais", res, calls)
	}
	def := Run(Int(0, 9), func(int) bool { return true }, Config{Seed: 1})
	if def.Tests != 100 {
		t.Errorf("Tests = %d avec Config{} ; le défaut est 100", def.Tests)
	}
}

func TestDeterministic(t *testing.T) {
	prop := func(s []int) bool { return len(s) < 4 || s[3] < 900 }
	g := SliceOf(Int(0, 1000), 10)
	a := Run(g, prop, Config{Seed: 99})
	b := Run(g, prop, Config{Seed: 99})
	if fmt.Sprint(a) != fmt.Sprint(b) {
		t.Errorf("même graine, résultats différents :\n%+v\n%+v", a, b)
	}
	if !a.Failed || a.Seed != 99 {
		t.Errorf("Run = %+v", a)
	}
	if want := []int{0, 0, 0, 900}; !slices.Equal(a.Counterexample, want) {
		t.Errorf("contre-exemple %v ; want %v", a.Counterexample, want)
	}
	other := Run(g, prop, Config{Seed: 100})
	if fmt.Sprint(a.Original) == fmt.Sprint(other.Original) && a.Tests == other.Tests {
		t.Errorf("deux graines différentes donnent la même exécution : la graine n'est pas utilisée")
	}
}

func TestMaxShrinks(t *testing.T) {
	res := within(t, func() Result[int] {
		return Run(Int(0, 1<<40), func(x int) bool { return x < 1<<39 }, Config{Seed: 5, MaxShrinks: 3})
	})
	if !res.Failed || res.Shrinks != 3 {
		t.Errorf("Shrinks = %d avec MaxShrinks 3", res.Shrinks)
	}
}

type fakeT struct{ msgs []string }

func (f *fakeT) Helper() {}
func (f *fakeT) Errorf(format string, args ...any) {
	f.msgs = append(f.msgs, fmt.Sprintf(format, args...))
}

func TestCheckReports(t *testing.T) {
	ft := &fakeT{}
	Check(ft, Int(0, 1000), func(x int) bool { return x < 500 }, Config{Seed: 12})
	if len(ft.msgs) != 1 {
		t.Fatalf("Check a signalé %d échecs ; want 1", len(ft.msgs))
	}
	if m := ft.msgs[0]; !strings.Contains(m, "500") || !strings.Contains(m, "12") {
		t.Errorf("message %q : il doit contenir le contre-exemple (500) et la graine (12)", m)
	}
	ft = &fakeT{}
	Check(ft, Int(0, 1000), func(x int) bool { return x <= 1000 }, Config{Seed: 12})
	if len(ft.msgs) != 0 {
		t.Errorf("Check a signalé un échec pour une propriété vraie : %v", ft.msgs)
	}
}
