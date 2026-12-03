package lab

import (
	"encoding/csv"
	"errors"
	"io"
	"regexp"
)

// Employee est un salarié lu dans le fichier RH.
type Employee struct {
	ID        string
	FirstName string
	LastName  string
	Title     string
}

// TODO (exercice 1) : la sentinelle ErrInvalidID, message "invalid ID".
var ErrInvalidID error

// TODO (exercice 2) : EmptyFieldError, avec le nom du champ vide.
type EmptyFieldError struct {
	Field string
}

// Error renvoie "empty field Title". TODO
func (e *EmptyFieldError) Error() string { return "" }

var validID = regexp.MustCompile(`^\w{4}-\d{3}$`)

// ValidateEmployee renvoie toutes les erreurs de e, regroupées, ou nil.
// La version actuelle s'arrête à la première et ne permet pas de les reconnaître.
func ValidateEmployee(e Employee) error {
	if e.ID == "" {
		return errors.New("missing ID")
	}
	if !validID.MatchString(e.ID) {
		return errors.New("invalid ID: " + e.ID)
	}
	if e.FirstName == "" {
		return errors.New("missing FirstName")
	}
	if e.LastName == "" {
		return errors.New("missing LastName")
	}
	if e.Title == "" {
		return errors.New("missing Title")
	}
	return nil
}

// LoadCSV lit les salariés (après la ligne d'en-tête). Une erreur de lecture est enveloppée
// avec le numéro de l'enregistrement (en comptant l'en-tête comme 1).
func LoadCSV(r io.Reader) ([]Employee, error) {
	cr := csv.NewReader(r)
	cr.Read()
	var out []Employee
	for {
		rec, err := cr.Read()
		if err != nil {
			return out, nil
		}
		out = append(out, Employee{ID: rec[0], FirstName: rec[1], LastName: rec[2], Title: rec[3]})
	}
}

// Report renvoie une ligne par problème de e, ou « <id>: ok ».
func Report(e Employee) []string {
	if err := ValidateEmployee(e); err != nil {
		return []string{e.ID + ": " + err.Error()}
	}
	return []string{e.ID + ": ok"}
}
