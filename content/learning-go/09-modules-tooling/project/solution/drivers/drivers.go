// Package drivers fournit les files de Relay. Le registre se construit explicitement, sans init :
// l'application voit, au même endroit, quels drivers elle charge.
package drivers

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"lab/config"
)

// ErrDuplicate signale un deuxième driver enregistré sous le même nom.
var ErrDuplicate = errors.New("driver already registered")

// ErrUnknown signale un nom de driver inconnu du registre.
var ErrUnknown = errors.New("unknown driver")

// Driver est une file de jobs.
type Driver interface {
	Name() string
	Push(job string) error
}

// Factory crée un driver à partir de la configuration.
type Factory func(cfg config.Config) (Driver, error)

// Registry associe des noms de drivers à leurs fabriques. Sa valeur zéro est prête à l'emploi.
type Registry struct {
	mu        sync.Mutex
	factories map[string]Factory
}

// Register ajoute un driver ; un nom déjà pris renvoie une erreur qui enveloppe [ErrDuplicate].
func (r *Registry) Register(name string, f Factory) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.factories[name]; ok {
		return fmt.Errorf("%s: %w", name, ErrDuplicate)
	}
	if r.factories == nil {
		r.factories = map[string]Factory{}
	}
	r.factories[name] = f
	return nil
}

// Names renvoie les noms enregistrés, triés.
func (r *Registry) Names() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	names := make([]string, 0, len(r.factories))
	for n := range r.factories {
		names = append(names, n)
	}
	slices.Sort(names)
	return names
}

// Open crée le driver name ; un nom inconnu renvoie une erreur qui enveloppe [ErrUnknown]
// et liste les noms disponibles.
func (r *Registry) Open(name string, cfg config.Config) (Driver, error) {
	r.mu.Lock()
	f, ok := r.factories[name]
	r.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("%q (available: %s): %w", name, strings.Join(r.Names(), ", "), ErrUnknown)
	}
	return f(cfg)
}

// Builtin renvoie un nouveau registre qui contient les drivers fournis : memory et log.
func Builtin() *Registry {
	r := &Registry{}
	r.Register("memory", func(config.Config) (Driver, error) { return &Memory{}, nil })
	r.Register("log", func(config.Config) (Driver, error) { return &Log{}, nil })
	return r
}

// Memory garde les jobs en mémoire.
type Memory struct {
	mu   sync.Mutex
	Jobs []string
}

// Name renvoie "memory".
func (m *Memory) Name() string { return "memory" }

// Push ajoute job à la file.
func (m *Memory) Push(job string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Jobs = append(m.Jobs, job)
	return nil
}

// Log écrit chaque job dans Lines au lieu de l'exécuter.
type Log struct {
	Lines []string
}

// Name renvoie "log".
func (l *Log) Name() string { return "log" }

// Push enregistre une ligne pour job.
func (l *Log) Push(job string) error {
	l.Lines = append(l.Lines, "push "+job)
	return nil
}
