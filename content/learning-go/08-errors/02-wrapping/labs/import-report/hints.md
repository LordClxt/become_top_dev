## Hint 1
Dans `validate`, accumule dans un `var errs []error` et termine par `return errors.Join(errs...)` : c'est `nil` quand il n'y a rien. Pour la priorité, `fmt.Errorf("priority %d: %w", r.Priority, ErrPriority)`. Dans `Import`, n'appelle `save` que si `validate` a renvoyé `nil`.

## Hint 2
`ImportError` a besoin de `func (e *ImportError) Unwrap() []error { return e.Errs }` : c'est la forme « plusieurs enfants » que `errors.Is` sait parcourir. Et `Import` renvoie `nil` littéralement s'il n'y a aucune erreur, jamais un `*ImportError` vide.

## Hint 3
`Flatten` est un type switch sur deux interfaces anonymes : `interface{ Unwrap() error }` (descends dans l'enfant, ou renvoie l'erreur elle-même si l'enfant est nil), `interface{ Unwrap() []error }` (concatène les `Flatten` de chaque enfant), et `default` (une feuille : `[]error{err}`).
