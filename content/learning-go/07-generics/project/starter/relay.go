package lab

import "iter"

// ---- Jalon 1 : une file de priorité générique ----

// PriorityQueue sort toujours l'élément le plus prioritaire selon less.
// TODO : les champs (un tas binaire dans un slice est conseillé).
type PriorityQueue[T any] struct{}

// NewPriorityQueue crée une file vide : less(a, b) vaut true si a doit sortir avant b.
func NewPriorityQueue[T any](less func(a, b T) bool) *PriorityQueue[T] {
	return &PriorityQueue[T]{}
}

// Len renvoie le nombre d'éléments.
func (q *PriorityQueue[T]) Len() int { return 0 }

// Push ajoute v, en O(log n).
func (q *PriorityQueue[T]) Push(v T) {}

// Peek renvoie l'élément le plus prioritaire sans le retirer.
func (q *PriorityQueue[T]) Peek() (T, bool) {
	var zero T
	return zero, false
}

// Pop retire et renvoie l'élément le plus prioritaire, en O(log n).
func (q *PriorityQueue[T]) Pop() (T, bool) {
	var zero T
	return zero, false
}

// ---- Jalon 2 : regrouper et découper ----

// GroupBy range items par clé, en gardant l'ordre d'origine dans chaque groupe.
func GroupBy[T any, K comparable](items []T, key func(T) K) map[K][]T {
	return nil
}

// Partition sépare items en deux : ceux qui vérifient keep, puis les autres.
func Partition[T any](items []T, keep func(T) bool) (yes, no []T) {
	return nil, nil
}

// Batch découpe items en paquets de size éléments au plus (size < 1 compte comme 1).
// Les paquets ne partagent pas la mémoire de items.
func Batch[T any](items []T, size int) [][]T {
	return nil
}

// ---- Jalon 3 : des itérateurs paresseux ----

// Drain retire les éléments par ordre de priorité, un par tour de boucle.
// Un break laisse les éléments non lus dans la file.
func (q *PriorityQueue[T]) Drain() iter.Seq[T] {
	return func(yield func(T) bool) {}
}

// Batches regroupe les valeurs de seq par paquets de size (size < 1 compte comme 1),
// sans lire plus de valeurs que nécessaire. Chaque paquet est un nouveau slice.
func Batches[T any](seq iter.Seq[T], size int) iter.Seq[[]T] {
	return func(yield func([]T) bool) {}
}
