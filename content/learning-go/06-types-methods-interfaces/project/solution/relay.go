package lab

import (
	"fmt"
	"slices"
	"strings"
)

// ===== Jalon 1 =====

// State est l'état d'un job.
type State int

const (
	StateUnknown State = iota // valeur zéro : état non renseigné
	StatePending
	StateRunning
	StateSucceeded
	StateFailed
)

func (s State) String() string {
	switch s {
	case StateUnknown:
		return "unknown"
	case StatePending:
		return "pending"
	case StateRunning:
		return "running"
	case StateSucceeded:
		return "succeeded"
	case StateFailed:
		return "failed"
	}
	return fmt.Sprintf("State(%d)", int(s))
}

// ParseState lit un état.
func ParseState(s string) (State, error) {
	switch strings.ToLower(s) {
	case "pending":
		return StatePending, nil
	case "running":
		return StateRunning, nil
	case "succeeded":
		return StateSucceeded, nil
	case "failed":
		return StateFailed, nil
	}
	return StateUnknown, fmt.Errorf("unknown job state %q", s)
}

// IsTerminal dit si l'état est final.
func (s State) IsTerminal() bool { return s == StateSucceeded || s == StateFailed }

var transitions = map[State][]State{
	StatePending: {StateRunning},
	StateRunning: {StateSucceeded, StateFailed},
	StateFailed:  {StatePending},
}

// CanTransition dit si on peut passer de s à to.
func (s State) CanTransition(to State) bool { return slices.Contains(transitions[s], to) }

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

// Execute appelle la fonction.
func (f ExecutorFunc) Execute(job Job) error { return f(job) }

type retry struct {
	next     Executor
	attempts int
}

// WithRetry relance next jusqu'à attempts fois au total.
func WithRetry(next Executor, attempts int) Executor {
	return retry{next: next, attempts: max(attempts, 1)}
}

func (r retry) Execute(job Job) error {
	var err error
	for range r.attempts {
		if err = r.next.Execute(job); err == nil {
			return nil
		}
	}
	return err
}

func (r retry) Validate(job Job) error { return validate(r.next, job) }
func (r retry) Unwrap() Executor       { return r.next }

type logging struct {
	next Executor
	log  func(string)
}

// WithLogging journalise le début et la fin de chaque exécution.
func WithLogging(next Executor, log func(string)) Executor {
	return logging{next: next, log: log}
}

func (l logging) Execute(job Job) error {
	l.log("start " + job.ID)
	err := l.next.Execute(job)
	if err != nil {
		l.log("end " + job.ID + ": " + err.Error())
	} else {
		l.log("end " + job.ID + ": ok")
	}
	return err
}

func (l logging) Validate(job Job) error { return validate(l.next, job) }
func (l logging) Unwrap() Executor       { return l.next }

// Chain empile les décorateurs : le premier est le plus extérieur.
func Chain(base Executor, decorators ...func(Executor) Executor) Executor {
	e := base
	for i := len(decorators) - 1; i >= 0; i-- {
		e = decorators[i](e)
	}
	return e
}

// ===== Jalon 3 =====

// Validator est implémenté par les exécuteurs qui savent vérifier un job.
type Validator interface {
	Validate(job Job) error
}

// validate appelle Validate si e la propose : c'est une interface optionnelle.
func validate(e Executor, job Job) error {
	if v, ok := e.(Validator); ok {
		return v.Validate(job)
	}
	return nil
}

// Run valide (si possible) puis exécute le job.
func Run(e Executor, job Job) (State, error) {
	if err := validate(e, job); err != nil {
		return StateFailed, err
	}
	if err := e.Execute(job); err != nil {
		return StateFailed, err
	}
	return StateSucceeded, nil
}
