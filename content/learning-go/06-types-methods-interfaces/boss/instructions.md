## Contexte

Relay accepte des règles de priorité écrites par les clients, comme `2 * load + retries * 0`. Avant de les évaluer des millions de fois, on veut les **simplifier**, et pour régler automatiquement les seuils, les **dériver**. Une expression est un arbre dont chaque nœud est d'un type différent : c'est le terrain idéal des interfaces et du type switch.

```go
type Expr interface {
	Eval(env map[string]float64) (float64, error)
	String() string
}

type Num float64           // une constante
type Var string            // une variable
type Add struct{ L, R Expr } // L + R
type Mul struct{ L, R Expr } // L * R
```

Les quatre types sont des **valeurs** (pas de pointeurs) et satisfont `Expr`. Ils sont tous comparables : deux expressions de même forme sont égales avec `==`.

## Ta mission

Dans `expr.go`, implémente :

| Élément | Rôle |
|---|---|
| `Eval` sur chaque type | la valeur de l'expression ; une variable absente de `env` donne une erreur qui contient `unknown variable "x"` |
| `String` sur chaque type | `Num` : `strconv.FormatFloat(f, 'g', -1, 64)` (`2`, `0.5`, `-3`) ; `Var` : son nom ; `Add` : `(L + R)` ; `Mul` : `(L * R)` |
| `Simplify(e Expr) Expr` | simplifie de bas en haut (les enfants d'abord), avec les règles ci-dessous |
| `Derive(e Expr, v string) Expr` | la dérivée par rapport à la variable `v`, **sans** simplifier |
| `Vars(e Expr) []string` | les noms de variables présents, sans doublon, triés |

### Règles de simplification

Après avoir simplifié `L` et `R` :

1. `Num + Num` et `Num * Num` deviennent un seul `Num`.
2. `x + 0` et `0 + x` deviennent `x`.
3. `x * 1` et `1 * x` deviennent `x`.
4. `x * 0` et `0 * x` deviennent `Num(0)`.
5. Sinon, on garde un `Add` ou un `Mul` des enfants simplifiés.

`Simplify` renvoie une nouvelle expression, sans modifier celle qu'il reçoit.

### Règles de dérivation

- une constante : `0` ; la variable `v` : `1` ; une autre variable : `0` ;
- `(L + R)' = L' + R'` ;
- `(L * R)' = L' * R + L * R'`, c'est-à-dire `Add{Mul{L', R}, Mul{L, R'}}`.

Exemple : `Simplify(Derive(Mul{Var("x"), Var("x")}, "x"))` donne `(x + x)`.

## Contraintes

- Un type inconnu passé à `Simplify`, `Derive` ou `Vars` (un `Expr` défini par quelqu'un d'autre) est renvoyé tel quel par `Simplify`, provoque une panique qui nomme son type dans `Derive`, et n'apporte aucune variable à `Vars`.
- Un test compare `Eval(Simplify(e))` à `Eval(e)` sur des milliers d'expressions aléatoires.

Pas d'indice pour ce combat.
