// Package jobs retrouve le type d'un job à partir de son nom, pour que les
// workers de Relay puissent exécuter un job stocké dans la file.
package jobs

import (
	"context"
	"encoding/json"
	"errors"
)

// Job est un travail exécuté par un worker. Le type concret est une structure
// (ou un pointeur vers une structure) dont les champs exportés sont stockés en JSON.
type Job interface {
	Handle(ctx context.Context) error
}

// Namer permet à un job de choisir un nom stable, qui survit à un renommage du type.
type Namer interface {
	JobName() string
}

// Payload est ce que la file stocke pour un job.
type Payload struct {
	Name string          `json:"name"`
	Data json.RawMessage `json:"data"`
}

var (
	ErrNilJob     = errors.New("jobs: nil job")
	ErrNotStruct  = errors.New("jobs: job type must be a struct or a pointer to a struct")
	ErrDuplicate  = errors.New("jobs: duplicate job name")
	ErrUnknownJob = errors.New("jobs: unknown job name")
	ErrBadPayload = errors.New("jobs: malformed payload")
	ErrNotStored  = errors.New("jobs: field cannot be stored as JSON")
)
