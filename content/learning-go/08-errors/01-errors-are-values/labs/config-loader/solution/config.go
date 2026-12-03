package lab

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Config est la configuration du planificateur de Relay.
type Config struct {
	Name    string
	Workers int
	Queue   string
}

// ErrEmpty signale un fichier sans aucun réglage (vide ou seulement des commentaires).
var ErrEmpty = errors.New("config: no settings")

// ErrNoName signale qu'il manque le réglage obligatoire name.
var ErrNoName = errors.New("config: name is required")

// SyntaxError signale une ligne mal formée.
type SyntaxError struct {
	Line int    // numéro de ligne, à partir de 1
	Text string // la ligne fautive, sans espaces autour
	Msg  string // ce qui ne va pas
}

func (e *SyntaxError) Error() string {
	return fmt.Sprintf("line %d: %s: %q", e.Line, e.Msg, e.Text)
}

// Parse lit une configuration au format key=value, une par ligne.
func Parse(text string) (Config, error) {
	cfg := Config{Workers: 4, Queue: "default"}
	settings := 0
	for i, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		if !ok || key == "" {
			return Config{}, &SyntaxError{Line: i + 1, Text: line, Msg: "expected key=value"}
		}
		switch key {
		case "name":
			cfg.Name = value
		case "queue":
			cfg.Queue = value
		case "workers":
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 {
				return Config{}, &SyntaxError{Line: i + 1, Text: line, Msg: "workers must be a positive integer"}
			}
			cfg.Workers = n
		default:
			return Config{}, &SyntaxError{Line: i + 1, Text: line, Msg: "unknown key " + strconv.Quote(key)}
		}
		settings++
	}
	if settings == 0 {
		return Config{}, ErrEmpty
	}
	if cfg.Name == "" {
		return Config{}, ErrNoName
	}
	return cfg, nil
}
