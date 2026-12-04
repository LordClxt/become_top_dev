package calc

import (
	"errors"
	"fmt"
	"testing"
)

func FuzzParse(f *testing.F) {
	f.Add([]byte("*\n6\n7\n"))
	f.Add([]byte("/\n1\n0"))
	f.Add([]byte("+\n1"))
	f.Fuzz(func(t *testing.T, data []byte) {
		in, err := Parse(data)
		if err != nil {
			if !errors.Is(err, ErrSyntax) {
				t.Fatalf("Parse(%q) : erreur %v sans ErrSyntax", data, err)
			}
			return
		}
		// Ce que Parse accepte doit se calculer sans paniquer, et se relire à l'identique.
		if _, err := Calc(in); err != nil && !errors.Is(err, ErrDivByZero) && !errors.Is(err, ErrUnknownOp) {
			t.Fatalf("Calc(%+v) : %v", in, err)
		}
		again, err := Parse(fmt.Appendf(nil, "%s\n%d\n%d\n", in.Op, in.A, in.B))
		if err != nil || again != in {
			t.Fatalf("aller-retour de %+v : %+v, %v", in, again, err)
		}
	})
}
