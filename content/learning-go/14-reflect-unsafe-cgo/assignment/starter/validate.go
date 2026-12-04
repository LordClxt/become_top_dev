package ch16

import (
	"errors"
	"fmt"
)

// ErrNotStruct : ValidateStringLength attend une structure ou un pointeur non nil vers une structure.
var ErrNotStruct = errors.New("ch16: value must be a struct or a non-nil pointer to a struct")

// LengthError signale un champ de texte plus court que son étiquette minStrlen.
type LengthError struct {
	Field string
	Min   int
	Got   int
}

func (e *LengthError) Error() string {
	return fmt.Sprintf("ch16: field %s has length %d, want at least %d", e.Field, e.Got, e.Min)
}

// TagError signale une étiquette minStrlen qui n'est pas un entier positif ou nul.
type TagError struct {
	Field string
	Tag   string
}

func (e *TagError) Error() string {
	return fmt.Sprintf("ch16: field %s: invalid minStrlen tag %q", e.Field, e.Tag)
}

// ValidateStringLength vérifie chaque champ de texte étiqueté minStrlen:"N"
// (exporté ou non) et renvoie toutes les erreurs réunies par errors.Join,
// ou nil si tout est valide.
func ValidateStringLength(v any) error {
	// TODO (exercice 1)
	return nil
}
