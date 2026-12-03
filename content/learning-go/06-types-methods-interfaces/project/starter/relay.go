package lab

// ===== Jalon 1 =====

// State est l'état d'un job.
type State int

// TODO : les constantes StateUnknown, StatePending, StateRunning, StateSucceeded, StateFailed.
const (
	StateUnknown State = 0
	StatePending State = 0
	StateRunning State = 0
	StateSucceeded State = 0
	StateFailed State = 0
)

func (s State) String() string { return "" }

// ParseState lit un état.
func ParseState(s string) (State, error) { return StateUnknown, nil }

// IsTerminal dit si l'état est final.
func (s State) IsTerminal() bool { return false }

// CanTransition dit si on peut passer de s à to.
func (s State) CanTransition(to State) bool { return false }

// ===== Jalon 2 =====

// Job est un travail à exécuter.
type Job struct {
	ID   string
	Kind string
	Args map[string]string
}

// Executor exécute un job.
type Executor interface {
	Execute(job Job) error
}

// ExecutorFunc adapte une fonction en Executor.
type ExecutorFunc func(job Job) error

// WithRetry relance next jusqu'à attempts fois au total.
func WithRetry(next Executor, attempts int) Executor { return next }

// WithLogging journalise le début et la fin de chaque exécution.
func WithLogging(next Executor, log func(string)) Executor { return next }

// Chain empile les décorateurs : le premier est le plus extérieur.
func Chain(base Executor, decorators ...func(Executor) Executor) Executor { return base }

// ===== Jalon 3 =====

// Validator est implémenté par les exécuteurs qui savent vérifier un job.
type Validator interface {
	Validate(job Job) error
}

// Run valide (si possible) puis exécute le job.
func Run(e Executor, job Job) (State, error) { return StateUnknown, nil }
