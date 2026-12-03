## Hint 1
Quatre symptômes, quatre causes. Commence par l'import valide : que devient la valeur de retour `err` d'`Import` quand la fonction renvoie `nil` ? Le `%!w(<nil>)` du log est un indice. Pour la panique : relis la règle sur l'endroit où `recover` doit être appelé.

## Hint 2
Pour le 409 : relis le verbe utilisé pour envelopper l'erreur de `store.Save`. Pour le 422 : `parseRow` crée une erreur d'un certain type, et `Handle` en cherche une d'un autre. `RowError` et `*RowError` sont-ils le même type pour `errors.As` ?

## Hint 3
`importer.go` : ajoute `if err != nil` dans le `defer`, et remplace `%v` par `%w` dans `save job`. Pour le 422, choisis un seul style : soit `parseRow` renvoie `RowError{…}` (valeur), soit `Handle` cherche un `*RowError` (et `Error`/`Unwrap` passent en récepteur pointeur). `handler.go` + `safe.go` : `recover()` doit être appelé dans la fonction différée elle-même ; garde l'utilitaire pour journaliser la valeur et la pile.
