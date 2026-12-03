package lab

import (
	"errors"
	"fmt"
	"strings"
)

// Tout Relay tient dans ce fichier. Déplace le code dans les packages jobs et textfmt.

var ErrInvalidJob = errors.New("invalid job")

type Job struct {
	ID       string
	Priority int
}

func ValidPriority(p int) bool { return p >= 1 && p <= 5 }

func NewJob(id string, priority int) (Job, error) {
	if id == "" || !ValidPriority(priority) {
		return Job{}, fmt.Errorf("%w: id %q, priority %d", ErrInvalidJob, id, priority)
	}
	return Job{ID: id, Priority: priority}, nil
}

func FormatJob(j Job) string { return fmt.Sprintf("%s [P%d]", j.ID, j.Priority) }

// Summary renvoie "2 jobs: j1 [P2], j2 [P5]".
func Summary(js []Job) string {
	parts := make([]string, len(js))
	for i, j := range js {
		parts[i] = FormatJob(j)
	}
	return fmt.Sprintf("%d jobs: %s", len(js), strings.Join(parts, ", "))
}
