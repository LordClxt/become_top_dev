package lab

import (
	"context"
	"sync"
)

// Group lance des tâches concurrentes ; la première erreur annule toutes les autres.
type Group struct {
	cancel context.CancelCauseFunc
	wg     sync.WaitGroup
	once   sync.Once
	err    error
	sem    chan struct{}
}

// WithContext renvoie un Group et un contexte enfant de ctx, annulé à la première erreur
// (avec cette erreur pour cause) ou au retour de Wait.
func WithContext(ctx context.Context) (*Group, context.Context) {
	ctx, cancel := context.WithCancelCause(ctx)
	return &Group{cancel: cancel}, ctx
}

// SetLimit limite à n le nombre de tâches qui tournent en même temps. À appeler avant Go.
func (g *Group) SetLimit(n int) {
	g.sem = make(chan struct{}, n)
}

// Go lance f dans une goroutine. Si la limite est atteinte, Go attend qu'une place se libère.
func (g *Group) Go(f func() error) {
	if g.sem != nil {
		g.sem <- struct{}{}
	}
	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		if g.sem != nil {
			defer func() { <-g.sem }()
		}
		if err := f(); err != nil {
			g.once.Do(func() {
				g.err = err
				if g.cancel != nil {
					g.cancel(err)
				}
			})
		}
	}()
}

// Wait attend toutes les tâches, annule le contexte, et renvoie la première erreur.
func (g *Group) Wait() error {
	g.wg.Wait()
	if g.cancel != nil {
		g.cancel(g.err)
	}
	return g.err
}

// Job est un travail de Relay.
type Job struct{ ID string }

// FetchAll récupère tous les jobs, au plus 3 à la fois, et les renvoie dans l'ordre de ids.
// À la première erreur, les autres récupérations sont annulées et l'erreur est renvoyée.
func FetchAll(ctx context.Context, ids []string, fetch func(ctx context.Context, id string) (Job, error)) ([]Job, error) {
	g, ctx := WithContext(ctx)
	g.SetLimit(3)
	jobs := make([]Job, len(ids))
	for i, id := range ids {
		g.Go(func() error {
			j, err := fetch(ctx, id)
			if err != nil {
				return err
			}
			jobs[i] = j
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return jobs, nil
}
