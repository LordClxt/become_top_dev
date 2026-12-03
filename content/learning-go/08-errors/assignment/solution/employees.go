package lab

import (
	"encoding/csv"
	"errors"
	"fmt"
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

// ErrInvalidID : l'identifiant ne respecte pas le format « 4 caractères, tiret, 3 chiffres ».
var ErrInvalidID = errors.New("invalid ID")

// EmptyFieldError : un champ obligatoire est vide.
type EmptyFieldError struct {
	Field string
}

func (e *EmptyFieldError) Error() string { return "empty field " + e.Field }

var validID = regexp.MustCompile(`^\w{4}-\d{3}$`)

// ValidateEmployee renvoie toutes les erreurs de e, regroupées, ou nil.
func ValidateEmployee(e Employee) error {
	var errs []error
	switch {
	case e.ID == "":
		errs = append(errs, &EmptyFieldError{Field: "ID"})
	case !validID.MatchString(e.ID):
		errs = append(errs, fmt.Errorf("%w: %q", ErrInvalidID, e.ID))
	}
	for _, f := range []struct{ name, value string }{
		{"FirstName", e.FirstName}, {"LastName", e.LastName}, {"Title", e.Title},
	} {
		if f.value == "" {
			errs = append(errs, &EmptyFieldError{Field: f.name})
		}
	}
	return errors.Join(errs...)
}

// LoadCSV lit les salariés (après la ligne d'en-tête). Une erreur de lecture est enveloppée
// avec le numéro de l'enregistrement (en comptant l'en-tête comme 1).
func LoadCSV(r io.Reader) ([]Employee, error) {
	cr := csv.NewReader(r)
	if _, err := cr.Read(); err != nil {
		if err == io.EOF {
			return nil, nil
		}
		return nil, fmt.Errorf("read header: %w", err)
	}
	var out []Employee
	for n := 2; ; n++ {
		rec, err := cr.Read()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("record %d: %w", n, err)
		}
		out = append(out, Employee{ID: rec[0], FirstName: rec[1], LastName: rec[2], Title: rec[3]})
	}
}

// Report renvoie une ligne par problème de e, ou « <id>: ok ».
func Report(e Employee) []string {
	err := ValidateEmployee(e)
	if err == nil {
		return []string{e.ID + ": ok"}
	}
	var lines []string
	for _, one := range err.(interface{ Unwrap() []error }).Unwrap() {
		if errors.Is(one, ErrInvalidID) {
			lines = append(lines, fmt.Sprintf("%s: invalid ID", e.ID))
		} else if fe, ok := errors.AsType[*EmptyFieldError](one); ok {
			lines = append(lines, fmt.Sprintf("%s: missing %s", e.ID, fe.Field))
		} else {
			lines = append(lines, fmt.Sprintf("%s: %v", e.ID, one))
		}
	}
	return lines
}
