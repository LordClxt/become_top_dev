// Package jobs définit les jobs de Relay et leur validation.
package jobs

import (
	"errors"
	"fmt"
)

// ErrInvalid signale un job dont l'identifiant ou la priorité est invalide.
var ErrInvalid = errors.New("invalid job")

// Job est un travail à exécuter. Priority va de 1 (urgent) à 5.
type Job struct {
	ID       string
	Priority int
}

// New crée un job valide, ou renvoie une erreur qui enveloppe ErrInvalid.
func New(id string, priority int) (Job, error) {
	if id == "" || !validPriority(priority) {
		return Job{}, fmt.Errorf("%w: id %q, priority %d", ErrInvalid, id, priority)
	}
	return Job{ID: id, Priority: priority}, nil
}

func validPriority(p int) bool { return p >= 1 && p <= 5 }
