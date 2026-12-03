package queue

import (
	"lab/jobs"
	"lab/queue/internal/codec"
)

type Queue struct {
	items []jobs.Job
}

func New() *Queue { return &Queue{} }

func (q *Queue) Push(j jobs.Job) error {
	if err := j.Validate(); err != nil {
		return err
	}
	q.items = append(q.items, j)
	return nil
}

func (q *Queue) Pop() (jobs.Job, bool) {
	if len(q.items) == 0 {
		return jobs.Job{}, false
	}
	j := q.items[0]
	q.items = q.items[1:]
	return j, true
}

func (q *Queue) Len() int { return len(q.items) }

func (q *Queue) Snapshot() []string {
	out := make([]string, len(q.items))
	for i, j := range q.items {
		out[i] = codec.Encode(j.ID, j.Priority)
	}
	return out
}
