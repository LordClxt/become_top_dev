package lab

import (
	"errors"
	"fmt"
	"strings"
)

// Config est la configuration du planificateur de Relay.
type Config struct {
	Name    string
	Workers int
	Queue   string
}

// TODO : déclare les sentinelles ErrEmpty et ErrNoName (voir les instructions).
var ErrEmpty error
var ErrNoName error

// SyntaxError signale une ligne mal formée.
type SyntaxError struct {
	Line int    // numéro de ligne, à partir de 1
	Text string // la ligne fautive, sans espaces autour
	Msg  string // ce qui ne va pas
}

// Error renvoie par exemple : line 3: expected key=value: "workers 4"
func (e *SyntaxError) Error() string {
	return fmt.Sprintf("TODO")
}

// Parse lit une configuration au format key=value, une par ligne.
// La version actuelle renvoie des erreurs impossibles à reconnaître.
func Parse(text string) (Config, error) {
	cfg := Config{Workers: 4, Queue: "default"}
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return cfg, errors.New("Error!")
		}
		switch key {
		case "name":
			cfg.Name = value
		}
	}
	return cfg, nil
}
