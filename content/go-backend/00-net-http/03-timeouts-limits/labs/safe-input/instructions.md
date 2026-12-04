# Un serveur qui résiste aux clients lents et aux corps géants

Comptoir part en production. Deux aides de `input.go` sont encore naïves.

## 1. `NewServer(addr, h)`

Il renvoie un `http.Server` sans aucun délai : un client qui envoie ses en-têtes octet par octet garde une goroutine et une connexion pour toujours. Donne-lui :

- un `ReadHeaderTimeout` de 10 secondes au plus ;
- un `WriteTimeout` de 2 minutes au plus ;
- un `IdleTimeout` de 5 minutes au plus ;
- un `MaxHeaderBytes` de 64 Kio au plus (le défaut est 1 Mio).

Un `ReadTimeout` est permis, pas exigé.

## 2. `DecodeJSON(w, r, dst, max)`

Il doit lire un corps JSON dans `dst` en refusant tout ce qui n'est pas exactement une valeur JSON attendue, et renvoyer un `*RequestError` avec le bon statut et un message sûr à montrer au client :

| Cas | Statut | Message |
|---|---|---|
| `Content-Type` absent ou autre que `application/json` (paramètres comme `charset` acceptés) | 415 | `Content-Type must be application/json` |
| corps plus grand que `max` octets, même après une valeur valide | 413 | `body exceeds <max> bytes` |
| corps vide | 400 | `empty body` |
| erreur de syntaxe | 400 | `malformed JSON at byte <offset>` (le `Offset` de `*json.SyntaxError`) |
| JSON tronqué | 400 | `malformed JSON` |
| champ du mauvais type | 400 | `field "<nom>" has the wrong type` |
| champ inconnu | 400 | `unknown field "<nom>"` |
| plusieurs valeurs à la suite | 400 | `body must contain a single JSON value` |

Le message d'erreur brut de `encoding/json` ne doit jamais partir chez le client : il révèle les noms de tes types Go.
