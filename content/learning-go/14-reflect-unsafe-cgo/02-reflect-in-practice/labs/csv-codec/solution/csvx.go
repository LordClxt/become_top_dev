// Package csvx convertit des slices de structures en lignes CSV et inversement,
// d'après les étiquettes `csv:"..."` des champs.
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

// column associe un nom de colonne à l'indice d'un champ.
type column struct {
	name  string
	field int
}

// columns renvoie les colonnes d'un type structure, dans l'ordre des champs.
func columns(st reflect.Type) []column {
	var cols []column
	for i := range st.NumField() {
		sf := st.Field(i)
		if !sf.IsExported() {
			continue
		}
		name := sf.Name
		if tag, ok := sf.Tag.Lookup("csv"); ok {
			if tag == "-" {
				continue
			}
			if tag != "" {
				name = tag
			}
		}
		cols = append(cols, column{name: name, field: i})
	}
	return cols
}

// Marshal renvoie l'en-tête puis une ligne par élément de v, une slice de structures.
func Marshal(v any) ([][]string, error) {
	sv := reflect.ValueOf(v)
	if sv.Kind() != reflect.Slice || sv.Type().Elem().Kind() != reflect.Struct {
		return nil, ErrBadTarget
	}
	cols := columns(sv.Type().Elem())
	header := make([]string, len(cols))
	for i, c := range cols {
		header[i] = c.name
	}
	out := [][]string{header}
	for i := range sv.Len() {
		row := make([]string, len(cols))
		for j, c := range cols {
			s, err := format(sv.Index(i).Field(c.field))
			if err != nil {
				return nil, fmt.Errorf("csvx: element %d, column %q: %w", i, c.name, err)
			}
			row[j] = s
		}
		out = append(out, row)
	}
	return out, nil
}

func format(fv reflect.Value) (string, error) {
	switch fv.Kind() {
	case reflect.String:
		return fv.String(), nil
	case reflect.Bool:
		return strconv.FormatBool(fv.Bool()), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(fv.Int(), 10), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(fv.Uint(), 10), nil
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(fv.Float(), 'g', -1, fv.Type().Bits()), nil
	case reflect.Pointer:
		if fv.IsNil() {
			return "", nil
		}
		return format(fv.Elem())
	}
	return "", ErrUnsupported
}

// Unmarshal lit rows (en-tête puis données) dans *v, une slice de structures,
// dont le contenu précédent est remplacé.
func Unmarshal(rows [][]string, v any) error {
	pv := reflect.ValueOf(v)
	if pv.Kind() != reflect.Pointer || pv.IsNil() || pv.Elem().Kind() != reflect.Slice ||
		pv.Elem().Type().Elem().Kind() != reflect.Struct {
		return ErrBadTarget
	}
	if len(rows) == 0 {
		return ErrNoHeader
	}
	sv := pv.Elem()
	st := sv.Type().Elem()
	pos := make(map[string]int, len(rows[0]))
	for i, name := range rows[0] {
		pos[name] = i
	}
	cols := columns(st)
	out := reflect.MakeSlice(sv.Type(), 0, len(rows)-1)
	for n, row := range rows[1:] {
		line := n + 2
		if len(row) != len(rows[0]) {
			return &ParseError{Line: line, Err: ErrFieldCount}
		}
		item := reflect.New(st).Elem()
		for _, c := range cols {
			i, ok := pos[c.name]
			if !ok {
				continue
			}
			if err := parse(item.Field(c.field), row[i]); err != nil {
				return &ParseError{Line: line, Column: c.name, Err: err}
			}
		}
		out = reflect.Append(out, item)
	}
	sv.Set(out)
	return nil
}

func parse(fv reflect.Value, s string) error {
	switch fv.Kind() {
	case reflect.String:
		fv.SetString(s)
	case reflect.Bool:
		b, err := strconv.ParseBool(s)
		if err != nil {
			return err
		}
		fv.SetBool(b)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(s, 10, fv.Type().Bits())
		if err != nil {
			return err
		}
		fv.SetInt(n)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := strconv.ParseUint(s, 10, fv.Type().Bits())
		if err != nil {
			return err
		}
		fv.SetUint(n)
	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(s, fv.Type().Bits())
		if err != nil {
			return err
		}
		fv.SetFloat(f)
	case reflect.Pointer:
		if s == "" {
			fv.SetZero()
			return nil
		}
		p := reflect.New(fv.Type().Elem())
		if err := parse(p.Elem(), s); err != nil {
			return err
		}
		fv.Set(p)
	default:
		return ErrUnsupported
	}
	return nil
}
