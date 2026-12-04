// Package envbind remplit une structure de configuration à partir de
// variables d'environnement, d'après les étiquettes `env:"..."` de ses champs.
package envbind

import (
	"errors"
	"fmt"
)

// ErrNotStructPointer : la destination n'est pas un pointeur non nil vers une structure.
var ErrNotStructPointer = errors.New("envbind: destination must be a non-nil pointer to a struct")

// ErrMissing : une variable marquée required est absente.
var ErrMissing = errors.New("required variable is not set")

// ErrUnsupported : le type du champ n'est pas pris en charge.
var ErrUnsupported = errors.New("unsupported field type")

// FieldError décrit l'échec d'un champ.
type FieldError struct {
	Field string // chemin du champ, par exemple "DB.Port"
	Key   string // nom de la variable, par exemple "RELAY_DB_PORT"
	Value string // valeur lue ("" si absente)
	Err   error
}

func (e *FieldError) Error() string {
	return fmt.Sprintf("envbind: %s=%q for field %s: %v", e.Key, e.Value, e.Field, e.Err)
}

func (e *FieldError) Unwrap() error { return e.Err }

// Bind remplit les champs étiquetés de *dst avec les valeurs que renvoie lookup.
//
// TODO : vérifier dst avec reflect.ValueOf, puis parcourir les champs de la
// structure pointée (Type().Field(i), Tag.Lookup("env")) et les remplir avec
// Value.Field(i).SetString, SetInt, SetUint, SetFloat, SetBool ou Set.
func Bind(dst any, lookup func(key string) (string, bool)) error {
	return nil
}
