package lab

import (
	"cmp"
	"iter"
)

type node[K cmp.Ordered, V any] struct {
	key         K
	val         V
	left, right *node[K, V]
	height      int
}

// OrderedMap est une map triée par clé, sur un arbre AVL. Sa valeur zéro est vide et utilisable.
type OrderedMap[K cmp.Ordered, V any] struct {
	root *node[K, V]
	n    int
}

func height[K cmp.Ordered, V any](n *node[K, V]) int {
	if n == nil {
		return 0
	}
	return n.height
}

func fix[K cmp.Ordered, V any](n *node[K, V]) {
	n.height = 1 + max(height(n.left), height(n.right))
}

func rotateRight[K cmp.Ordered, V any](n *node[K, V]) *node[K, V] {
	l := n.left
	n.left = l.right
	l.right = n
	fix(n)
	fix(l)
	return l
}

func rotateLeft[K cmp.Ordered, V any](n *node[K, V]) *node[K, V] {
	r := n.right
	n.right = r.left
	r.left = n
	fix(n)
	fix(r)
	return r
}

func balance[K cmp.Ordered, V any](n *node[K, V]) *node[K, V] {
	fix(n)
	switch bf := height(n.left) - height(n.right); {
	case bf > 1:
		if height(n.left.left) < height(n.left.right) {
			n.left = rotateLeft(n.left)
		}
		return rotateRight(n)
	case bf < -1:
		if height(n.right.right) < height(n.right.left) {
			n.right = rotateRight(n.right)
		}
		return rotateLeft(n)
	}
	return n
}

// Len renvoie le nombre de clés.
func (m *OrderedMap[K, V]) Len() int { return m.n }

// Height renvoie la hauteur de l'arbre (0 si vide).
func (m *OrderedMap[K, V]) Height() int { return height(m.root) }

// Put associe v à k et indique si une valeur existante a été remplacée.
func (m *OrderedMap[K, V]) Put(k K, v V) (replaced bool) {
	var put func(n *node[K, V]) *node[K, V]
	put = func(n *node[K, V]) *node[K, V] {
		if n == nil {
			m.n++
			return &node[K, V]{key: k, val: v, height: 1}
		}
		switch c := cmp.Compare(k, n.key); {
		case c < 0:
			n.left = put(n.left)
		case c > 0:
			n.right = put(n.right)
		default:
			n.val = v
			replaced = true
			return n
		}
		return balance(n)
	}
	m.root = put(m.root)
	return replaced
}

// Get renvoie la valeur de k.
func (m *OrderedMap[K, V]) Get(k K) (V, bool) {
	for n := m.root; n != nil; {
		switch c := cmp.Compare(k, n.key); {
		case c < 0:
			n = n.left
		case c > 0:
			n = n.right
		default:
			return n.val, true
		}
	}
	var zero V
	return zero, false
}

// Delete retire k et indique s'il était présent.
func (m *OrderedMap[K, V]) Delete(k K) bool {
	found := false
	var del func(n *node[K, V], k K) *node[K, V]
	del = func(n *node[K, V], k K) *node[K, V] {
		if n == nil {
			return nil
		}
		switch c := cmp.Compare(k, n.key); {
		case c < 0:
			n.left = del(n.left, k)
		case c > 0:
			n.right = del(n.right, k)
		default:
			found = true
			if n.left == nil {
				return n.right
			}
			if n.right == nil {
				return n.left
			}
			succ := n.right
			for succ.left != nil {
				succ = succ.left
			}
			n.key, n.val = succ.key, succ.val
			n.right = del(n.right, succ.key)
		}
		return balance(n)
	}
	m.root = del(m.root, k)
	if found {
		m.n--
	}
	return found
}

// All parcourt les paires par clé croissante.
func (m *OrderedMap[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		var walk func(n *node[K, V]) bool
		walk = func(n *node[K, V]) bool {
			if n == nil {
				return true
			}
			return walk(n.left) && yield(n.key, n.val) && walk(n.right)
		}
		walk(m.root)
	}
}

// Backward parcourt les paires par clé décroissante.
func (m *OrderedMap[K, V]) Backward() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		var walk func(n *node[K, V]) bool
		walk = func(n *node[K, V]) bool {
			if n == nil {
				return true
			}
			return walk(n.right) && yield(n.key, n.val) && walk(n.left)
		}
		walk(m.root)
	}
}

// Range parcourt les paires dont la clé est dans [lo, hi), par clé croissante,
// sans visiter les sous-arbres hors de l'intervalle.
func (m *OrderedMap[K, V]) Range(lo, hi K) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		var walk func(n *node[K, V]) bool
		walk = func(n *node[K, V]) bool {
			if n == nil {
				return true
			}
			if lo < n.key && !walk(n.left) {
				return false
			}
			if lo <= n.key && n.key < hi && !yield(n.key, n.val) {
				return false
			}
			if n.key < hi {
				return walk(n.right)
			}
			return true
		}
		walk(m.root)
	}
}

// Floor renvoie la plus grande clé <= k.
func (m *OrderedMap[K, V]) Floor(k K) (K, V, bool) {
	var best *node[K, V]
	for n := m.root; n != nil; {
		if n.key <= k {
			best = n
			n = n.right
		} else {
			n = n.left
		}
	}
	if best == nil {
		var zk K
		var zv V
		return zk, zv, false
	}
	return best.key, best.val, true
}

// Ceil renvoie la plus petite clé >= k.
func (m *OrderedMap[K, V]) Ceil(k K) (K, V, bool) {
	var best *node[K, V]
	for n := m.root; n != nil; {
		if n.key >= k {
			best = n
			n = n.left
		} else {
			n = n.right
		}
	}
	if best == nil {
		var zk K
		var zv V
		return zk, zv, false
	}
	return best.key, best.val, true
}
