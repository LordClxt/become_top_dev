// Package quick est un petit moteur de tests de propriétés : il génère des
// entrées aléatoires reproductibles, cherche une entrée qui viole la propriété,
// puis la réduit jusqu'à un contre-exemple minimal.
package quick

import (
	"iter"
	"math/rand/v2"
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
	panic("à écrire")
}

// SliceOf génère des slices d'au plus maxLen éléments de g, et les réduit.
func SliceOf[T any](g Gen[T], maxLen int) Gen[[]T] {
	panic("à écrire")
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

// Run cherche une entrée qui viole prop, puis la réduit.
func Run[T any](g Gen[T], prop func(T) bool, cfg Config) Result[T] {
	panic("à écrire")
}

// TB est la partie de testing.TB dont Check a besoin.
type TB interface {
	Helper()
	Errorf(format string, args ...any)
}

// Check lance Run et signale un échec sur t, avec le contre-exemple réduit,
// l'entrée d'origine et la graine.
func Check[T any](t TB, g Gen[T], prop func(T) bool, cfg Config) {
	panic("à écrire")
}
