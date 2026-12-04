## Contexte

À chaque déploiement, Relay perd du travail :

- le serveur HTTP est arrêté brutalement : les requêtes en cours reçoivent une connexion coupée ;
- un job qui attend un service distant muet bloque son worker pour toujours ;
- quand un job échoue, impossible de retrouver la requête HTTP qui l'a créé : la file ne transporte pas le contexte.

`logctx.go` est fourni (ne le modifie pas) : l'identifiant de requête dans le contexte et le `ContextHandler` de `slog` de la leçon sur les valeurs. Tu travailles dans `pool.go`, `server.go` et `api.go`.

## Jalon 1 : un délai par job, un arrêt sans fuite (`pool.go`)

`(*Pool).Run(ctx, jobs, out)` lance `Workers` goroutines qui exécutent les jobs avec `Handle`.

- Chaque job tourne avec un contexte enfant de `ctx`, limité à `Job.Timeout` (ou `DefaultTimeout` s'il vaut 0), **avec la cause `ErrJobTimeout`**.
- Si le handler échoue **et** que le contexte du job est terminé, le résultat est `job <id>: ` suivi de `context.Cause` du job (il enveloppe donc `ErrJobTimeout` pour un délai dépassé). Sinon, l'erreur du handler est gardée telle quelle.
- Chaque job écrit une ligne `job done` avec le contexte du job : niveau Info, ou Warn en cas d'erreur, attributs `job`, `duration` et, en cas d'erreur, `error`.
- `Run` renvoie `nil` quand `jobs` est fermé et que tout est traité, ou `context.Cause(ctx)` quand `ctx` est annulé. Dans ce cas, **aucune** goroutine ne doit rester bloquée : ni sur la lecture de `jobs`, ni sur un envoi dans `out` que personne ne lit.

## Jalon 2 : un arrêt propre du serveur (`server.go`)

`Serve(ctx, srv, ln, grace)` sert `srv` sur `ln`. Quand `ctx` est annulé (le signal d'arrêt) :

1. il appelle `srv.Shutdown` avec un contexte limité à `grace` : le serveur refuse les nouvelles connexions et attend les requêtes en cours ;
2. si elles finissent à temps, `Serve` renvoie `nil` ;
3. sinon, il **annule le contexte de toutes les requêtes encore en cours avec la cause `ErrShutdown`**, ferme le serveur avec `srv.Close()`, et renvoie une erreur qui enveloppe `context.DeadlineExceeded`.

Le piège : si le contexte des requêtes (`srv.BaseContext`) dérive directement de `ctx`, toutes les requêtes sont annulées **dès le signal d'arrêt**, et le délai de grâce ne sert à rien. Il doit garder les valeurs de `ctx` sans son annulation, et être annulable par `Serve` lui-même.

## Jalon 3 : de la requête HTTP au journal du worker (`api.go`, `pool.go`)

- **`Enqueue`** lit `{"id": "...", "timeout_ms": 500}` (400 si le JSON est invalide ou l'`id` vide), garde l'en-tête `X-Request-Id` (ou `NewID()`) dans `Job.RequestID`, et le renvoie au client.
- Si la file est pleine, `Enqueue` attend une place **tant que la requête est active**. Si elle se termine avant (client parti, délai), il répond 503 sans rien ajouter. Sinon : 202.
- Dans le worker, le contexte du job **porte `Job.RequestID`** (avec `ContextWithRequestID`) quand il n'est pas vide : le handler peut le lire, et la ligne `job done` l'affiche grâce au `ContextHandler`.

Un contexte ne traverse pas une file : seule une valeur copiée dans le job peut le faire. C'est exactement ce que font les files de jobs des frameworks.

Lance `go test ./... -run TestM1` (puis `TestM2`, `TestM3`) pour valider jalon par jalon.
