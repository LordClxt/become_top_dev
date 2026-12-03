package lab

import (
	"errors"
	"fmt"
)

// ErrDuplicate : le job existe déjà.
var ErrDuplicate = errors.New("duplicate job")

// ErrInvalid : une ligne ne respecte pas le format "id,priority".
var ErrInvalid = errors.New("invalid row")

// RowError situe une erreur sur une ligne du fichier.
type RowError struct {
	Line int
	Err  error
}

func (e RowError) Error() string { return fmt.Sprintf("line %d: %v", e.Line, e.Err) }
func (e RowError) Unwrap() error { return e.Err }
