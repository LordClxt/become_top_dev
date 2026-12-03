## Le contexte

Chaque handler de Relay répète les mêmes lignes : lire l'identifiant de requête, journaliser, rattraper les paniques. Et le journal d'accès ne connaît ni le statut ni la taille des réponses. Tu remplaces ces répétitions par des **middlewares**, des fonctions `func(http.Handler) http.Handler`.

## Ta mission

Dans `middleware.go` :

1. **`Chain(h, mws...)`** : le **premier** middleware de la liste est le plus extérieur. `Chain(h, a, b, c)` exécute `a`, puis `b`, puis `c`, puis `h`, puis la fin de `c`, de `b` et de `a`. Le code actuel fait l'inverse.
2. **`RequestID(gen)`** : réutilise l'en-tête `X-Request-ID` de la requête s'il existe ; sinon, appelle `gen()` et place l'identifiant dans l'en-tête de la **requête**, pour les middlewares et handlers suivants. Dans les deux cas, recopie-le dans l'en-tête `X-Request-ID` de la **réponse**.
3. **`AccessLog(log)`** : après le handler, une ligne au niveau Info, de message `request`, avec les attributs `method`, `path`, `status`, `bytes` (octets du corps écrits), `request_id` et `duration`. Si le handler n'a ni appelé `WriteHeader` ni écrit, le statut est 200.
4. **`Recover(log)`** : si le handler panique, journalise au niveau Error un message `panic` avec `path` et `value`, puis, **si rien n'a encore été envoyé**, réponds 500 avec `Content-Type: application/json` et le corps `{"error":"internal error"}`. Si la réponse a commencé, il est trop tard pour changer le statut : journalise seulement. Une panique `http.ErrAbortHandler` est relancée telle quelle : c'est la façon prévue d'interrompre une réponse.

Pour connaître le statut et la taille, enveloppe le `http.ResponseWriter` dans ton propre type. Les handlers doivent pouvoir appeler `http.NewResponseController(w).Flush()` à travers tes middlewares.

Lance `go test ./...` pour vérifier.
