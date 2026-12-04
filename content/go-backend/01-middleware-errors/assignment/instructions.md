# Comptoir : des handlers qui renvoient une erreur

Les handlers de Comptoir écrivent leurs erreurs chacun à sa façon : messages bruts de la base envoyés aux clients, `err == ErrNotFound` qui rate les erreurs enveloppées, 500 pour un stock insuffisant, et un journal d'accès qui ne voit pas les paniques. Réécris `app.go` en t'appuyant sur les quatre leçons du module.

`store.go` (le stockage, sans HTTP) et `obs.go` (les middlewares `RequestID`, `AccessLog` et `Recover`, et le `LogHandler` qui ajoute `request_id`) sont fournis ; ne les modifie pas.

## 1. Les routes

| Route | Succès |
|---|---|
| `GET /orders/{id}` | `200`, la commande en JSON |
| `POST /orders` | `201`, `Location: /orders/<id>`, la commande en JSON ; corps `{"sku": "...", "qty": N}` |
| `POST /orders/{id}/cancel` | `200`, la commande annulée en JSON |
| `GET /orders/{id}/invoice` | `200`, la facture en texte |
| `GET /orders.csv` | `200`, `text/csv; charset=utf-8`, l'en-tête `id,sku,qty,status` puis une ligne par commande, envoyée au fil de l'eau (`Flush` après chaque ligne) |

Le JSON est servi en `application/json`, suivi d'un saut de ligne.

## 2. Les erreurs

Les handlers ont la forme `func(w, r) error`. Un adaptateur unique répond en **problem+json** (RFC 9457) : `type` `about:blank`, `title`, `status`, `instance` (le chemin), `detail` pour un 4xx seulement, et une extension `request_id` (l'identifiant de la requête, le même que l'en-tête `X-Request-Id`). Aucun autre champ.

| Cas | Statut | `detail` |
|---|---|---|
| commande inconnue | 404 | `order 99 not found` |
| identifiant non numérique | 404 | `order "abc" not found` |
| stock insuffisant (`*StockError`) | 409 | `only 1 left of "tee"` |
| commande déjà annulée (`ErrCancelled`) | 409 | `order 1 is already cancelled` |
| JSON invalide, champ inconnu | 400 | `invalid JSON body` |
| `sku` vide / `qty` ≤ 0 | 422 | `sku is required` / `qty must be positive` |
| corps de plus de 1 Kio | 413 | `request body too large` |
| tout le reste | 500 | aucun |

Une erreur 5xx est journalisée en `ERROR` avec le message `request failed` et les attributs `method`, `path`, `status`, `error` (le message complet), **avec le contexte de la requête** pour que `request_id` y figure. Rien d'interne ne part chez le client.

Si le handler a déjà écrit quand il renvoie une erreur (l'export qui échoue au milieu), n'écris plus rien et journalise `error after response started` avec `error`.

## 3. La pile

`NewApp` assemble `RequestID`, `AccessLog` et `Recover` autour du routeur, dans l'ordre qui donne :

- une réponse problem+json 500 avec `request_id` pour une panique (la facture de la commande 2 panique) ;
- une ligne `panic` et une ligne d'accès avec `status` 500, la route et `request_id` ;
- une ligne d'accès avec `request_id` et la route pour chaque requête, `unmatched` pour une route inconnue.

`Recover` prend une fonction qui écrit la réponse 500 : donne-lui ton écriture de problème.

Le devoir est relu : la revue regarde où se trouve la traduction des erreurs du domaine, ce que voit le client, et l'ordre de la pile.
