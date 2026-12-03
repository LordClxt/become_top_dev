package lab

// Filter renvoie les éléments de xs pour lesquels keep renvoie true.
// xs ne doit pas être modifié.
func Filter[T any](xs []T, keep func(T) bool) []T {
	var out []T // un nouveau tableau : xs[:0] réécrirait celui de l'appelant
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

// Map applique f à chaque élément de xs.
func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, len(xs))
	for i, x := range xs {
		out[i] = f(x)
	}
	return out
}
