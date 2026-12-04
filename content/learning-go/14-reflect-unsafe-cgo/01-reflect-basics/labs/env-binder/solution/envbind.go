// Package envbind remplit une structure de configuration à partir de
// variables d'environnement, d'après les étiquettes `env:"..."` de ses champs.
package envbind

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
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

var durationType = reflect.TypeFor[time.Duration]()

// Bind remplit les champs étiquetés de *dst avec les valeurs que renvoie lookup.
func Bind(dst any, lookup func(key string) (string, bool)) error {
	v := reflect.ValueOf(dst)
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return ErrNotStructPointer
	}
	return bindStruct(v.Elem(), "", lookup)
}

func bindStruct(sv reflect.Value, prefix string, lookup func(string) (string, bool)) error {
	st := sv.Type()
	for i := range st.NumField() {
		sf := st.Field(i)
		if !sf.IsExported() {
			continue
		}
		fv := sv.Field(i)
		path := prefix + sf.Name
		tag, tagged := sf.Tag.Lookup("env")
		if !tagged {
			if sf.Type.Kind() == reflect.Struct && sf.Type != durationType {
				if err := bindStruct(fv, path+".", lookup); err != nil {
					return err
				}
			}
			continue
		}
		key, opts, _ := strings.Cut(tag, ",")
		if key == "-" || key == "" {
			continue
		}
		raw, ok := lookup(key)
		if !ok {
			if opts == "required" {
				return &FieldError{Field: path, Key: key, Err: ErrMissing}
			}
			continue
		}
		if err := setValue(fv, raw); err != nil {
			return &FieldError{Field: path, Key: key, Value: raw, Err: err}
		}
	}
	return nil
}

func setValue(fv reflect.Value, raw string) error {
	// Le type d'abord : time.Duration est de kind int64, mais s'écrit « 5s ».
	if fv.Type() == durationType {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return err
		}
		fv.SetInt(int64(d))
		return nil
	}
	switch fv.Kind() {
	case reflect.String:
		fv.SetString(raw)
	case reflect.Bool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return err
		}
		fv.SetBool(b)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(raw, 10, fv.Type().Bits())
		if err != nil {
			return err
		}
		fv.SetInt(n)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := strconv.ParseUint(raw, 10, fv.Type().Bits())
		if err != nil {
			return err
		}
		fv.SetUint(n)
	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(raw, fv.Type().Bits())
		if err != nil {
			return err
		}
		fv.SetFloat(f)
	case reflect.Slice:
		if fv.Type().Elem().Kind() != reflect.String {
			return ErrUnsupported
		}
		parts := []string{}
		for p := range strings.SplitSeq(raw, ",") {
			if p = strings.TrimSpace(p); p != "" {
				parts = append(parts, p)
			}
		}
		out := reflect.MakeSlice(fv.Type(), len(parts), len(parts))
		for i, p := range parts {
			out.Index(i).SetString(p)
		}
		fv.Set(out)
	case reflect.Pointer:
		target := reflect.New(fv.Type().Elem())
		if err := setValue(target.Elem(), raw); err != nil {
			return err
		}
		fv.Set(target)
	default:
		return ErrUnsupported
	}
	return nil
}
