package lab

import (
	"fmt"
	"time"
)

// Job est un job de Relay.
type Job struct {
	ID        string
	Status    string
	Attempts  int
	UpdatedAt time.Time
}

// JobStore lit et enregistre des jobs.
type JobStore interface {
	Get(id string) (Job, bool)
	Save(j Job) error
}

// Logger écrit un message.
type Logger interface {
	Log(msg string)
}

// LoggerFunc adapte une fonction en Logger.
type LoggerFunc func(msg string)

// Log écrit le message.
func (f LoggerFunc) Log(msg string) { f(msg) }

// Service relance les jobs en échec.
type Service struct {
	store JobStore
	log   Logger
	now   func() time.Time
}

// NewService crée le service à partir de ses dépendances.
func NewService(store JobStore, logger Logger, now func() time.Time) *Service {
	return &Service{store: store, log: logger, now: now}
}

// Retry remet en file un job en échec.
func (s *Service) Retry(id string) error {
	j, ok := s.store.Get(id)
	if !ok {
		return fmt.Errorf("job %q not found", id)
	}
	if j.Status != "failed" {
		return fmt.Errorf("job %q is %s, not failed", id, j.Status)
	}
	j.Status = "queued"
	j.Attempts++
	j.UpdatedAt = s.now()
	if err := s.store.Save(j); err != nil {
		return err
	}
	s.log.Log(fmt.Sprintf("retry %s (attempt %d)", j.ID, j.Attempts))
	return nil
}
