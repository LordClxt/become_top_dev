package lab

import (
	"context"
	"errors"
	"time"
)

var (
	// ErrNoTime signale qu'il ne reste pas assez de temps pour lancer un appel.
	ErrNoTime = errors.New("not enough time left")
	// ErrBudget est la cause d'un contexte arrêté par sa propre échéance, et non par celle du parent.
	ErrBudget = errors.New("call exceeded its time budget")
)

// Remaining renvoie le temps qui reste avant l'échéance de ctx, et false s'il n'y en a pas.
func Remaining(ctx context.Context) (time.Duration, bool) {
	d, ok := ctx.Deadline()
	if !ok {
		return 0, false
	}
	return time.Until(d), true
}

// Reserve crée un contexte pour un appel, en gardant keep pour la suite du travail de l'appelant.
// L'échéance de l'enfant est la plus proche de : échéance du parent moins keep, et maintenant plus max.
// Quand c'est cette échéance qui arrête l'enfant, sa cause est ErrBudget.
// S'il reste moins que keep, Reserve renvoie ErrNoTime sans créer de contexte.
func Reserve(ctx context.Context, keep, max time.Duration) (context.Context, context.CancelFunc, error) {
	deadline := time.Now().Add(max)
	if d, ok := ctx.Deadline(); ok {
		if time.Until(d) <= keep {
			return nil, nil, ErrNoTime
		}
		if limit := d.Add(-keep); limit.Before(deadline) {
			deadline = limit
		}
	}
	child, cancel := context.WithDeadlineCause(ctx, deadline, ErrBudget)
	return child, cancel, nil
}

// Score additionne f(x) pour chaque élément de items. Il vérifie le contexte tous les 64 éléments,
// et renvoie alors la somme partielle, le nombre d'éléments traités et la cause de l'arrêt.
func Score(ctx context.Context, items []int, f func(int) int) (sum, n int, err error) {
	for i, x := range items {
		if i%64 == 0 {
			if err := context.Cause(ctx); err != nil {
				return sum, i, err
			}
		}
		sum += f(x)
	}
	return sum, len(items), nil
}
