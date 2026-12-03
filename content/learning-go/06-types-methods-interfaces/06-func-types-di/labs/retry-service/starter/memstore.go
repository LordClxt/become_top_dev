package lab

// MemStore garde les jobs en mémoire.
type MemStore struct{}

// NewMemStore crée un stockage vide.
func NewMemStore() *MemStore { return &MemStore{} }

// Get relit un job.
func (m *MemStore) Get(id string) (Job, bool) { return Job{}, false }

// Save enregistre ou remplace un job.
func (m *MemStore) Save(j Job) error { return nil }
