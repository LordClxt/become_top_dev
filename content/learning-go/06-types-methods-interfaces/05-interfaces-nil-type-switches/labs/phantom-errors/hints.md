## Hint 1
Trois symptômes, trois causes, dans trois fichiers différents. Commence par le plus simple à reproduire : un job valide. Que renvoie `Validate` quand tout va bien, et que vaut ce résultat une fois rangé dans un `error` ? Le log `rejected: <nil>` est un indice.

## Hint 2
Pour les 422 devenus 500 : relis l'ordre des `case` du type switch de `classify`. Pour les 503 devenus 500 : `classify` compare l'erreur reçue à `ErrQueueFull` avec `==`. Deux interfaces sont égales si elles contiennent le même type et la même valeur : quelle valeur `Enqueue` renvoie-t-elle ?

## Hint 3
`validate.go` : renvoie `nil` littéralement quand il n'y a pas d'erreur (ou `return verr` seulement dans les branches d'erreur). `handler.go` : place `case *ValidationError` avant `case error`. `queue.go` : renvoie la variable `ErrQueueFull` au lieu de créer une nouvelle erreur avec `errors.New`.
