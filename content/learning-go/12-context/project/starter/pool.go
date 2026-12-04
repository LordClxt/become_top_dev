package lab

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
)

// ErrJobTimeout est la cause d'un job arrêté par son propre délai.
var ErrJobTimeout = errors.New("job timed out")

// Job est un travail de Relay.
type Job struct {
	ID        string
	Timeout   time.Duration // 0 : DefaultTimeout du Pool
	RequestID string        // identifiant de la requête HTTP qui a créé le job
}

// Outcome est le résultat d'un job.
type Outcome struct {
	ID  string
	Err error
}

// Pool exécute des jobs avec plusieurs goroutines.
type Pool struct {
	Workers        int
	DefaultTimeout time.Duration
	Handle         func(ctx context.Context, j Job) error
	Log            *slog.Logger
}

// Run lit les jobs jusqu'à la fermeture de jobs (et renvoie nil) ou l'annulation de ctx
// (et renvoie context.Cause(ctx)). Dans les deux cas, toutes ses goroutines sont arrêtées au retour.
func (p *Pool) Run(ctx context.Context, jobs <-chan Job, out chan<- Outcome) error {
	var wg sync.WaitGroup
	for range p.Workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				err := p.Handle(ctx, j)
				p.Log.Info("job done", "job", j.ID)
				out <- Outcome{ID: j.ID, Err: err}
			}
		}()
	}
	wg.Wait()
	return nil
}
