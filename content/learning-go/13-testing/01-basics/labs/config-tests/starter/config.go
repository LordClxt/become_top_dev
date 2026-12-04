// Package config lit la configuration de Relay : des valeurs par défaut,
// puis un fichier clé=valeur, puis les variables d'environnement RELAY_*.
// Ce fichier est fourni : ne le modifie pas, écris les tests qui le protègent.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config est la configuration finale du service.
type Config struct {
	Port     int
	LogLevel string
	Workers  int
}

// ErrBadPort est renvoyée pour un port hors de 1..65535.
var ErrBadPort = errors.New("config: port must be between 1 and 65535")

// Default renvoie la configuration utilisée quand rien n'est précisé.
func Default() Config {
	return Config{Port: 8080, LogLevel: "info", Workers: 4}
}

// Load part des valeurs par défaut, applique le fichier path, puis les
// variables RELAY_PORT, RELAY_LOG_LEVEL et RELAY_WORKERS, qui l'emportent.
// Une ligne vide ou qui commence par # est ignorée ; les espaces autour
// de la clé et de la valeur aussi. Une clé inconnue est une erreur.
func Load(path string) (Config, error) {
	cfg := Default()
	f, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("config: %w", err)
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for line := 1; sc.Scan(); line++ {
		text := strings.TrimSpace(sc.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		k, v, ok := strings.Cut(text, "=")
		if !ok {
			return Config{}, fmt.Errorf("config: line %d: missing '='", line)
		}
		if err := set(&cfg, strings.TrimSpace(k), strings.TrimSpace(v)); err != nil {
			return Config{}, fmt.Errorf("config: line %d: %w", line, err)
		}
	}
	if err := sc.Err(); err != nil {
		return Config{}, fmt.Errorf("config: %w", err)
	}

	for key, env := range map[string]string{"port": "RELAY_PORT", "log_level": "RELAY_LOG_LEVEL", "workers": "RELAY_WORKERS"} {
		if v, ok := os.LookupEnv(env); ok {
			if err := set(&cfg, key, v); err != nil {
				return Config{}, fmt.Errorf("config: %s: %w", env, err)
			}
		}
	}
	return cfg, nil
}

func set(cfg *Config, key, value string) error {
	switch key {
	case "port":
		p, err := strconv.Atoi(value)
		if err != nil {
			return err
		}
		if p < 1 || p > 65535 {
			return ErrBadPort
		}
		cfg.Port = p
	case "log_level":
		cfg.LogLevel = value
	case "workers":
		n, err := strconv.Atoi(value)
		if err != nil {
			return err
		}
		cfg.Workers = n
	default:
		return fmt.Errorf("unknown key %q", key)
	}
	return nil
}
