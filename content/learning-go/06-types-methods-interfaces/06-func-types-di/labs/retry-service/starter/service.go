package lab

import (
	"fmt"
	"log"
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
func (f LoggerFunc) Log(msg string) {
	// TODO
}

// defaultStore est le stockage branché au démarrage.
var defaultStore = NewMemStore()

// Service relance les jobs en échec.
type Service struct{}

// NewService crée le service.
func NewService(store JobStore, logger Logger, now func() time.Time) *Service {
	return &Service{}
}

// Retry remet en file un job en échec.
func (s *Service) Retry(id string) error {
	j, ok := defaultStore.Get(id)
	if !ok {
		return fmt.Errorf("job %q not found", id)
	}
	if j.Status != "failed" {
		return fmt.Errorf("job %q is %s, not failed", id, j.Status)
	}
	j.Status = "queued"
	j.Attempts++
	j.UpdatedAt = time.Now()
	if err := defaultStore.Save(j); err != nil {
		return err
	}
	log.Printf("retry %s (attempt %d)", j.ID, j.Attempts)
	return nil
}
