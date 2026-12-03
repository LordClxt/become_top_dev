## Hint 1
Jalon 1 : `type permanent struct{ err error }` avec trois méthodes : `Error()` (le message de `err`), `Unwrap()` (renvoie `err`) et `Is(target error) bool { return target == ErrPermanent }`. `IsRetryable` combine `errors.Is` (pour `ErrPermanent` et `context.Canceled`) et `errors.As` ou `AsType` (pour `*PanicError`).

## Hint 2
Jalon 2 : `SafeRun` a une valeur de retour nommée `err` et un `defer` qui appelle `recover()` **directement**. `PanicError.Unwrap` : `err, _ := e.Value.(error); return err` renvoie `nil` quand la valeur n'est pas une erreur.

## Hint 3
Jalon 3 : dans `Retry`, une boucle `for attempt := 1; attempt <= max(attempts, 1); attempt++`, qui ajoute `&JobError{…}` à un `[]error` après chaque échec et fait `break` si `!IsRetryable(err)`. Termine par `return errors.Join(errs...)`. `RunAll` suit le même motif, sur les résultats de `Retry`.
