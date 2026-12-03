// Package config charge la configuration de Relay : des valeurs par défaut embarquées dans le
// binaire, puis les fichiers conf.d/*.json d'un système de fichiers, dans l'ordre de leurs noms.
package config

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

//go:embed defaults/relay.json
var defaults []byte

// Config est la configuration de Relay.
type Config struct {
	Workers int    `json:"workers"`
	Queue   string `json:"queue"`
	Retries int    `json:"retries"`
}

// Defaults renvoie la configuration embarquée dans le binaire.
func Defaults() (Config, error) {
	var c Config
	if err := decode(defaults, &c); err != nil {
		return Config{}, fmt.Errorf("defaults/relay.json: %w", err)
	}
	return c, nil
}

// Load part des valeurs par défaut et applique chaque fichier conf.d/*.json de fsys, dans l'ordre
// alphabétique. Un fichier ne remplace que les champs qu'il contient. Les fichiers dont le nom
// commence par _ sont désactivés. Un répertoire conf.d absent n'est pas une erreur.
func Load(fsys fs.FS) (Config, error) {
	c, err := Defaults()
	if err != nil {
		return Config{}, err
	}
	names, err := fs.Glob(fsys, "conf.d/*.json")
	if err != nil {
		return Config{}, err
	}
	for _, name := range names { // fs.Glob trie déjà les noms
		if strings.HasPrefix(path.Base(name), "_") {
			continue
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return Config{}, err
		}
		if err := decode(data, &c); err != nil {
			return Config{}, fmt.Errorf("%s: %w", name, err)
		}
	}
	if c.Workers < 1 {
		return Config{}, fmt.Errorf("workers = %d: %w", c.Workers, ErrInvalid)
	}
	return c, nil
}

// ErrInvalid signale une configuration finale incohérente.
var ErrInvalid = errors.New("invalid config")

func decode(data []byte, c *Config) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	return d.Decode(c)
}
