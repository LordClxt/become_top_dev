## Contexte

Relay lit son niveau de log dans une variable d'environnement (`RELAY_LOG_LEVEL=warn`) et l'applique à chaque message. Le premier jet a deux défauts : une configuration vide donne le niveau `debug` (la valeur zéro), ce qui inonde les logs de production, et un niveau mal orthographié (`warning`) passe sans erreur. Les permissions des clés d'API ont le même problème : impossible de savoir, en lisant un log, ce qu'une clé a le droit de faire.

## Ta mission

Dans `level.go` :

**Level**
- Déclare les constantes `LevelUnknown`, `LevelDebug`, `LevelInfo`, `LevelWarn`, `LevelError`, dans cet ordre, avec iota : la valeur zéro doit être `LevelUnknown`.
- `String()` renvoie `"debug"`, `"info"`, `"warn"`, `"error"`, `"unknown"` pour `LevelUnknown`, et `"Level(42)"` pour une valeur hors liste.
- `ParseLevel(s)` accepte les quatre noms, sans tenir compte de la casse ni des espaces autour. Tout autre texte, y compris `"unknown"` et la chaîne vide, renvoie `LevelUnknown` et une erreur dont le message contient le texte reçu entre guillemets (`%q`).
- `l.Enabled(min)` dit si un message de niveau `l` doit être écrit quand le seuil est `min`. Un niveau ou un seuil `LevelUnknown` n'écrit rien.

**Perm**
- `PermRead`, `PermWrite`, `PermAdmin` valent 1, 2 et 4 : écris-les avec `1 << iota`.
- `p.Has(q)` dit si `p` contient **toutes** les permissions de `q`.
- `String()` liste les permissions présentes dans l'ordre read, write, admin, séparées par `|` (`"read|admin"`), ou `"none"` s'il n'y en a aucune.

Ne modifie que `level.go`.
