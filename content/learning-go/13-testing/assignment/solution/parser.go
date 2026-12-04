// Package calc est un petit service web de calcul : POST /calc reçoit une
// opération, GET /stats compte les opérations réussies.
package calc

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Input est une opération à calculer.
type Input struct {
	Op   string
	A, B int
}

// ErrSyntax est renvoyée pour un corps de requête mal formé.
var ErrSyntax = errors.New("calc: syntax error")

// Parse lit un corps de trois lignes : l'opérateur, puis les deux nombres.
// Les espaces autour de chaque ligne et une fin de ligne finale sont ignorés.
//
//	*
//	6
//	7
func Parse(data []byte) (Input, error) {
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 3 {
		return Input{}, fmt.Errorf("%w: want 3 lines, got %d", ErrSyntax, len(lines))
	}
	a, err := strconv.Atoi(strings.TrimSpace(lines[1]))
	if err != nil {
		return Input{}, fmt.Errorf("%w: first number: %v", ErrSyntax, err)
	}
	b, err := strconv.Atoi(strings.TrimSpace(lines[2]))
	if err != nil {
		return Input{}, fmt.Errorf("%w: second number: %v", ErrSyntax, err)
	}
	return Input{Op: strings.TrimSpace(lines[0]), A: a, B: b}, nil
}
