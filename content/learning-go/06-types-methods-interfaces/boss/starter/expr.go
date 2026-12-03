package lab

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

func (n Num) Eval(env map[string]float64) (float64, error) { return 0, nil }
func (n Num) String() string                                { return "" }

func (v Var) Eval(env map[string]float64) (float64, error) { return 0, nil }
func (v Var) String() string                                { return "" }

func (a Add) Eval(env map[string]float64) (float64, error) { return 0, nil }
func (a Add) String() string                                { return "" }

func (m Mul) Eval(env map[string]float64) (float64, error) { return 0, nil }
func (m Mul) String() string                                { return "" }

// Simplify simplifie l'expression de bas en haut.
func Simplify(e Expr) Expr { return e }

// Derive dérive e par rapport à v, sans simplifier.
func Derive(e Expr, v string) Expr { return Num(0) }

// Vars renvoie les variables de e, sans doublon, triées.
func Vars(e Expr) []string { return nil }
