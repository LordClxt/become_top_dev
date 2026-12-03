## Hint 1
Jalon 1 : un `switch` pour `String`, un autre pour `ParseState` après `strings.ToLower`. Pour `CanTransition`, une `map[State][]State` des transitions permises et `slices.Contains` suffisent. Jalon 2 : `ExecutorFunc` suit exactement le motif `http.HandlerFunc` de la leçon 6.

## Hint 2
Les décorateurs sont des structs non exportées (`retry{next, attempts}`, `logging{next, log}`) qui ont une méthode `Execute`, et que `WithRetry` et `WithLogging` renvoient comme `Executor`. `Chain` applique les décorateurs en partant de la fin de la liste, pour que le premier se retrouve à l'extérieur.

## Hint 3
Jalon 3 : écris une fonction `validate(e Executor, job Job) error` qui fait `if v, ok := e.(Validator); ok { return v.Validate(job) }; return nil`. Chaque décorateur a alors `func (r retry) Validate(job Job) error { return validate(r.next, job) }` et `Unwrap`. Dans `Run`, renvoie `StateSucceeded, nil` littéralement : jamais une variable d'erreur d'un type concret.
