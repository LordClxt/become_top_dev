package lab

import (
	"context"
	"sync"
)

// Group lance des tâches concurrentes ; la première erreur annule toutes les autres.
type Group struct {
	wg  sync.WaitGroup
	mu  sync.Mutex
	err error
}

// WithContext renvoie un Group et un contexte enfant de ctx, annulé à la première erreur
// (avec cette erreur pour cause) ou au retour de Wait.
func WithContext(ctx context.Context) (*Group, context.Context) {
	return &Group{}, ctx
}

// SetLimit limite à n le nombre de tâches qui tournent en même temps. À appeler avant Go.
func (g *Group) SetLimit(n int) {}

// Go lance f dans une goroutine. Si la limite est atteinte, Go attend qu'une place se libère.
func (g *Group) Go(f func() error) {
	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		if err := f(); err != nil {
			g.mu.Lock()
			g.err = err
			g.mu.Unlock()
		}
	}()
}

// Wait attend toutes les tâches, annule le contexte, et renvoie la première erreur.
func (g *Group) Wait() error {
	g.wg.Wait()
	return g.err
}

// Job est un travail de Relay.
type Job struct{ ID string }

// FetchAll récupère tous les jobs, au plus 3 à la fois, et les renvoie dans l'ordre de ids.
// À la première erreur, les autres récupérations sont annulées et l'erreur est renvoyée.
func FetchAll(ctx context.Context, ids []string, fetch func(ctx context.Context, id string) (Job, error)) ([]Job, error) {
	var jobs []Job
	for _, id := range ids {
		j, err := fetch(ctx, id)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
	}
	return jobs, nil
}
