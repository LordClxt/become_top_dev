package lab

// Queue est une file de jobs de capacité fixe.
type Queue struct {
	Cap  int
	jobs []Job
}

// Enqueue ajoute un job, ou renvoie ErrQueueFull si la file est pleine.
func (q *Queue) Enqueue(j Job) error {
	if len(q.jobs) >= q.Cap {
		return ErrQueueFull // la même valeur à chaque fois : comparable avec ==
	}
	q.jobs = append(q.jobs, j)
	return nil
}

// Len renvoie le nombre de jobs en file.
func (q *Queue) Len() int { return len(q.jobs) }
