package lab

import (
	"fmt"
	"slices"
	"strconv"
)

// Expr est une expression arithmétique.
type Expr interface {
	Eval(env map[string]float64) (float64, error)
	String() string
}

// Num est une constante.
type Num float64

// Var est une variable.
type Var string

// Add est la somme L + R.
type Add struct{ L, R Expr }

// Mul est le produit L * R.
type Mul struct{ L, R Expr }

func (n Num) Eval(map[string]float64) (float64, error) { return float64(n), nil }
func (n Num) String() string                            { return strconv.FormatFloat(float64(n), 'g', -1, 64) }

func (v Var) Eval(env map[string]float64) (float64, error) {
	x, ok := env[string(v)]
	if !ok {
		return 0, fmt.Errorf("unknown variable %q", string(v))
	}
	return x, nil
}
func (v Var) String() string { return string(v) }

func evalBoth(l, r Expr, env map[string]float64) (float64, float64, error) {
	a, err := l.Eval(env)
	if err != nil {
		return 0, 0, err
	}
	b, err := r.Eval(env)
	if err != nil {
		return 0, 0, err
	}
	return a, b, nil
}

func (a Add) Eval(env map[string]float64) (float64, error) {
	x, y, err := evalBoth(a.L, a.R, env)
	return x + y, err
}
func (a Add) String() string { return "(" + a.L.String() + " + " + a.R.String() + ")" }

func (m Mul) Eval(env map[string]float64) (float64, error) {
	x, y, err := evalBoth(m.L, m.R, env)
	return x * y, err
}
func (m Mul) String() string { return "(" + m.L.String() + " * " + m.R.String() + ")" }

// isNum dit si e est la constante n.
func isNum(e Expr, n float64) bool {
	c, ok := e.(Num)
	return ok && float64(c) == n
}

// Simplify simplifie l'expression de bas en haut.
func Simplify(e Expr) Expr {
	switch x := e.(type) {
	case Add:
		l, r := Simplify(x.L), Simplify(x.R)
		ln, lok := l.(Num)
		rn, rok := r.(Num)
		switch {
		case lok && rok:
			return ln + rn
		case isNum(r, 0):
			return l
		case isNum(l, 0):
			return r
		}
		return Add{l, r}
	case Mul:
		l, r := Simplify(x.L), Simplify(x.R)
		ln, lok := l.(Num)
		rn, rok := r.(Num)
		switch {
		case lok && rok:
			return ln * rn
		case isNum(l, 0) || isNum(r, 0):
			return Num(0)
		case isNum(r, 1):
			return l
		case isNum(l, 1):
			return r
		}
		return Mul{l, r}
	}
	return e // Num, Var ou type inconnu : rien à simplifier
}

// Derive dérive e par rapport à v, sans simplifier.
func Derive(e Expr, v string) Expr {
	switch x := e.(type) {
	case Num:
		return Num(0)
	case Var:
		if string(x) == v {
			return Num(1)
		}
		return Num(0)
	case Add:
		return Add{Derive(x.L, v), Derive(x.R, v)}
	case Mul:
		return Add{Mul{Derive(x.L, v), x.R}, Mul{x.L, Derive(x.R, v)}}
	}
	panic(fmt.Sprintf("Derive: unsupported expression type %T", e))
}

// Vars renvoie les variables de e, sans doublon, triées.
func Vars(e Expr) []string {
	seen := map[string]bool{}
	var walk func(Expr)
	walk = func(e Expr) {
		switch x := e.(type) {
		case Var:
			seen[string(x)] = true
		case Add:
			walk(x.L)
			walk(x.R)
		case Mul:
			walk(x.L)
			walk(x.R)
		}
	}
	walk(e)
	names := make([]string, 0, len(seen))
	for n := range seen {
		names = append(names, n)
	}
	slices.Sort(names)
	return names
}
