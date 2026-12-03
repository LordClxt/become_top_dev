package lab

// Cache mémorise des valeurs calculées, par clé.
type Cache[K comparable, V any] struct {
	data   map[K]V
	misses int
}

// NewCache crée un cache vide.
func NewCache[K comparable, V any]() *Cache[K, V] {
	return &Cache[K, V]{data: map[K]V{}}
}

// GetOrCompute renvoie la valeur de k, en la calculant avec compute la première fois.
func (c *Cache[K, V]) GetOrCompute(k K, compute func() V) V {
	if v, ok := c.data[k]; ok {
		return v
	}
	c.misses++
	v := compute()
	c.data[k] = v
	return v
}

// Misses renvoie le nombre de calculs effectués.
func (c *Cache[K, V]) Misses() int { return c.misses }
