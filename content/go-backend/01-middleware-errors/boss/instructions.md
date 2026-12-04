# Boss : la pile d'observation complète

Écris dans `stack.go` le paquet `observe`, une pile d'observation pour n'importe quel serveur `net/http`. Pas d'indice : tout le module y passe.

```go
s := observe.New(observe.Config{Logger: logger, TrustRequestID: true})
mux.Handle("GET /orders/{id}", s.Handle(showOrder))   // func(w, r) error
srv := &http.Server{Handler: s.Wrap(mux)}
```

## `New`, `Logger`, `RequestID`

- `Logger()` renvoie un journal construit sur `Config.Logger` (ou `slog.Default()` s'il est nil) qui ajoute `request_id` à tout message écrit avec un contexte de requête, y compris après `With` et `WithGroup`. Sans contexte de requête, pas de `request_id`.
- `RequestID(ctx)` renvoie l'identifiant de la requête, ou `""`.

## `Wrap(h)`

De l'extérieur vers l'intérieur :

1. **Identifiant** : si `TrustRequestID` est vrai et que `X-Request-Id` fait 1 à 64 caractères parmi lettres, chiffres, `-`, `_` et `.`, il est repris ; sinon, 16 octets de `crypto/rand` en hexadécimal. Il est renvoyé dans `X-Request-Id` et rangé dans le contexte.
2. **Journal d'accès** : une ligne `request` par requête, après la réponse, avec `method`, `route` (`r.Pattern`, ou `unmatched`), `status` (200 si rien n'a été écrit), `bytes`, `duration` et `request_id`. Niveau `ERROR` pour un 5xx, `INFO` sinon. Une requête interrompue par une panique qui traverse cette couche reçoit `aborted=true`.
3. **Récupération** : une panique est journalisée (`panic`, niveau `ERROR`, avec `panic`, `method`, `path`, `stack`). Avant toute écriture, la réponse est un problème 500, sans les en-têtes que le handler avait posés ; après, la connexion est coupée avec `http.ErrAbortHandler`. Une panique `http.ErrAbortHandler` passe sans journal. Le serveur ne doit rien écrire dans son propre journal.

## `Handle(h)`

- Un problème est un objet `application/problem+json` avec exactement `type` (`about:blank`), `title`, `status`, `instance` (le chemin), `request_id` et, pour un 4xx, `detail`. En-tête `X-Content-Type-Options: nosniff`.
- Le statut vient de la chaîne : `StatusCode() int` (le `detail` est le `Msg` d'un `*Error`, sinon le message de l'erreur qui a choisi le statut), `*http.MaxBytesError` (413, `request body too large`), sinon 500.
- Un 5xx est journalisé `request failed` avec `method`, `path`, `status`, `error` (complète) et `request_id`. Un 4xx ne l'est pas.
- Une erreur renvoyée après le début de la réponse est seulement journalisée : `error after response started`, avec `error`.
- `http.ResponseController` (`Flush`, `SetWriteDeadline`) doit fonctionner dans un handler, à travers toutes les couches.

## `Go(ctx, task, f)`

Lance `f` dans une goroutine et renvoie un canal fermé quand `f` a terminé. `f` reçoit un contexte qui garde les valeurs de `ctx` (l'identifiant de requête) mais **pas son annulation** : la tâche survit à la fin de la requête. Une panique de `f` ne doit pas arrêter le processus : journalise `panic in background task` (niveau `ERROR`) avec `task`, `panic`, `stack` et `request_id`.

Les tests lancent de vrais serveurs, avec `-race`.
