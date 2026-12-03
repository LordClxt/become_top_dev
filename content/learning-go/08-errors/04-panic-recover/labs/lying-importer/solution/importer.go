package lab

import (
	"fmt"
	"strconv"
	"strings"
)

// Store enregistre les jobs importés.
type Store interface {
	Save(id string, priority int) error
}

func parseRow(line int, text string) (string, int, error) {
	id, prio, ok := strings.Cut(text, ",")
	if !ok || strings.TrimSpace(id) == "" {
		return "", 0, RowError{Line: line, Err: fmt.Errorf("%w: expected id,priority", ErrInvalid)}
	}
	p, err := strconv.Atoi(strings.TrimSpace(prio))
	if err != nil || p < 1 || p > 5 {
		return "", 0, RowError{Line: line, Err: fmt.Errorf("%w: priority %q", ErrInvalid, strings.TrimSpace(prio))}
	}
	return strings.TrimSpace(id), p, nil
}

// Import enregistre chaque ligne non vide de body et renvoie le nombre de jobs importés.
// Il s'arrête à la première erreur.
func Import(store Store, body string) (n int, err error) {
	defer func() {
		if err != nil { // un defer s'exécute aussi en cas de succès
			err = fmt.Errorf("import batch: %w", err)
		}
	}()
	for i, text := range strings.Split(body, "\n") {
		if strings.TrimSpace(text) == "" {
			continue
		}
		id, p, err := parseRow(i+1, text)
		if err != nil {
			return n, err
		}
		if err := store.Save(id, p); err != nil {
			return n, fmt.Errorf("save job %s: %w", id, err) // %w garde ErrDuplicate dans l'arbre
		}
		n++
	}
	return n, nil
}
