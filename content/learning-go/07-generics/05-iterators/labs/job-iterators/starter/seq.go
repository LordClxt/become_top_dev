package lab

import "iter"

// Filter renvoie les valeurs de seq pour lesquelles keep renvoie true, sans rien calculer d'avance.
func Filter[V any](seq iter.Seq[V], keep func(V) bool) iter.Seq[V] {
	// TODO
	return func(yield func(V) bool) {}
}

// Map applique f à chaque valeur de seq, au moment où elle est demandée.
func Map[V, W any](seq iter.Seq[V], f func(V) W) iter.Seq[W] {
	// TODO
	return func(yield func(W) bool) {}
}

// Take renvoie au plus les n premières valeurs de seq, et ne demande pas la suivante.
func Take[V any](seq iter.Seq[V], n int) iter.Seq[V] {
	// TODO
	return func(yield func(V) bool) {}
}

// Zip associe les valeurs de a et de b deux à deux, et s'arrête à la fin de la plus courte.
// Utilise iter.Pull sur b, et n'oublie pas stop.
func Zip[A, B any](a iter.Seq[A], b iter.Seq[B]) iter.Seq2[A, B] {
	// TODO
	return func(yield func(A, B) bool) {}
}
