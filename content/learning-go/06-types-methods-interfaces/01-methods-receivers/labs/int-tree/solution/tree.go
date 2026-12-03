// Package lab : un arbre binaire de recherche d'identifiants de jobs, et un compteur de traitements.
package lab

// IntTree est un arbre binaire de recherche ; l'arbre vide est un *IntTree nil.
type IntTree struct {
	val         int
	left, right *IntTree
}

// Insert ajoute v (sans doublon) et renvoie l'arbre résultant.
func (it *IntTree) Insert(v int) *IntTree {
	if it == nil {
		return &IntTree{val: v}
	}
	if v < it.val {
		it.left = it.left.Insert(v)
	} else if v > it.val {
		it.right = it.right.Insert(v)
	}
	return it
}

// Contains dit si v est dans l'arbre.
func (it *IntTree) Contains(v int) bool {
	switch {
	case it == nil:
		return false
	case v < it.val:
		return it.left.Contains(v)
	case v > it.val:
		return it.right.Contains(v)
	}
	return true
}

// Len renvoie le nombre de valeurs.
func (it *IntTree) Len() int {
	if it == nil {
		return 0
	}
	return 1 + it.left.Len() + it.right.Len()
}

// InOrder renvoie les valeurs dans l'ordre croissant.
func (it *IntTree) InOrder() []int {
	var out []int
	it.walk(func(v int) { out = append(out, v) })
	return out
}

func (it *IntTree) walk(visit func(int)) {
	if it == nil {
		return
	}
	it.left.walk(visit)
	visit(it.val)
	it.right.walk(visit)
}

// Tally compte les jobs traités par worker.
type Tally struct {
	counts map[string]int
	total  int
}

// Record compte un job de plus pour ce worker.
func (t *Tally) Record(worker string) {
	if t.counts == nil {
		t.counts = map[string]int{}
	}
	t.counts[worker]++
	t.total++
}

// Count renvoie le nombre de jobs de ce worker.
func (t *Tally) Count(worker string) int { return t.counts[worker] }

// Total renvoie le nombre total de jobs.
func (t *Tally) Total() int { return t.total }
