package lab

import "iter"

// Job est un travail soumis à Relay.
type Job struct {
	ID       string
	Priority int
}

// Ring garde les derniers jobs soumis : quand il est plein, Push écrase le plus ancien.
type Ring struct {
	buf   []Job
	start int // index du plus ancien
	n     int // nombre d'éléments
}

// NewRing crée un anneau de capacité capacity (au moins 1).
func NewRing(capacity int) *Ring {
	return &Ring{buf: make([]Job, max(capacity, 1))}
}

// Push ajoute j, en écrasant le plus ancien si l'anneau est plein.
func (r *Ring) Push(j Job) {
	if r.n < len(r.buf) {
		r.buf[(r.start+r.n)%len(r.buf)] = j
		r.n++
		return
	}
	r.buf[r.start] = j
	r.start = (r.start + 1) % len(r.buf)
}

// Len renvoie le nombre de jobs gardés.
func (r *Ring) Len() int { return r.n }

// All parcourt les jobs du plus ancien au plus récent, avec leur position (0 = le plus ancien).
func (r *Ring) All() iter.Seq2[int, Job] {
	return func(yield func(int, Job) bool) {
		for i := range r.n {
			if !yield(i, r.buf[(r.start+i)%len(r.buf)]) {
				return
			}
		}
	}
}

// Backward parcourt les jobs du plus récent au plus ancien.
func (r *Ring) Backward() iter.Seq[Job] {
	return func(yield func(Job) bool) {
		for i := r.n - 1; i >= 0; i-- {
			if !yield(r.buf[(r.start+i)%len(r.buf)]) {
				return
			}
		}
	}
}
