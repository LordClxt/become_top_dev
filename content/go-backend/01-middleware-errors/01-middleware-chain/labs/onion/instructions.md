# Les couches de l'oignon : ordre, court-circuit et en-têtes au retour

Les quatre middlewares de Comptoir, dans `mw.go`, ont chacun un défaut.

1. **`Chain(h, mws...)`** applique les middlewares à l'envers : avec `Chain(h, A, B, C)`, la requête doit traverser A, puis B, puis C, puis le handler.
2. **`RequireToken(token)`** répond 401… puis appelle quand même le handler. Sans jeton `Authorization: Bearer <token>` exact, la réponse doit être `401`, l'en-tête `WWW-Authenticate: Bearer`, le corps `unauthorized`, et le handler ne doit **pas** s'exécuter. Compare le jeton en temps constant (`crypto/subtle`) : une comparaison `!=` s'arrête au premier octet différent, et son temps de réponse aide à deviner le jeton.
3. **`SecurityHeaders`** pose ses en-têtes après `next` : ils n'arrivent jamais.
4. **`ServerTiming`** a besoin de la durée du handler, donc d'agir **après** lui… mais un en-tête posé après `next` arrive trop tard. Trouve le moyen de poser `Server-Timing: app;dur=<ms, 3 décimales>` au dernier moment possible : juste avant l'envoi des en-têtes, que le handler appelle `WriteHeader`, `Write`, ou rien du tout. `http.NewResponseController(w).Flush()` doit encore fonctionner derrière ce middleware.
