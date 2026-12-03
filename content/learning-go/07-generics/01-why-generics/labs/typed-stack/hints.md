## Hint 1
Déclare `type Stack[T any] struct{ vals []T }`, puis remplace `any` par `T` partout, et `(s *Stack)` par `(s *Stack[T])` dans les récepteurs. Le test ne compile pas tant que `Stack` n'est pas générique : c'est normal.

## Hint 2
Pour la valeur zéro : `var zero T; return zero, false`. `Index` compare des éléments : il lui faut `[T comparable]`. `Reverse` ne compare rien : `[T any]` suffit, ce qui lui permet d'accepter des `[][]int`.

## Hint 3
`Reverse` : `out := make([]T, len(s))`, puis `out[len(s)-1-i] = v` dans un `for i, v := range s`. Ne modifie jamais `s` lui-même (pas de `s[i], s[j] = s[j], s[i]`).
