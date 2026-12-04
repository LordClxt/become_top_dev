package ch16

/*
#include "minicalc.h"
*/
import "C"

import "errors"

var (
	ErrUnknownOp = errors.New("ch16: unknown operator")
	ErrDivByZero = errors.New("ch16: division by zero")
)

// Apply calcule a op b avec mc_apply.
func Apply(op byte, a, b float64) (float64, error) {
	// TODO (exercice 3)
	return 0, nil
}

// Sum additionne values avec mc_sum, sans copier la slice.
func Sum(values []float64) float64 {
	// TODO (exercice 3)
	return 0
}
