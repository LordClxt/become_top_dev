// Package jobs définit les jobs de Relay et leur validation.
package jobs

import (
	"errors"
	"fmt"
)

// ErrInvalid signale un job sans identifiant ou dont la priorité n'est pas entre 1 et 5.
var ErrInvalid = errors.New("invalid job")

// Job est un travail à exécuter. Priority va de 1 (urgent) à 5.
type Job struct {
	ID       string
	Priority int
}

// Validate renvoie [ErrInvalid] si le job est incomplet.
func (j Job) Validate() error {
	if j.ID == "" || j.Priority < 1 || j.Priority > 5 {
		return ErrInvalid
	}
	return nil
}

// String renvoie le job pour les logs, par exemple "j1 (P2)".
func (j Job) String() string { return fmt.Sprintf("%s (P%d)", j.ID, j.Priority) }
