// Package config charge la configuration de Relay.
package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
)

// Config est la configuration de Relay.
type Config struct {
	Workers int    `json:"workers"`
	Queue   string `json:"queue"`
	Retries int    `json:"retries"`
}

// ErrInvalid signale une configuration finale incohérente.
var ErrInvalid = errors.New("invalid config")

// Defaults lit les valeurs par défaut.
// TODO (M1) : ce chemin n'existe que si le programme est lancé depuis la racine du dépôt.
func Defaults() (Config, error) {
	data, err := os.ReadFile("config/defaults/relay.json")
	if err != nil {
		return Config{}, err
	}
	var c Config
	err = json.Unmarshal(data, &c)
	return c, err
}

// Load applique les fichiers conf.d/*.json de fsys aux valeurs par défaut.
// TODO (M1)
func Load(fsys fs.FS) (Config, error) {
	return Defaults()
}
