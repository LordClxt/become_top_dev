# Rattraper les paniques et journaliser chaque requête

Comptoir a deux middlewares d'observation écrits à la hâte, et l'incident de la nuit dernière les a pris en défaut : un export CSV a paniqué au milieu, et les clients ont reçu un fichier terminé par `internal error` avec un statut 200. Le journal d'accès disait 200 pour toutes les requêtes, même pour celles qui avaient paniqué, et la pile n'était nulle part.

Réécris `Recover` et `AccessLog` dans `obs.go`.

**`Recover(log)`**

1. Une panique du handler est rattrapée et journalisée en `ERROR`, avec le message `panic` et les attributs `panic` (la valeur), `method`, `path` et `stack` (la pile, `debug.Stack()`). Journalise avec le contexte de la requête.
2. Si la réponse **n'a pas commencé**, réponds `500` avec `http.Error(…, "internal error", 500)`. Les en-têtes posés par le handler avant sa panique (un `Set-Cookie`, un `Content-Type` JSON) ne doivent pas partir avec ce 500 ; ceux posés **avant** `Recover` (comme `X-Request-Id`) restent.
3. Si la réponse **a commencé**, n'écris plus rien : coupe la connexion avec `panic(http.ErrAbortHandler)`, sans ligne `superfluous` dans le journal du serveur.
4. Une panique avec la valeur `http.ErrAbortHandler` est une interruption voulue : relance-la telle quelle, sans journal.

**`AccessLog(log)`**

Une ligne `request` par requête, **après** la réponse, avec `method`, `route` (`r.Pattern`, ou `unmatched` s'il est vide), `status` (200 si le handler n'a rien écrit), `bytes` (octets du corps), `duration`. Niveau `INFO`, ou `ERROR` pour un statut 5xx. Une requête interrompue par une panique (qu'elle vienne du handler ou de `Recover`) est quand même journalisée, avec `aborted=true`, et la panique continue.

Les deux middlewares enveloppent le `ResponseWriter` : garde `Unwrap`.
