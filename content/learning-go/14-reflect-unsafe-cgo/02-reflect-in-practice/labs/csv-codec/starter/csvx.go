// Package csvx convertit des slices de structures en lignes CSV et inversement,
// d'après les étiquettes `csv:"..."` des champs.
//
// Le point de départ est le code du livre (pages 442 à 445). Il marche sur
// l'exemple du livre, mais pas sur les fichiers de l'équipe d'exploitation.
package csvx

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
)

var (
	// ErrBadTarget : Marshal attend une slice de structures,
	// Unmarshal un pointeur non nil vers une slice de structures.
	ErrBadTarget = errors.New("csvx: need a slice of structs (or a pointer to one for Unmarshal)")
	// ErrNoHeader : Unmarshal n'a reçu aucune ligne.
	ErrNoHeader = errors.New("csvx: missing header row")
	// ErrFieldCount : une ligne n'a pas autant de cellules que l'en-tête.
	ErrFieldCount = errors.New("wrong number of fields")
	// ErrUnsupported : le kind du champ n'est pas pris en charge.
	ErrUnsupported = errors.New("unsupported field kind")
)

// ParseError situe une erreur de Unmarshal : Line est le numéro de ligne dans
// rows en comptant à partir de 1 (l'en-tête est la ligne 1).
type ParseError struct {
	Line   int
	Column string
	Err    error
}

func (e *ParseError) Error() string {
	if e.Column == "" {
		return fmt.Sprintf("csvx: line %d: %v", e.Line, e.Err)
	}
	return fmt.Sprintf("csvx: line %d, column %q: %v", e.Line, e.Column, e.Err)
}

func (e *ParseError) Unwrap() error { return e.Err }

// Marshal renvoie l'en-tête puis une ligne par élément de v, une slice de structures.
func Marshal(v any) ([][]string, error) {
	sliceVal := reflect.ValueOf(v)
	if sliceVal.Kind() != reflect.Slice {
		return nil, ErrBadTarget
	}
	structType := sliceVal.Type().Elem()
	if structType.Kind() != reflect.Struct {
		return nil, ErrBadTarget
	}
	var out [][]string
	out = append(out, marshalHeader(structType))
	for i := 0; i < sliceVal.Len(); i++ {
		row, err := marshalOne(sliceVal.Index(i))
		if err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, nil
}

func marshalHeader(vt reflect.Type) []string {
	var row []string
	for i := 0; i < vt.NumField(); i++ {
		if curTag, ok := vt.Field(i).Tag.Lookup("csv"); ok {
			row = append(row, curTag)
		}
	}
	return row
}

func marshalOne(vv reflect.Value) ([]string, error) {
	var row []string
	vt := vv.Type()
	for i := 0; i < vv.NumField(); i++ {
		fieldVal := vv.Field(i)
		if _, ok := vt.Field(i).Tag.Lookup("csv"); !ok {
			continue
		}
		switch fieldVal.Kind() {
		case reflect.Int:
			row = append(row, strconv.FormatInt(fieldVal.Int(), 10))
		case reflect.String:
			row = append(row, fieldVal.String())
		case reflect.Bool:
			row = append(row, strconv.FormatBool(fieldVal.Bool()))
		default:
			return nil, ErrUnsupported
		}
	}
	return row, nil
}

// Unmarshal lit rows (en-tête puis données) dans *v, une slice de structures,
// dont le contenu précédent est remplacé.
func Unmarshal(rows [][]string, v any) error {
	sliceValPointer := reflect.ValueOf(v)
	if sliceValPointer.Kind() != reflect.Pointer {
		return ErrBadTarget
	}
	sliceVal := sliceValPointer.Elem()
	if sliceVal.Kind() != reflect.Slice {
		return ErrBadTarget
	}
	structType := sliceVal.Type().Elem()
	if structType.Kind() != reflect.Struct {
		return ErrBadTarget
	}
	header := rows[0]
	namePos := make(map[string]int, len(header))
	for i, name := range header {
		namePos[name] = i
	}
	for _, row := range rows[1:] {
		newVal := reflect.New(structType).Elem()
		if err := unmarshalOne(row, namePos, newVal); err != nil {
			return err
		}
		sliceVal.Set(reflect.Append(sliceVal, newVal))
	}
	return nil
}

func unmarshalOne(row []string, namePos map[string]int, vv reflect.Value) error {
	vt := vv.Type()
	for i := 0; i < vv.NumField(); i++ {
		pos, ok := namePos[vt.Field(i).Tag.Get("csv")]
		if !ok {
			continue
		}
		val := row[pos]
		field := vv.Field(i)
		switch field.Kind() {
		case reflect.Int:
			n, err := strconv.ParseInt(val, 10, 64)
			if err != nil {
				return err
			}
			field.SetInt(n)
		case reflect.String:
			field.SetString(val)
		case reflect.Bool:
			b, err := strconv.ParseBool(val)
			if err != nil {
				return err
			}
			field.SetBool(b)
		default:
			return ErrUnsupported
		}
	}
	return nil
}
