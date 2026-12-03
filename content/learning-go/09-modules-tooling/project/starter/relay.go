// Package lab assemble Relay : configuration, registre de drivers et informations de version.
package lab

import (
	"io/fs"

	"lab/config"
	"lab/drivers"
)

// App est une instance de Relay prête à recevoir des jobs.
type App struct {
	Config config.Config
	Queue  drivers.Driver
}

// New charge la configuration depuis fsys et ouvre le driver qu'elle demande.
// TODO (M3) : recevoir le registre en paramètre.
func New(fsys fs.FS) (*App, error) {
	cfg, err := config.Load(fsys)
	if err != nil {
		return nil, err
	}
	q, err := drivers.Open(cfg.Queue, cfg)
	if err != nil {
		return nil, err
	}
	return &App{Config: cfg, Queue: q}, nil
}
