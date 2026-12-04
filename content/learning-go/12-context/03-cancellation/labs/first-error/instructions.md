# La première erreur arrête tout le monde

Pour afficher le tableau de bord d'un client, Relay récupère plusieurs jobs auprès d'un service distant. Aujourd'hui, `FetchAll` les demande l'un après l'autre : lent. Et si un appel échoue, il faut quand même attendre la fin de ceux qui tournent, alors que la page renverra une erreur de toute façon.

Tu vas écrire `Group`, une version simplifiée du `errgroup` que l'équipe Go publie dans `golang.org/x/sync`, puis t'en servir.

## Ce que tu dois faire, dans `group.go`

1. **`WithContext(ctx)`** renvoie un `*Group` et un contexte enfant de `ctx` créé avec `context.WithCancelCause`.
2. **`Go(f)`** lance `f` dans une goroutine. La **première** erreur renvoyée par une tâche est gardée, et annule le contexte du groupe **avec cette erreur pour cause**. Les erreurs suivantes (souvent des `context canceled`, conséquences de la première) sont ignorées.
3. **`SetLimit(n)`** : au plus `n` tâches tournent en même temps ; `Go` attend qu'une place se libère. Un canal avec tampon de taille `n` fait un très bon sémaphore.
4. **`Wait()`** attend toutes les tâches, **annule le contexte** dans tous les cas (sinon il fuit), et renvoie la première erreur.
5. **`FetchAll`** utilise un `Group` limité à 3, passe **le contexte du groupe** à `fetch`, et range chaque résultat à son indice pour garder l'ordre de `ids`.

## Comment c'est vérifié

Les tests mesurent le nombre maximal d'appels simultanés (exactement 3), vérifient qu'une erreur arrête en moins d'une seconde des appels qui dureraient 5 secondes, que `context.Cause` renvoie la première erreur, et qu'aucune goroutine ne reste bloquée.
