package lab

import "time"

// Request est une requête HTTP mesurée.
type Request struct {
	Route   string
	Latency time.Duration
}

// Summary résume les latences d'un ensemble de requêtes.
type Summary struct {
	Count    int
	Min, Max time.Duration
}

// Dashboard affiche les statistiques de latence de Relay.
type Dashboard struct {
	reqs  []Request
	cache *Cache[string, Summary]
}

// NewDashboard crée un tableau de bord sur reqs.
func NewDashboard(reqs []Request) *Dashboard {
	return &Dashboard{reqs: reqs, cache: NewCache[string, Summary]()}
}

// Requests renvoie toutes les requêtes du tableau de bord.
func (d *Dashboard) Requests() []Request { return d.reqs }

// Summarize calcule le résumé des requêtes de route ("" = toutes les routes).
func (d *Dashboard) Summarize(route string) Summary {
	reqs := d.reqs
	if route != "" {
		reqs = Filter(d.reqs, func(r Request) bool { return r.Route == route })
	}
	lat := Map(reqs, func(r Request) time.Duration { return r.Latency })
	minL, _ := Min(lat)
	maxL, _ := Max(lat)
	return Summary{Count: len(reqs), Min: minL, Max: maxL}
}

// Cached renvoie le résumé d'une route, calculé une seule fois par route.
func (d *Dashboard) Cached(route string) Summary {
	// Une clé comparable à la compilation : Cache[any, …] acceptait un []string
	// et paniquait à l'exécution (hash of unhashable type).
	return d.cache.GetOrCompute(route, func() Summary { return d.Summarize(route) })
}

// Misses renvoie le nombre de résumés calculés par Cached.
func (d *Dashboard) Misses() int { return d.cache.Misses() }

// Slow renvoie les requêtes plus lentes que limit.
func (d *Dashboard) Slow(limit time.Duration) []Request {
	return Filter(d.reqs, func(r Request) bool { return r.Latency > limit })
}
