package lab

import (
	"encoding/json"
	"strconv"
	"sync"
	"time"
)

// Job est un travail confié à Relay.
type Job struct {
	ID        string          `json:"id"`
	Kind      string          `json:"kind"`
	Priority  int             `json:"priority"`
	Payload   json.RawMessage `json:"payload,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}

// Store garde les jobs en mémoire. Ce fichier est fourni : ne le modifie pas.
type Store struct {
	Now  func() time.Time
	mu   sync.Mutex
	jobs []Job
}

// Add donne un identifiant (j1, j2…) et une date au job, puis l'enregistre.
func (s *Store) Add(jobs ...Job) []Job {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Job, 0, len(jobs))
	for _, j := range jobs {
		j.ID = "j" + strconv.Itoa(len(s.jobs)+1)
		j.CreatedAt = s.Now().UTC()
		s.jobs = append(s.jobs, j)
		out = append(out, j)
	}
	return out
}

// Get renvoie le job id.
func (s *Store) Get(id string) (Job, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, j := range s.jobs {
		if j.ID == id {
			return j, true
		}
	}
	return Job{}, false
}

// All renvoie une copie de tous les jobs, dans l'ordre d'ajout.
func (s *Store) All() []Job {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Job(nil), s.jobs...)
}
