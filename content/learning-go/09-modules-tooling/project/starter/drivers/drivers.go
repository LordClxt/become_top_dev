// Package drivers fournit les files de Relay.
package drivers

import (
	"errors"
	"sync"

	"lab/config"
)

// Driver est une file de jobs.
type Driver interface {
	Name() string
	Push(job string) error
}

// Factory crée un driver à partir de la configuration.
type Factory func(cfg config.Config) (Driver, error)

// TODO (M2) : un état global rempli par init, partagé par tout le programme.
var factories = map[string]Factory{}

func init() {
	Register("memory", func(config.Config) (Driver, error) { return &Memory{}, nil })
	Register("log", func(config.Config) (Driver, error) { return &Log{}, nil })
}

// Register ajoute un driver.
func Register(name string, f Factory) {
	if _, ok := factories[name]; ok {
		panic("driver already registered: " + name)
	}
	factories[name] = f
}

// Open crée le driver name.
func Open(name string, cfg config.Config) (Driver, error) {
	f, ok := factories[name]
	if !ok {
		return nil, errors.New("unknown driver")
	}
	return f(cfg)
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
