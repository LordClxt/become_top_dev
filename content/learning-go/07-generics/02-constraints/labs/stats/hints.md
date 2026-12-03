## Hint 1
Le point de départ ne prend que des `float64` : les tests, qui passent des `time.Duration`, des `Celsius` et des chaînes, ne compilent pas. Pour `Number`, liste les types avec `|` et n'oublie pas `~` devant chacun : `time.Duration` est déclaré `type Duration int64`.

## Hint 2
`Sum`, `Mean` : `[T Number]`. `Max`, `MinMax`, `Clamp` : `[T cmp.Ordered]` (les chaînes s'ordonnent aussi). `SortedKeys[K cmp.Ordered, V any]` pour pouvoir trier les clés. `CountBy[T any, K comparable]` : les clés d'une map doivent être comparables, rien de plus.

## Hint 3
Pour `Max`, ne pars pas de la valeur zéro (une liste de nombres négatifs aurait 0 pour maximum) : pars de `xs[0]`. `Mean` : `float64(Sum(xs)) / float64(len(xs))`. `SortedKeys` : remplis une slice avec les clés, puis `slices.Sort`. `Clamp` : `min(max(v, lo), hi)` avec les fonctions prédéclarées `min` et `max` (Go 1.21).
