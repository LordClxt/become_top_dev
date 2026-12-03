package lab

// MemStore garde les jobs en mémoire.
type MemStore struct {
	jobs map[string]Job
}

// NewMemStore crée un stockage vide.
func NewMemStore() *MemStore { return &MemStore{jobs: make(map[string]Job)} }

// Get relit un job (une copie).
func (m *MemStore) Get(id string) (Job, bool) {
	j, ok := m.jobs[id]
	return j, ok
}

// Save enregistre ou remplace un job.
func (m *MemStore) Save(j Job) error {
	m.jobs[j.ID] = j
	return nil
}
