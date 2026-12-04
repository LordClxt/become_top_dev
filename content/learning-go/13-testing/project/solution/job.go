// Package relay est le cœur du service de jobs. Le code de ce module est
// correct : ton travail est d'écrire les tests qui le protègent.
package relay

import (
	"errors"
	"fmt"
	"time"
)

// Job est une tâche à exécuter.
type Job struct {
	ID       string `json:"id,omitempty"`
	Kind     string `json:"kind"`
	Payload  string `json:"payload"`
	Priority int    `json:"priority"`
}

// Les erreurs de validation.
var (
	ErrKind     = errors.New("relay: unknown job kind")
	ErrPayload  = errors.New("relay: payload too large")
	ErrPriority = errors.New("relay: priority out of range")
)

// Kinds liste les sortes de jobs acceptées.
var Kinds = []string{"email", "resize", "webhook"}

// MaxPayload est la taille maximale du payload, en octets.
const MaxPayload = 4096

// Validate vérifie un job avant sa mise en file : une sorte connue, un payload
// d'au plus MaxPayload octets, une priorité de 0 à 9.
func Validate(j Job) error {
	known := false
	for _, k := range Kinds {
		if j.Kind == k {
			known = true
			break
		}
	}
	if !known {
		return fmt.Errorf("%w: %q", ErrKind, j.Kind)
	}
	if len(j.Payload) > MaxPayload {
		return fmt.Errorf("%w: %d bytes", ErrPayload, len(j.Payload))
	}
	if j.Priority < 0 || j.Priority > 9 {
		return fmt.Errorf("%w: %d", ErrPriority, j.Priority)
	}
	return nil
}

// Backoff renvoie l'attente avant la tentative numéro attempt (1 pour la
// première reprise) : 100 ms, puis le double à chaque fois, sans dépasser 10 s.
// Une valeur d'attempt inférieure à 1 donne 0.
func Backoff(attempt int) time.Duration {
	if attempt < 1 {
		return 0
	}
	d := 100 * time.Millisecond
	for i := 1; i < attempt; i++ {
		d *= 2
		if d >= 10*time.Second {
			return 10 * time.Second
		}
	}
	return d
}
