package lab

import "cmp"

// Min renvoie la plus petite valeur de xs, et false si xs est vide.
func Min[T cmp.Ordered](xs []T) (T, bool) {
	var zero T
	if len(xs) == 0 {
		return zero, false
	}
	best := xs[0] // la valeur zéro n'est pas un minimum : on part du premier élément
	for _, x := range xs[1:] {
		if x < best {
			best = x
		}
	}
	return best, true
}

// Max renvoie la plus grande valeur de xs, et false si xs est vide.
func Max[T cmp.Ordered](xs []T) (T, bool) {
	var best T
	if len(xs) == 0 {
		return best, false
	}
	best = xs[0]
	for _, x := range xs[1:] {
		if x > best {
			best = x
		}
	}
	return best, true
}
