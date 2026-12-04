package ch16

/*
#include "minicalc.h"
*/
import "C"

import (
	"errors"
	"unsafe"
)

var (
	ErrUnknownOp = errors.New("ch16: unknown operator")
	ErrDivByZero = errors.New("ch16: division by zero")
)

// Apply calcule a op b avec mc_apply.
func Apply(op byte, a, b float64) (float64, error) {
	var out C.double
	switch C.mc_apply(C.char(op), C.double(a), C.double(b), &out) {
	case C.MC_OK:
		return float64(out), nil
	case C.MC_DIV_BY_ZERO:
		return 0, ErrDivByZero
	default:
		return 0, ErrUnknownOp
	}
}

// Sum additionne values avec mc_sum, sans copier la slice.
func Sum(values []float64) float64 {
	p := (*C.double)(unsafe.Pointer(unsafe.SliceData(values)))
	return float64(C.mc_sum(p, C.size_t(len(values))))
}
