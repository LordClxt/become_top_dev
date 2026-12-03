package jobs

import (
	"errors"

	"lab/queue"
	"lab/queue/internal/codec"
)

var ErrInvalid = errors.New("invalid job")

type Job struct {
	ID       string
	Priority int
}

func (j Job) Validate() error {
	if j.ID == "" || j.Priority < 1 || j.Priority > 5 {
		return ErrInvalid
	}
	return nil
}

// affichage pour les logs
func (j Job) String() string { return codec.Encode(j.ID, j.Priority) }

// soumet le job
func (j Job) Submit(q *queue.Queue) error {
	return q.Push(j)
}
