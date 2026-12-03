# Un client HTTP qui ne bloque jamais Relay

Le planificateur de Relay interroge un service distant pour connaître l'avancement de chaque job : `GET {BaseURL}/jobs/{id}/status`, qui répond `{"id":"j1","state":"running","progress":0.5}`.

Le client de départ fonctionne… tant que tout va bien. En production, un jour, le service distant a cessé de répondre sans fermer ses connexions : le planificateur s'est figé pour toujours, parce que `http.DefaultClient` n'a **aucun délai**. Ce lab corrige ce client.

## Ce que tu dois faire, dans `client.go`

1. **`New`** crée **son propre** `*http.Client` avec `Timeout: timeout`. Ne touche jamais à `http.DefaultClient` : il est partagé par tout le programme.
2. **`JobStatus`** :
   - construit la requête avec `http.NewRequestWithContext(ctx, …)`, pour qu'une annulation de `ctx` arrête la requête ;
   - échappe l'identifiant avec `url.PathEscape` (un identifiant `a b/c` ne doit pas créer un segment de chemin de plus) ;
   - envoie les en-têtes `Accept: application/json` et `User-Agent: relay-client/1.0` ;
   - **ferme toujours** `res.Body`, quel que soit le statut ;
   - 404 → une erreur qui enveloppe `ErrNotFound` ;
   - tout autre statut que 200 → une erreur qui enveloppe un `*HTTPError` avec le code et **au plus 200 octets** du corps (`io.LimitReader`) ;
   - un JSON illisible → une erreur qui commence par `job <id>: decode: `.
   - Toutes les erreurs commencent par `job <id>: ` et enveloppent la cause avec `%w`.
3. **Journal** avec `c.Log` :
   - en cas d'échec réseau (dont le délai dépassé) : niveau `Warn`, message `http request failed`, attributs `url` et `error` ;
   - après chaque réponse : niveau `Debug`, message `http request`, attributs `method`, `url`, `status` (entier) et `duration` (`slog.Duration`).

Utilise `LogAttrs` : il évite les paires clé/valeur mal formées et les allocations inutiles.

## Comment c'est vérifié

Les tests lancent un vrai serveur `httptest`, remplacent le `Transport` de ton client par un espion qui compte les corps ouverts et fermés, et lisent ton journal JSON. Un serveur qui ne répond jamais doit te rendre la main en moins d'une seconde avec un délai de 100 ms.
