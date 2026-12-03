package lab

import (
	"cmp"
	"slices"
)

// Number accepte les entiers, les flottants et les types déclarés à partir d'eux.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

// Sum renvoie la somme des éléments, du même type qu'eux.
func Sum[T Number](xs []T) T {
	var s T
	for _, x := range xs {
		s += x
	}
	return s
}

// Mean renvoie la moyenne ; false pour une slice vide.
func Mean[T Number](xs []T) (float64, bool) {
	if len(xs) == 0 {
		return 0, false
	}
	return float64(Sum(xs)) / float64(len(xs)), true
}

// Max renvoie le plus grand élément ; false pour une slice vide.
func Max[T cmp.Ordered](xs []T) (T, bool) {
	if len(xs) == 0 {
		var zero T
		return zero, false
	}
	best := xs[0]
	for _, x := range xs[1:] {
		if x > best {
			best = x
		}
	}
	return best, true
}

// MinMax renvoie le plus petit et le plus grand élément ; false pour une slice vide.
func MinMax[T cmp.Ordered](xs []T) (lo, hi T, ok bool) {
	if len(xs) == 0 {
		return lo, hi, false
	}
	lo, hi = xs[0], xs[0]
	for _, x := range xs[1:] {
		lo, hi = min(lo, x), max(hi, x)
	}
	return lo, hi, true
}

// Clamp ramène v dans [lo, hi].
func Clamp[T cmp.Ordered](v, lo, hi T) T {
	return min(max(v, lo), hi)
}

// SortedKeys renvoie les clés de m, triées.
func SortedKeys[K cmp.Ordered, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// CountBy compte les éléments par valeur de key.
func CountBy[T any, K comparable](xs []T, key func(T) K) map[K]int {
	counts := make(map[K]int)
	for _, x := range xs {
		counts[key(x)]++
	}
	return counts
}
