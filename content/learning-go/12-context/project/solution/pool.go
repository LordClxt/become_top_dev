package lab

import (
	"context"
	"errors"
	"fmt"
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
			for {
				select {
				case <-ctx.Done():
					return
				case j, ok := <-jobs:
					if !ok {
						return
					}
					o := Outcome{ID: j.ID, Err: p.run(ctx, j)}
					select {
					case out <- o:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
	}
	wg.Wait()
	return context.Cause(ctx)
}

func (p *Pool) run(ctx context.Context, j Job) error {
	if j.RequestID != "" {
		ctx = ContextWithRequestID(ctx, j.RequestID)
	}
	timeout := j.Timeout
	if timeout == 0 {
		timeout = p.DefaultTimeout
	}
	ctx, cancel := context.WithTimeoutCause(ctx, timeout, ErrJobTimeout)
	defer cancel()
	start := time.Now()
	err := p.Handle(ctx, j)
	if err != nil && ctx.Err() != nil {
		err = fmt.Errorf("job %s: %w", j.ID, context.Cause(ctx))
	}
	level := slog.LevelInfo
	if err != nil {
		level = slog.LevelWarn
	}
	attrs := []slog.Attr{slog.String("job", j.ID), slog.Duration("duration", time.Since(start))}
	if err != nil {
		attrs = append(attrs, slog.String("error", err.Error()))
	}
	p.Log.LogAttrs(ctx, level, "job done", attrs...)
	return err
}
