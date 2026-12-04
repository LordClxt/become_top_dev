package ch16

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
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
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer && !rv.IsNil() {
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return ErrNotStruct
	}
	rt := rv.Type()
	var errs []error
	for i := range rt.NumField() {
		sf := rt.Field(i)
		tag, ok := sf.Tag.Lookup("minStrlen")
		if !ok || sf.Type.Kind() != reflect.String {
			continue
		}
		minLen, err := strconv.Atoi(tag)
		if err != nil || minLen < 0 {
			errs = append(errs, &TagError{Field: sf.Name, Tag: tag})
			continue
		}
		if n := rv.Field(i).Len(); n < minLen {
			errs = append(errs, &LengthError{Field: sf.Name, Min: minLen, Got: n})
		}
	}
	return errors.Join(errs...)
}
