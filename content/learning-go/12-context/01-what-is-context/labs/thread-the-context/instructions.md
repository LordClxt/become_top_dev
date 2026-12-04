# Faire suivre le contexte, de la requête au service distant

La route `POST /jobs/{id}/retry` de Relay retrouve un job dans le `Store`, puis prévient un service distant. Toutes les fonctions acceptent déjà un `ctx context.Context` en premier paramètre… mais personne ne s'en sert : le handler part de `context.Background()`, `Retry` en fabrique d'autres, et `Notify` construit sa requête sans contexte.

Résultat en production : quand un client abandonne sa requête, le serveur continue d'attendre une base lente et un service distant qui ne répond plus.

## Ce que tu dois faire, dans `retry.go`

1. Dans le handler, pars du contexte de la requête : `r.Context()`.
2. Dans `Retry`, passe **le même** `ctx` à `Store.Find` et à `Notifier.Notify`. Ne crée aucun contexte avec `context.Background()` ou `context.TODO()`.
3. Dans `Notify`, construis la requête avec `http.NewRequestWithContext(ctx, …)`. Une erreur de `Do` commence par `notify <id>: ` et enveloppe la cause avec `%w`.
4. Le handler répond :
   - 204 si tout va bien ;
   - 404 si l'erreur enveloppe `ErrNotFound` ;
   - 503 si le contexte de la requête est terminé (`ctx.Err() != nil`) ;
   - 500 sinon.

## Comment c'est vérifié

Les tests ajoutent une valeur au contexte de la requête et vérifient que le `Store` la reçoit : c'est la preuve que c'est **le même** contexte qui descend. Ils annulent ensuite une requête après 50 ms et mesurent que le handler rend la main en moins d'une seconde, alors que le `Store` et le service distant mettraient 5 secondes.
