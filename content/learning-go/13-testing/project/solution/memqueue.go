package relay

import (
	"context"
	"strconv"
	"sync"
)

// MemQueue est une file en mémoire, de capacité fixe, sûre pour un usage
// concurrent. Les identifiants sont "job-1", "job-2"… dans l'ordre d'arrivée.
type MemQueue struct {
	mu    sync.Mutex
	cap   int
	next  int
	jobs  map[string]Job
	order []string
}

// NewMemQueue renvoie une file vide qui accepte au plus capacity jobs en attente.
func NewMemQueue(capacity int) *MemQueue {
	return &MemQueue{cap: capacity, jobs: map[string]Job{}}
}

// Enqueue ajoute j et renvoie son identifiant, ou ErrFull.
func (q *MemQueue) Enqueue(ctx context.Context, j Job) (string, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.order) >= q.cap {
		return "", ErrFull
	}
	q.next++
	j.ID = "job-" + strconv.Itoa(q.next)
	q.jobs[j.ID] = j
	q.order = append(q.order, j.ID)
	return j.ID, nil
}

// Get renvoie le job id, ou ErrNotFound.
func (q *MemQueue) Get(ctx context.Context, id string) (Job, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	j, ok := q.jobs[id]
	if !ok {
		return Job{}, ErrNotFound
	}
	return j, nil
}

// Take retire et renvoie le plus ancien job en attente de la plus haute
// priorité (9 passe avant 0), et false si la file est vide.
func (q *MemQueue) Take() (Job, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	best := -1
	for i, id := range q.order {
		if best == -1 || q.jobs[id].Priority > q.jobs[q.order[best]].Priority {
			best = i
		}
	}
	if best == -1 {
		return Job{}, false
	}
	id := q.order[best]
	q.order = append(q.order[:best], q.order[best+1:]...)
	return q.jobs[id], true
}

// Len renvoie le nombre de jobs en attente.
func (q *MemQueue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.order)
}
