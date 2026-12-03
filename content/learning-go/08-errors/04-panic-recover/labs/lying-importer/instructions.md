## Le ticket

> **#447. L'import de jobs répond n'importe quoi depuis la refonte des erreurs.** Depuis qu'on ajoute du contexte aux erreurs, même les imports parfaitement valides répondent `500 internal error`, alors que les jobs sont bien enregistrés. Un fichier avec une ligne mal formée devrait répondre 422 en indiquant la ligne : il répond 500. Un job déjà existant devrait répondre 409 : 500 aussi. Et hier soir, un client branché sur un stockage mal configuré a fait **tomber tout le service**, alors que l'endpoint est censé rattraper les paniques. Les logs montrent des messages comme `import batch: %!w(<nil>)`. Tout compile et `go vet` ne dit rien.

Le comportement attendu de `Handle(store, body)` :

| Situation | Status | Message |
|---|---|---|
| toutes les lignes importées | 200 | `imported 3 jobs` |
| une ligne invalide | 422 | le message de la ligne, par exemple `line 2: invalid row: priority "9"` |
| un job déjà existant (`ErrDuplicate`) | 409 | `duplicate job after 1 imported` |
| le stockage panique | 500 | `internal error`, et le service continue |
| toute autre erreur | 500 | `internal error` |

## Ta mission

Le code est réparti entre `errors.go`, `importer.go`, `safe.go` et `handler.go`. Trouve **toutes** les causes racines et corrige-les là où elles sont, sans changer le tableau ci-dessus ni les signatures exportées (`Import`, `Handle`, `Store`, `RowError`, `ErrDuplicate`, `ErrInvalid`).

Avant de corriger, note pour toi-même, cause par cause :

1. pourquoi le code compile et passe `go vet` ;
2. quel est le plus petit programme qui reproduit le problème.

Lance `go test ./...` pour vérifier.
