# Des handlers qui renvoient une erreur, des réponses problem+json

Les handlers de Comptoir ont la forme `func(w, r) error`, et `Handle` les adapte en `http.Handler`. Aujourd'hui, `Handle` envoie le message brut de toute erreur en texte : des mots de passe de base de données sont partis chez des clients, et une commande introuvable répond 500 dès qu'elle est enveloppée par `fmt.Errorf`.

Réécris `Handle` (et complète `Error`) pour que :

1. **Le statut vienne de l'erreur**, même enveloppée :
   - une erreur de la chaîne qui a une méthode `StatusCode() int` (comme `*web.Error`) choisit le statut ;
   - un `*http.MaxBytesError` donne 413 ;
   - tout le reste donne 500.
2. **La réponse suive la RFC 9457** : `Content-Type: application/problem+json`, et un objet avec `type` (`"about:blank"`), `title` (le texte du statut, `http.StatusText`), `status`, `instance` (le chemin de la requête) et, **pour un statut 4xx seulement**, `detail` : le `Msg` d'un `*web.Error`, ou le message de l'erreur qui a choisi le statut, ou `request body too large` pour le 413.
3. **Rien d'interne ne fuie** : ni la cause (`Err`), ni le contexte ajouté par `fmt.Errorf`, ni le message d'une erreur 5xx. Les erreurs 5xx sont journalisées en `ERROR` avec `method`, `path`, `status` et `error` (le message complet).
4. **Une réponse commencée n'est pas abîmée** : si le handler a déjà écrit puis renvoie une erreur, n'écris rien ; journalise `error after response started` avec l'erreur. `Flush` doit fonctionner à travers `Handle`.
