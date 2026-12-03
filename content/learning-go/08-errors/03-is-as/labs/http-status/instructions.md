## Le contexte

L'API de Relay répond `500` à presque tout. Un article introuvable devrait donner `404`, un formulaire invalide `422`, un accès refusé `403`, et un délai dépassé `504`. Le code a été écrit avant que les erreurs ne soient enveloppées : `Respond` fait un type switch sur l'erreur du dessus, et `LoadPost` ajoute son contexte avec un `defer` un peu trop zélé.

L'idée, reprise de Laravel Go : **une erreur choisit elle-même son statut** grâce à une méthode `StatusCode() int`. `Respond` cherche la première erreur de l'arbre qui en a une, même enveloppée dans du contexte.

## Ta mission

Dans `status.go` :

1. **`LoadPost`** : le `defer` n'enveloppe l'erreur avec `load post <id>: ` que s'il y en a une. En cas de succès, l'erreur est `nil`.
2. **`ValidationError`** : `Error()` renvoie `invalid fields: body, title` (champs triés), et `StatusCode()` renvoie 422.
3. **`ErrForbidden`** : une sentinelle de message `forbidden` et de statut 403. `errors.New` ne suffit pas (on ne peut pas lui ajouter de méthode) : utilise une valeur d'un type non exporté.
4. **`WithStatus`** : donne un statut à une erreur qui n'en a pas ; `Error()` renvoie le message de l'erreur enveloppée, et elle reste trouvable par `errors.Is`.
5. **`NotFoundError.Is`** : `errors.Is(err, &NotFoundError{Resource: "post"})` reconnaît **tout** article introuvable ; avec un `ID`, il faut le même ID. Une cible d'un autre type ne correspond jamais.
6. **`Respond(err)`** renvoie le statut et le corps :

| Erreur | Statut | Corps |
|---|---|---|
| `nil` | 200 | `ok` |
| une erreur de l'arbre a `StatusCode()` (la première trouvée) | son statut | **son** message, sans le contexte autour |
| l'arbre contient `context.DeadlineExceeded` | 504 | `gateway timeout` |
| sinon | 500 | `internal server error` |

Lance `go test ./...` pour vérifier.
