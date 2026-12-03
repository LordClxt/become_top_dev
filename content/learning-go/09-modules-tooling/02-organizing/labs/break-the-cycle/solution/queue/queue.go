// Package queue range les jobs en attente, dans l'ordre d'arrivée.
package queue

import (
	"lab/jobs"
	"lab/queue/internal/codec"
)

// Queue est une file de jobs ; sa valeur zéro n'est pas utilisable, crée-la avec [New].
type Queue struct {
	items []jobs.Job
}

// New crée une file vide.
func New() *Queue { return &Queue{} }

// Push valide j puis l'ajoute en fin de file.
func (q *Queue) Push(j jobs.Job) error {
	if err := j.Validate(); err != nil {
		return err
	}
	q.items = append(q.items, j)
	return nil
}

// Pop retire et renvoie le plus ancien job, ou false si la file est vide.
func (q *Queue) Pop() (jobs.Job, bool) {
	if len(q.items) == 0 {
		return jobs.Job{}, false
	}
	j := q.items[0]
	q.items = q.items[1:]
	return j, true
}

// Len renvoie le nombre de jobs en attente.
func (q *Queue) Len() int { return len(q.items) }

// Snapshot renvoie les jobs encodés pour la sauvegarde, par exemple "j1|2".
func (q *Queue) Snapshot() []string {
	out := make([]string, len(q.items))
	for i, j := range q.items {
		out[i] = codec.Encode(j.ID, j.Priority)
	}
	return out
}
