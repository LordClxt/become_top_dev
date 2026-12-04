package lab

import "context"

// Result décrit la fin de SumUntil.
type Result struct {
	Sum        int
	Iterations int
	Reason     string // "number reached" ou "timeout"
}

// SumUntil additionne les nombres renvoyés par next jusqu'à obtenir stop (compté dans la somme)
// ou jusqu'à la fin de ctx.
func SumUntil(ctx context.Context, next func() int, stop int) Result {
	return Result{}
}

// RandomSum est l'exercice du livre : des nombres de 0 à 100 000 000 exclu, jusqu'à 1234 ou 2 secondes.
func RandomSum() Result {
	return Result{}
}
