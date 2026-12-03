## Contexte

Le service qui relance les jobs en échec lit une variable globale, écrit avec `log.Printf` et horodate avec `time.Now()`. Personne n'ose y toucher : il n'a aucun test. Ta mission est de le rendre testable **sans changer ce qu'il fait**, en injectant ses trois dépendances.

## Ta mission

Dans `service.go` :

- `LoggerFunc` doit satisfaire `Logger` : sa méthode `Log` appelle la fonction.
- `NewService(store, log, now)` garde ses trois dépendances ; `Retry` ne doit plus utiliser ni `defaultStore`, ni le package `log`, ni `time.Now`.
- `Retry(id)` :
  - job inconnu : erreur dont le message contient l'identifiant entre guillemets (`%q`), rien n'est enregistré ni logué ;
  - job dont le statut n'est pas `"failed"` : erreur, rien n'est enregistré ni logué ;
  - sinon : le statut passe à `"queued"`, `Attempts` augmente de 1, `UpdatedAt` prend l'heure donnée par l'horloge, le job est enregistré, puis le service logue exactement `retry j1 (attempt 2)` ;
  - si l'enregistrement échoue, `Retry` renvoie cette erreur et ne logue rien.

Dans `memstore.go`, `MemStore` est le stockage en mémoire utilisé par le mode démo : `NewMemStore()` le crée vide, `Save` enregistre ou remplace un job, `Get` le relit. Le `*MemStore` doit satisfaire `JobStore`.

Ne modifie que `service.go` et `memstore.go`.
