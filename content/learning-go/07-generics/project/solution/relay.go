package lab

import "iter"

// ---- Jalon 1 : une file de priorité générique ----

// PriorityQueue sort toujours l'élément le plus prioritaire selon less.
type PriorityQueue[T any] struct {
	items []T
	less  func(a, b T) bool
}

// NewPriorityQueue crée une file vide : less(a, b) vaut true si a doit sortir avant b.
func NewPriorityQueue[T any](less func(a, b T) bool) *PriorityQueue[T] {
	return &PriorityQueue[T]{less: less}
}

// Len renvoie le nombre d'éléments.
func (q *PriorityQueue[T]) Len() int { return len(q.items) }

// Push ajoute v, en O(log n).
func (q *PriorityQueue[T]) Push(v T) {
	q.items = append(q.items, v)
	i := len(q.items) - 1
	for i > 0 {
		parent := (i - 1) / 2
		if !q.less(q.items[i], q.items[parent]) {
			break
		}
		q.items[i], q.items[parent] = q.items[parent], q.items[i]
		i = parent
	}
}

// Peek renvoie l'élément le plus prioritaire sans le retirer.
func (q *PriorityQueue[T]) Peek() (T, bool) {
	if len(q.items) == 0 {
		var zero T
		return zero, false
	}
	return q.items[0], true
}

// Pop retire et renvoie l'élément le plus prioritaire, en O(log n).
func (q *PriorityQueue[T]) Pop() (T, bool) {
	var zero T
	if len(q.items) == 0 {
		return zero, false
	}
	top := q.items[0]
	last := len(q.items) - 1
	q.items[0] = q.items[last]
	q.items[last] = zero // ne pas retenir l'ancien élément (pointeurs)
	q.items = q.items[:last]
	i := 0
	for {
		l, r, best := 2*i+1, 2*i+2, i
		if l < len(q.items) && q.less(q.items[l], q.items[best]) {
			best = l
		}
		if r < len(q.items) && q.less(q.items[r], q.items[best]) {
			best = r
		}
		if best == i {
			break
		}
		q.items[i], q.items[best] = q.items[best], q.items[i]
		i = best
	}
	return top, true
}

// ---- Jalon 2 : regrouper et découper ----

// GroupBy range items par clé, en gardant l'ordre d'origine dans chaque groupe.
func GroupBy[T any, K comparable](items []T, key func(T) K) map[K][]T {
	out := make(map[K][]T)
	for _, it := range items {
		k := key(it)
		out[k] = append(out[k], it)
	}
	return out
}

// Partition sépare items en deux : ceux qui vérifient keep, puis les autres.
func Partition[T any](items []T, keep func(T) bool) (yes, no []T) {
	for _, it := range items {
		if keep(it) {
			yes = append(yes, it)
		} else {
			no = append(no, it)
		}
	}
	return yes, no
}

// Batch découpe items en paquets de size éléments au plus (size < 1 compte comme 1).
// Les paquets ne partagent pas la mémoire de items.
func Batch[T any](items []T, size int) [][]T {
	size = max(size, 1)
	var out [][]T
	for start := 0; start < len(items); start += size {
		end := min(start+size, len(items))
		out = append(out, append([]T(nil), items[start:end]...))
	}
	return out
}

// ---- Jalon 3 : des itérateurs paresseux ----

// Drain retire les éléments par ordre de priorité, un par tour de boucle.
// Un break laisse les éléments non lus dans la file.
func (q *PriorityQueue[T]) Drain() iter.Seq[T] {
	return func(yield func(T) bool) {
		for q.Len() > 0 {
			v, _ := q.Pop()
			if !yield(v) {
				return
			}
		}
	}
}

// Batches regroupe les valeurs de seq par paquets de size (size < 1 compte comme 1),
// sans lire plus de valeurs que nécessaire. Chaque paquet est un nouveau slice.
func Batches[T any](seq iter.Seq[T], size int) iter.Seq[[]T] {
	size = max(size, 1)
	return func(yield func([]T) bool) {
		batch := make([]T, 0, size)
		for v := range seq {
			batch = append(batch, v)
			if len(batch) == size {
				if !yield(batch) {
					return
				}
				batch = make([]T, 0, size)
			}
		}
		if len(batch) > 0 {
			yield(batch)
		}
	}
}
