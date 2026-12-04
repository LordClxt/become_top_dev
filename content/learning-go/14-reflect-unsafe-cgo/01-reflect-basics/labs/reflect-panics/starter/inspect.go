// Package inspect contient les petites aides de réflexion utilisées par la
// page d'administration de Relay.
package inspect

import (
	"fmt"
	"reflect"
)

// Field est un champ exporté et sa valeur formatée avec %v.
type Field struct {
	Name  string
	Value string
}

// Fields renvoie les champs exportés de v, une structure ou un pointeur
// vers une structure. Pour toute autre valeur, elle renvoie nil.
func Fields(v any) []Field {
	rv := reflect.ValueOf(v)
	rt := reflect.TypeOf(v)
	if rt == nil || rt.Kind() != reflect.Struct && rt.Kind() != reflect.Pointer {
		return nil
	}
	var out []Field
	for i := range rt.NumField() {
		if !rt.Field(i).IsExported() {
			continue
		}
		out = append(out, Field{Name: rt.Field(i).Name, Value: fmt.Sprint(rv.Field(i).Interface())})
	}
	return out
}

// IsNil indique si v ne contient aucune valeur : nil, ou une valeur nil
// d'un kind qui peut l'être (pointeur, slice, map, fonction, canal, interface).
func IsNil(v any) bool {
	if v == nil {
		return true
	}
	return reflect.ValueOf(v).IsNil()
}

// Reset remet à zéro, dans la structure pointée par ptr, les champs
// exportés étiquetés `reset:"true"`.
func Reset(ptr any) error {
	rv := reflect.ValueOf(ptr)
	if rv.Kind() != reflect.Pointer || rv.IsNil() || rv.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("inspect: Reset needs a non-nil pointer to a struct, got %T", ptr)
	}
	sv := rv.Elem()
	for i := range sv.NumField() {
		if sv.Type().Field(i).Tag.Get("reset") != "true" {
			continue
		}
		sv.Field(i).SetZero()
	}
	return nil
}

// Redact remplace par "***" chaque champ de texte exporté étiqueté
// `secret:"true"` dans la structure pointée par ptr.
func Redact(ptr any) {
	rv := reflect.ValueOf(ptr)
	if rv.Kind() != reflect.Pointer || rv.IsNil() || rv.Elem().Kind() != reflect.Struct {
		return
	}
	sv := rv.Elem()
	for i := range sv.NumField() {
		sf := sv.Type().Field(i)
		if sf.Tag.Get("secret") == "true" && sf.IsExported() && sf.Type.Name() == "string" {
			sv.Field(i).SetString("***")
		}
	}
}
