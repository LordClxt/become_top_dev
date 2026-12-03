package lab

import "errors"

// ValidationError dit quel champ d'un job est invalide.
type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Reason }

// ErrQueueFull est renvoyée quand la file ne peut plus accepter de job.
var ErrQueueFull = errors.New("queue full")
