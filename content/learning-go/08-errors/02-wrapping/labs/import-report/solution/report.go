package lab

import (
	"errors"
	"fmt"
)

// Erreurs de validation d'une ligne.
var (
	ErrMissingID = errors.New("missing job id")
	ErrPriority  = errors.New("priority must be between 1 and 5")
)

// Row est une ligne du fichier d'import.
type Row struct {
	Line     int
	JobID    string
	Priority int
}

// ImportError regroupe les erreurs de toutes les lignes d'un fichier.
type ImportError struct {
	File string
	Errs []error
}

func (e *ImportError) Error() string {
	if len(e.Errs) == 1 {
		return fmt.Sprintf("import %s: 1 error", e.File)
	}
	return fmt.Sprintf("import %s: %d errors", e.File, len(e.Errs))
}

// Unwrap expose les erreurs des lignes à errors.Is et errors.As.
func (e *ImportError) Unwrap() []error { return e.Errs }

func validate(r Row) error {
	var errs []error
	if r.JobID == "" {
		errs = append(errs, ErrMissingID)
	}
	if r.Priority < 1 || r.Priority > 5 {
		errs = append(errs, fmt.Errorf("priority %d: %w", r.Priority, ErrPriority))
	}
	return errors.Join(errs...)
}

// Import valide puis enregistre chaque ligne, et continue après une erreur.
// Il renvoie nil si tout a réussi, sinon un *ImportError.
func Import(file string, rows []Row, save func(Row) error) error {
	var errs []error
	for _, r := range rows {
		err := validate(r)
		if err == nil {
			err = save(r)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("line %d: %w", r.Line, err))
		}
	}
	if len(errs) == 0 {
		return nil
	}
	return &ImportError{File: file, Errs: errs}
}

// Flatten renvoie les feuilles de l'arbre d'erreurs (les erreurs qui n'en enveloppent aucune),
// dans l'ordre d'un parcours en profondeur. Flatten(nil) renvoie nil.
func Flatten(err error) []error {
	if err == nil {
		return nil
	}
	switch x := err.(type) {
	case interface{ Unwrap() error }:
		inner := x.Unwrap()
		if inner == nil {
			return []error{err}
		}
		return Flatten(inner)
	case interface{ Unwrap() []error }:
		var out []error
		for _, e := range x.Unwrap() {
			out = append(out, Flatten(e)...)
		}
		return out
	default:
		return []error{err}
	}
}
