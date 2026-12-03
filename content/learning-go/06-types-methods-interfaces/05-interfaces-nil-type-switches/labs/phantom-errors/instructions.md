## Le ticket

> **#318. L'API d'envoi de jobs est inutilisable depuis la refonte des erreurs.** Des clients rapportent que des jobs parfaitement valides sont refusés. Quand un job est vraiment invalide, ils reçoivent une erreur 500 au lieu d'un 422 qui dit quel champ corriger. Et pendant le pic de ce matin, la file était pleine : le client aurait dû recevoir un 503 avec l'indication de réessayer, il a reçu des 500 et a abandonné. Les logs n'aident pas : on y lit `rejected: <nil>`. Les tests unitaires de `Validate` passent.

Le comportement attendu de `Handle(q, job)` :

| Situation | Status | Retry | Message |
|---|---|---|---|
| job valide, mis en file | 202 | false | `queued` |
| job invalide | 422 | false | le message de l'erreur, par exemple `priority: must be between 1 and 5` |
| file pleine | 503 | true | `queue full` |
| toute autre erreur | 500 | false | `internal error` |

## Ta mission

Le code est réparti entre `errors.go`, `validate.go`, `queue.go` et `handler.go`. Trouve **toutes** les causes racines et corrige-les là où elles sont, sans changer le comportement attendu ci-dessus ni les signatures exportées.

Avant de corriger, note pour toi-même, cause par cause : pourquoi le code compile, et pourquoi les tests de `Validate` ne voyaient rien.
