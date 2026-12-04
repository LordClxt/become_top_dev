package ch16

// OrderInfo est la structure du livre (sample_code/orders). Ne la modifie pas.
type OrderInfo struct {
	OrderCode   rune
	Amount      int
	OrderNumber uint16
	Items       []string
	IsReady     bool
}

// SmallOrderInfo a les mêmes champs qu'OrderInfo, rangés pour occuper le moins de mémoire possible.
//
// TODO (exercice 2) : réordonne les champs.
type SmallOrderInfo struct {
	OrderCode   rune
	Amount      int
	OrderNumber uint16
	Items       []string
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
	// TODO (exercice 2)
	return Report{}, false
}
