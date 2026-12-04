## Hint 1
`d, ok := ctx.Deadline()` puis `time.Until(d)`. Pour `Reserve`, pars de `deadline := time.Now().Add(max)`, puis, si le parent a une échéance, remplace-la par `d.Add(-keep)` si celle-ci est plus proche (`Before`).

## Hint 2
`context.WithDeadlineCause(ctx, deadline, ErrBudget)` : `Err` vaudra `context.DeadlineExceeded`, et `Cause` vaudra `ErrBudget`. Si c'est le parent qui expire en premier, la cause reste celle du parent.

## Hint 3
Dans `Score`, place la vérification **avant** d'ajouter l'élément : `if i%64 == 0 { if err := context.Cause(ctx); err != nil { return sum, i, err } }`. Ainsi `i` est exactement le nombre d'éléments déjà additionnés.
