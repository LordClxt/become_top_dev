# Un identifiant de requête du répartiteur jusqu'au journal

Quand un client signale une erreur, le support doit retrouver **toutes** les lignes de journal de sa requête. Le paquet `reqid` doit le permettre ; aujourd'hui, il ne marche pas.

1. **`WithID` et `FromContext`** utilisent la clé chaîne `"request_id"`, que n'importe quelle autre bibliothèque peut écraser ou lire par erreur, et `FromContext` panique sur un contexte sans identifiant. Utilise un type de clé non exporté ; `FromContext` renvoie `"", false` quand il n'y a rien.
2. **`Middleware`** :
   - reprend l'identifiant reçu dans `X-Request-Id` (posé par un répartiteur de charge) **seulement** s'il fait 1 à 64 caractères parmi lettres ASCII, chiffres, `-`, `_` et `.` ; sinon, il en crée un : 16 octets de `crypto/rand` en hexadécimal ;
   - renvoie l'identifiant au client dans `X-Request-Id`, sur toutes les réponses, erreurs comprises ;
   - le place dans le contexte de la requête que reçoit le handler. Aujourd'hui, le contexte créé est jeté.
3. **`Handler`**, un `slog.Handler` qui enveloppe un autre handler, doit ajouter l'attribut `request_id` à chaque ligne écrite avec un contexte qui porte un identifiant (`log.InfoContext(ctx, ...)`). Ses méthodes `WithAttrs` et `WithGroup` doivent renvoyer un handler qui l'ajoute encore.
