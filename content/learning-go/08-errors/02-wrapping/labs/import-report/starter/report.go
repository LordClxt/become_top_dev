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

// Error renvoie "import jobs.csv: 2 errors" (ou "1 error").
func (e *ImportError) Error() string {
	return "TODO"
}

// TODO : la méthode qui expose les erreurs des lignes à errors.Is et errors.As.

func validate(r Row) error {
	if r.JobID == "" {
		return ErrMissingID
	}
	if r.Priority < 1 || r.Priority > 5 {
		return fmt.Errorf("priority %d: %v", r.Priority, ErrPriority)
	}
	return nil
}

// Import valide puis enregistre chaque ligne, et continue après une erreur.
// Il renvoie nil si tout a réussi, sinon un *ImportError.
func Import(file string, rows []Row, save func(Row) error) error {
	for _, r := range rows {
		if err := validate(r); err != nil {
			return fmt.Errorf("import %s: line %d: %v", file, r.Line, err)
		}
		if err := save(r); err != nil {
			return fmt.Errorf("import %s: line %d: %v", file, r.Line, err)
		}
	}
	return nil
}

// Flatten renvoie les feuilles de l'arbre d'erreurs (les erreurs qui n'en enveloppent aucune),
// dans l'ordre d'un parcours en profondeur. Flatten(nil) renvoie nil.
func Flatten(err error) []error {
	return nil
}
