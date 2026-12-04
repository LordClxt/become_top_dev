// Package quick est un petit moteur de tests de propriétés : il génère des
// entrées aléatoires reproductibles, cherche une entrée qui viole la propriété,
// puis la réduit jusqu'à un contre-exemple minimal.
package quick

import (
	"fmt"
	"iter"
	"math/rand/v2"
	"slices"
)

// Gen sait produire des valeurs de T et proposer des valeurs plus petites.
type Gen[T any] struct {
	// Generate produit une valeur ; size grandit de 1 à 100 au fil des essais.
	Generate func(r *rand.Rand, size int) T
	// Shrink propose des candidats plus simples que v, du plus simple au moins simple.
	Shrink func(v T) iter.Seq[T]
}

// Int génère des entiers de [min, max] et les réduit vers 0, ou vers la borne
// de l'intervalle la plus proche de 0 si 0 n'en fait pas partie.
func Int(min, max int) Gen[int] {
	target := 0
	switch {
	case min > 0:
		target = min
	case max < 0:
		target = max
	}
	return Gen[int]{
		Generate: func(r *rand.Rand, size int) int {
			// Les petits essais restent près de la cible, le dernier couvre tout l'intervalle.
			span := int(float64(max-min) * float64(size) / 100)
			if span < size {
				span = size
			}
			lo, hi := target-span, target+span
			if lo < min {
				lo = min
			}
			if hi > max {
				hi = max
			}
			return lo + r.IntN(hi-lo+1)
		},
		Shrink: func(v int) iter.Seq[int] {
			return func(yield func(int) bool) {
				for d := v - target; d != 0; d /= 2 {
					if !yield(v - d) {
						return
					}
				}
			}
		},
	}
}

// SliceOf génère des slices d'au plus maxLen éléments de g. La réduction retire
// d'abord des blocs d'éléments (de la moitié à un seul), puis réduit chaque élément.
func SliceOf[T any](g Gen[T], maxLen int) Gen[[]T] {
	return Gen[[]T]{
		Generate: func(r *rand.Rand, size int) []T {
			n := r.IntN(min(maxLen, size) + 1)
			s := make([]T, n)
			for i := range s {
				s[i] = g.Generate(r, size)
			}
			return s
		},
		Shrink: func(v []T) iter.Seq[[]T] {
			return func(yield func([]T) bool) {
				for k := len(v); k >= 1; k /= 2 {
					for i := 0; i+k <= len(v); i++ {
						if !yield(slices.Concat(v[:i], v[i+k:])) {
							return
						}
					}
				}
				for i := range v {
					for c := range g.Shrink(v[i]) {
						s := slices.Clone(v)
						s[i] = c
						if !yield(s) {
							return
						}
					}
				}
			}
		},
	}
}

// Config règle une exécution. Les valeurs nulles prennent les défauts :
// 100 essais, 1000 réductions au plus.
type Config struct {
	Tests      int
	Seed       uint64
	MaxShrinks int
}

// Result décrit une exécution.
type Result[T any] struct {
	Failed         bool
	Tests          int    // essais lancés, celui qui a échoué compris
	Original       T      // la première entrée qui a échoué
	Counterexample T      // l'entrée réduite
	Shrinks        int    // réductions réussies
	Panic          any    // la valeur de panique du contre-exemple, s'il y en a une
	Seed           uint64 // la graine, pour rejouer
}

func holds[T any](prop func(T) bool, v T) (ok bool, panicked any) {
	defer func() {
		if p := recover(); p != nil {
			ok, panicked = false, p
		}
	}()
	return prop(v), nil
}

// Run cherche une entrée qui viole prop, puis la réduit.
func Run[T any](g Gen[T], prop func(T) bool, cfg Config) Result[T] {
	if cfg.Tests <= 0 {
		cfg.Tests = 100
	}
	if cfg.MaxShrinks <= 0 {
		cfg.MaxShrinks = 1000
	}
	r := rand.New(rand.NewPCG(cfg.Seed, cfg.Seed^0x9e3779b97f4a7c15))
	res := Result[T]{Seed: cfg.Seed}
	for i := range cfg.Tests {
		res.Tests = i + 1
		size := 1 + i*99/max(cfg.Tests-1, 1)
		v := g.Generate(r, size)
		ok, p := holds(prop, v)
		if ok {
			continue
		}
		res.Failed, res.Original, res.Counterexample, res.Panic = true, v, v, p
		for res.Shrinks < cfg.MaxShrinks {
			progressed := false
			for c := range g.Shrink(res.Counterexample) {
				if ok, p := holds(prop, c); !ok {
					res.Counterexample, res.Panic = c, p
					res.Shrinks++
					progressed = true
					break
				}
			}
			if !progressed {
				break
			}
		}
		return res
	}
	return res
}

// TB est la partie de testing.TB dont Check a besoin.
type TB interface {
	Helper()
	Errorf(format string, args ...any)
}

// Check lance Run et signale un échec sur t, avec le contre-exemple réduit,
// l'entrée d'origine et la graine.
func Check[T any](t TB, g Gen[T], prop func(T) bool, cfg Config) {
	t.Helper()
	res := Run(g, prop, cfg)
	if !res.Failed {
		return
	}
	msg := fmt.Sprintf("propriété violée après %d essais (graine %d)\ncontre-exemple : %v (après %d réductions, entrée d'origine %v)",
		res.Tests, res.Seed, res.Counterexample, res.Shrinks, res.Original)
	if res.Panic != nil {
		msg += fmt.Sprintf("\npanique : %v", res.Panic)
	}
	t.Errorf("%s", msg)
}
