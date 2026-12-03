package lab

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

var x, y = Var("x"), Var("y")

func TestString(t *testing.T) {
	cases := map[string]Expr{
		"2":                     Num(2),
		"0.5":                   Num(0.5),
		"-3":                    Num(-3),
		"x":                     x,
		"(x + 1)":               Add{x, Num(1)},
		"((2 * x) + (y * 0.5))": Add{Mul{Num(2), x}, Mul{y, Num(0.5)}},
	}
	for want, e := range cases {
		if got := e.String(); got != want {
			t.Errorf("String() = %q, attendu %q", got, want)
		}
	}
	if got := fmt.Sprint(Mul{x, y}); got != "(x * y)" {
		t.Errorf("fmt.Sprint doit utiliser String : %q", got)
	}
}

func TestEval(t *testing.T) {
	env := map[string]float64{"x": 3, "y": -2}
	e := Add{Mul{Num(2), x}, Mul{y, y}}
	if got, err := e.Eval(env); err != nil || got != 10 {
		t.Fatalf("Eval = %v, %v ; attendu 10", got, err)
	}
	_, err := Add{x, Var("load")}.Eval(env)
	if err == nil || !strings.Contains(err.Error(), `unknown variable "load"`) {
		t.Fatalf("variable absente : erreur %v", err)
	}
}

func TestSimplifyRules(t *testing.T) {
	cases := []struct{ in, want Expr }{
		{Add{Num(2), Num(3)}, Num(5)},
		{Mul{Num(2), Num(3)}, Num(6)},
		{Add{x, Num(0)}, x},
		{Add{Num(0), x}, x},
		{Mul{x, Num(1)}, x},
		{Mul{Num(1), x}, x},
		{Mul{x, Num(0)}, Num(0)},
		{Mul{Num(0), Add{x, y}}, Num(0)},
		{Add{x, y}, Add{x, y}},
		{Add{Mul{Num(2), Num(3)}, Mul{x, Add{Num(1), Num(0)}}}, Add{Num(6), x}},
		{Add{Mul{y, Num(0)}, Mul{Num(1), Add{x, Mul{Num(0), y}}}}, x},
		{Mul{Add{Num(1), Num(1)}, Add{x, Num(0)}}, Mul{Num(2), x}},
	}
	for _, c := range cases {
		if got := Simplify(c.in); got != c.want {
			t.Errorf("Simplify(%v) = %v, attendu %v", c.in, got, c.want)
		}
	}
}

func TestSimplifyDoesNotMutate(t *testing.T) {
	in := Add{Mul{x, Num(1)}, Num(0)}
	before := in.String()
	Simplify(in)
	if in.String() != before {
		t.Fatal("Simplify ne doit pas modifier son entrée")
	}
}

func TestDerive(t *testing.T) {
	cases := []struct {
		e    Expr
		v    string
		want string
	}{
		{Num(4), "x", "0"},
		{x, "x", "1"},
		{y, "x", "0"},
		{Mul{x, x}, "x", "(x + x)"},
		{Add{Mul{Num(3), x}, y}, "x", "3"},
		{Mul{x, y}, "y", "x"},
		{Mul{Mul{x, x}, x}, "x", "(((x + x) * x) + (x * x))"},
	}
	for _, c := range cases {
		if got := Simplify(Derive(c.e, c.v)).String(); got != c.want {
			t.Errorf("d/d%s %v = %s, attendu %s", c.v, c.e, got, c.want)
		}
	}
	raw := Derive(Mul{x, Num(2)}, "x")
	if raw != (Add{Mul{Num(1), Num(2)}, Mul{x, Num(0)}}) {
		t.Errorf("Derive ne doit pas simplifier : %v", raw)
	}
}

func TestVars(t *testing.T) {
	e := Add{Mul{Var("retries"), Var("load")}, Add{Var("load"), Num(1)}}
	if got := Vars(e); !slices.Equal(got, []string{"load", "retries"}) {
		t.Fatalf("Vars = %v", got)
	}
	if got := Vars(Num(1)); len(got) != 0 {
		t.Fatalf("Vars(Num) = %v", got)
	}
}

// neg est un Expr inconnu du package : Simplify le renvoie tel quel.
type neg struct{ e Expr }

func (n neg) Eval(env map[string]float64) (float64, error) {
	v, err := n.e.Eval(env)
	return -v, err
}
func (n neg) String() string { return "-" + n.e.String() }

func TestUnknownExprType(t *testing.T) {
	n := neg{x}
	if got := Simplify(Add{n, Num(0)}); got != Expr(n) {
		t.Errorf("Simplify(neg + 0) = %v, attendu le neg inchangé", got)
	}
	if got := Vars(Add{n, y}); !slices.Equal(got, []string{"y"}) {
		t.Errorf("Vars ignore les types inconnus : %v", got)
	}
	defer func() {
		r := recover()
		if r == nil || !strings.Contains(fmt.Sprint(r), "neg") {
			t.Errorf("Derive d'un type inconnu doit paniquer en nommant le type, panique : %v", r)
		}
	}()
	Derive(n, "x")
}

func randomExpr(r *rand.Rand, depth int) Expr {
	if depth == 0 || r.IntN(4) == 0 {
		switch r.IntN(3) {
		case 0:
			return Num(float64(r.IntN(3))) // 0, 1 ou 2 : déclenche les règles
		case 1:
			return x
		default:
			return y
		}
	}
	if r.IntN(2) == 0 {
		return Add{randomExpr(r, depth-1), randomExpr(r, depth-1)}
	}
	return Mul{randomExpr(r, depth-1), randomExpr(r, depth-1)}
}

func TestSimplifyPreservesValue(t *testing.T) {
	r := rand.New(rand.NewPCG(6, 2026))
	env := map[string]float64{"x": 1.5, "y": -0.75}
	for i := 0; i < 5000; i++ {
		e := randomExpr(r, 5)
		want, err1 := e.Eval(env)
		s := Simplify(e)
		got, err2 := s.Eval(env)
		if err1 != nil || err2 != nil || math.Abs(got-want) > 1e-9 {
			t.Fatalf("%v vaut %v, mais sa simplification %v vaut %v (%v, %v)", e, want, s, got, err1, err2)
		}
		if len(s.String()) > len(e.String()) {
			t.Fatalf("la simplification %v est plus longue que %v", s, e)
		}
	}
}
