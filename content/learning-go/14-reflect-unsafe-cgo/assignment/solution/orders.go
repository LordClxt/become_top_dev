package ch16

import "reflect"

// OrderInfo est la structure du livre (sample_code/orders). Ne la modifie pas.
type OrderInfo struct {
	OrderCode   rune
	Amount      int
	OrderNumber uint16
	Items       []string
	IsReady     bool
}

// SmallOrderInfo a les mêmes champs qu'OrderInfo, rangés pour occuper le moins de mémoire possible.
type SmallOrderInfo struct {
	Items       []string
	Amount      int
	OrderCode   rune
	OrderNumber uint16
	IsReady     bool
}

// FieldLayout décrit la place d'un champ dans une structure.
type FieldLayout struct {
	Name   string
	Offset uintptr
	Size   uintptr
}

// Report décrit la disposition d'un type structure.
type Report struct {
	Size    uintptr
	Fields  []FieldLayout
	Padding uintptr // octets qui n'appartiennent à aucun champ
}

// Layout renvoie la disposition du type structure de v (une structure ou un
// pointeur vers une structure), et ok à false pour tout autre type.
func Layout(v any) (Report, bool) {
	t := reflect.TypeOf(v)
	if t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nil || t.Kind() != reflect.Struct {
		return Report{}, false
	}
	r := Report{Size: t.Size(), Padding: t.Size()}
	for i := range t.NumField() {
		f := t.Field(i)
		r.Fields = append(r.Fields, FieldLayout{Name: f.Name, Offset: f.Offset, Size: f.Type.Size()})
		r.Padding -= f.Type.Size()
	}
	return r, true
}
