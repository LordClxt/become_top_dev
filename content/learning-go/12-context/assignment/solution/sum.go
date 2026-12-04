package lab

import (
	"context"
	"math/rand/v2"
	"time"
)

// Result décrit la fin de SumUntil.
type Result struct {
	Sum        int
	Iterations int
	Reason     string // "number reached" ou "timeout"
}

// SumUntil additionne les nombres renvoyés par next jusqu'à obtenir stop (compté dans la somme)
// ou jusqu'à la fin de ctx.
func SumUntil(ctx context.Context, next func() int, stop int) Result {
	var r Result
	for {
		if ctx.Err() != nil {
			r.Reason = "timeout"
			return r
		}
		n := next()
		r.Sum += n
		r.Iterations++
		if n == stop {
			r.Reason = "number reached"
			return r
		}
	}
}

// RandomSum est l'exercice du livre : des nombres de 0 à 100 000 000 exclu, jusqu'à 1234 ou 2 secondes.
func RandomSum() Result {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return SumUntil(ctx, func() int { return rand.IntN(100_000_000) }, 1234)
}
