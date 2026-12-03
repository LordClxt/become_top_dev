package lab

import (
	"cmp"
	"iter"
)

// OrderedMap est une map triée par clé, sur un arbre équilibré. Sa valeur zéro est vide et utilisable.
type OrderedMap[K cmp.Ordered, V any] struct {
	// TODO
}

// Len renvoie le nombre de clés.
func (m *OrderedMap[K, V]) Len() int { return 0 }

// Height renvoie la hauteur de l'arbre (0 si vide, 1 pour une seule clé).
func (m *OrderedMap[K, V]) Height() int { return 0 }

// Put associe v à k et indique si une valeur existante a été remplacée.
func (m *OrderedMap[K, V]) Put(k K, v V) (replaced bool) { return false }

// Get renvoie la valeur de k.
func (m *OrderedMap[K, V]) Get(k K) (V, bool) {
	var zero V
	return zero, false
}

// Delete retire k et indique s'il était présent.
func (m *OrderedMap[K, V]) Delete(k K) bool { return false }

// All parcourt les paires par clé croissante.
func (m *OrderedMap[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {}
}

// Backward parcourt les paires par clé décroissante.
func (m *OrderedMap[K, V]) Backward() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {}
}

// Range parcourt les paires dont la clé est dans [lo, hi), par clé croissante.
func (m *OrderedMap[K, V]) Range(lo, hi K) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {}
}

// Floor renvoie la plus grande clé <= k.
func (m *OrderedMap[K, V]) Floor(k K) (K, V, bool) {
	var zk K
	var zv V
	return zk, zv, false
}

// Ceil renvoie la plus petite clé >= k.
func (m *OrderedMap[K, V]) Ceil(k K) (K, V, bool) {
	var zk K
	var zv V
	return zk, zv, false
}

var _ = cmp.Compare[int]
