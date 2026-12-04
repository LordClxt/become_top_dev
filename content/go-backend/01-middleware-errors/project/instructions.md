# Atelier : des handlers qui renvoient une erreur, et la pile d'observation

Deuxième pièce d'**Atelier**, le mini-framework du parcours. `atelier.go` reprend le jalon du module 00 avec deux changements : les routes reçoivent des `HandlerFunc` qui renvoient une `error`, et l'application passe par deux points d'accroche que tu écris dans `web.go` :

- `endpoint(pattern, h, mws)` construit le handler d'une route ;
- `stack(h)` enveloppe les middlewares globaux et le routeur.

Ne modifie pas `atelier.go`. Les types publics de `web.go` sont déjà déclarés.

```go
app := atelier.New(cors)
app.SetLogger(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
app.Get("/orders/{id}", func(w http.ResponseWriter, r *http.Request) error {
	o, err := store.Get(r.Context(), r.PathValue("id"))
	if errors.Is(err, ErrNotFound) {
		return &atelier.Error{Status: 404, Msg: "order not found", Err: err}
	}
	if err != nil {
		return fmt.Errorf("show order: %w", err)
	}
	app.Logger().InfoContext(r.Context(), "order shown") // avec request_id
	return json.NewEncoder(w).Encode(o)
})
```

## Jalon 1 : des handlers qui renvoient une erreur

- Une erreur renvoyée devient une réponse **problem+json** : `type` `about:blank`, `title` (`http.StatusText`), `status`, `instance` (le chemin) et, pour un 4xx seulement, `detail`.
- Le statut vient de la chaîne d'erreurs : une erreur qui a `StatusCode() int` (comme `*atelier.Error`), un `*http.MaxBytesError` (413, `request body too large`), sinon 500. Le `detail` d'un `*Error` est son `Msg` ; pour une autre erreur à statut, son message.
- Un 5xx est journalisé en `ERROR`, message `request failed`, avec `method`, `path`, `status` et `error`.
- Si le handler a déjà écrit, journalise `error after response started` et n'écris rien.
- Les middlewares d'un groupe enveloppent l'adaptateur : ils voient le statut de l'erreur. `Flush` doit fonctionner dans un handler.
- `RenderErrors(f)` remplace l'écriture des problèmes. `f` reçoit le `Problem` déjà prêt, jamais l'erreur : un renderer maladroit ne peut rien faire fuir.

## Jalon 2 : identifiant de requête et journal par requête

- `stack` donne un identifiant à **chaque** requête, routée ou non : celui de `X-Request-Id` s'il fait 1 à 64 caractères parmi lettres, chiffres, `-`, `_` et `.`, sinon 16 octets de `crypto/rand` en hexadécimal. Il est renvoyé dans `X-Request-Id`, lisible avec `RequestID(r.Context())`, et figure dans le champ `request_id` des problèmes.
- `SetLogger(l)` garde un journal qui ajoute `request_id` à tout message écrit avec un contexte de requête (`InfoContext`, `ErrorContext`…), y compris pour un journal dérivé avec `With` ou `WithGroup`. `Logger()` le renvoie.

## Jalon 3 : paniques et journal d'accès

- Une panique dans un handler ou un middleware global est journalisée (`panic`, avec `stack`) ; avant toute écriture, la réponse est un problème 500, sans les en-têtes posés par le handler ; après, la connexion est coupée avec `http.ErrAbortHandler`. Un `panic(http.ErrAbortHandler)` passe sans journal.
- Chaque requête produit une ligne `request` après la réponse : `method`, `route`, `status`, `bytes`, `duration`, et `request_id`. Niveau `ERROR` pour un 5xx.
- `route` est le motif de la route **tel qu'il a été enregistré**, même si un middleware global a copié la requête avec `WithContext` (et `r.Pattern` est alors perdu pour la pile). Indice : `endpoint` connaît le motif, et la pile peut ranger un pointeur dans le contexte. `unmatched` pour un 404, un 405 ou une requête arrêtée avant le routeur.
- `/up` reste traité avant la pile : pas d'identifiant, pas de ligne d'accès.

Ce jalon est relu : la revue regarde l'ordre de la pile, la façon dont la route remonte jusqu'au journal, et ce qui reste privé.

> **Dans Laravel Go :** ces pièces existent toutes. Les handlers renvoient `web.Fail(err)` et l'erreur choisit son statut avec une méthode `StatusCode` ; chaque requête a un identifiant repris de `X-Request-Id` et ajouté comme `request_id` aux messages écrits avec son contexte ; le framework rattrape les paniques et écrit une ligne à la fin de chaque requête. Tu les reconnaîtras au module 10.
