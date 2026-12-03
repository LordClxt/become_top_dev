## Hint 1
`LoadPost` : ajoute `if err != nil` dans le `defer`. `ErrForbidden` : déclare `type forbidden struct{}` avec deux méthodes, `Error()` et `StatusCode()`, puis `var ErrForbidden error = forbidden{}`. `WithStatus` a besoin de `Unwrap() error { return e.Err }`.

## Hint 2
`Respond` : un type switch ne regarde que l'erreur du dessus. Utilise `errors.AsType[StatusCoder](err)` (ou `var sc StatusCoder; errors.As(err, &sc)`), qui trouve la première erreur ayant la méthode, puis `errors.Is(err, context.DeadlineExceeded)`.

## Hint 3
`NotFoundError.Is` : `t, ok := target.(*NotFoundError)` ; si ce n'est pas le cas, `false`. Sinon, même `Resource` et (`t.ID` vide ou égal à `e.ID`). Pour trier les champs de `ValidationError` : `slices.Sorted(maps.Keys(e.Fields))` puis `strings.Join(…, ", ")`.
