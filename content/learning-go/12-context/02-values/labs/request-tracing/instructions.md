# Suivre une requête de bout en bout

Quand un client signale une erreur, l'équipe de Relay veut retrouver **toutes** les lignes de journal de sa requête, y compris celles du service distant appelé en chemin. Il faut pour ça un identifiant de requête qui suive le travail partout, sans l'ajouter en paramètre à chaque fonction métier.

Le code de départ utilise des chaînes comme clés de contexte, et oublie le contexte à plusieurs endroits.

## Ce que tu dois faire, dans `trace.go`

1. **Des clés qui ne peuvent pas entrer en collision.** Remplace les clés `"request_id"` et `"user"` par des constantes d'un type **non exporté**, créées avec `iota`. Les quatre fonctions `ContextWith…` / `…FromContext` gardent leur signature.
2. **`Trace`** place l'identifiant (celui de l'en-tête `X-Request-Id`, ou `NewID()`) dans le contexte de la requête passée au handler suivant.
3. **`Decorate`** ajoute l'en-tête `X-Request-Id` à une requête **sortante** si son contexte porte un identifiant. Sinon, il ne touche à rien.
4. **`Detach`** renvoie un contexte qui garde les valeurs de `ctx` (l'identifiant, l'utilisateur) mais qui n'est **ni annulé ni limité dans le temps** avec lui. Il servira à lancer un travail qui doit survivre à la réponse.
5. **`ContextHandler`** est un `slog.Handler` qui enveloppe un autre handler et ajoute `request_id` à chaque ligne écrite avec un contexte qui en porte un (`log.InfoContext(ctx, …)`). Attention : `log.With(…)` et `log.WithGroup(…)` appellent `WithAttrs` et `WithGroup` sur le handler ; si tu ne les redéfinis pas, l'enveloppe disparaît.

## Comment c'est vérifié

Un test ajoute au contexte des valeurs avec les clés qu'un autre package pourrait choisir (`"request_id"`, `1`…) et vérifie que les tiennes ne sont pas écrasées. D'autres tests passent par le middleware, une requête sortante, un contexte annulé et un journal JSON.
