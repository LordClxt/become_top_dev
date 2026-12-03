// Package lab : un arbre binaire de recherche d'identifiants de jobs, et un compteur de traitements.
package lab

// IntTree est un arbre binaire de recherche ; l'arbre vide est un *IntTree nil.
type IntTree struct {
	val         int
	left, right *IntTree
}

// Insert ajoute v (sans doublon) et renvoie l'arbre résultant.
func (it IntTree) Insert(v int) *IntTree {
	if v < it.val {
		it.left = it.left.Insert(v)
	} else if v > it.val {
		it.right = it.right.Insert(v)
	}
	return &it
}

// Contains dit si v est dans l'arbre.
func (it IntTree) Contains(v int) bool {
	if v < it.val {
		return it.left.Contains(v)
	}
	if v > it.val {
		return it.right.Contains(v)
	}
	return true
}

// Len renvoie le nombre de valeurs.
func (it IntTree) Len() int {
	return 1 + it.left.Len() + it.right.Len()
}

// InOrder renvoie les valeurs dans l'ordre croissant.
func (it IntTree) InOrder() []int {
	return nil
}

// Tally compte les jobs traités par worker.
type Tally struct {
	counts map[string]int
	total  int
}

// Record compte un job de plus pour ce worker.
func (t Tally) Record(worker string) {
	if t.counts == nil {
		t.counts = map[string]int{}
	}
	t.counts[worker]++
	t.total++
}

// Count renvoie le nombre de jobs de ce worker.
func (t Tally) Count(worker string) int { return t.counts[worker] }

// Total renvoie le nombre total de jobs.
func (t Tally) Total() int { return t.total }
