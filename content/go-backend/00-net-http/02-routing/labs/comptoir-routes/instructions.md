# Réécrire le routeur de Comptoir avec les motifs de Go 1.22

Le routeur de Comptoir date d'avant Go 1.22 : un préfixe `/orders/`, un `strings.Split`, et des `if r.Method == …`. Le résultat :

- `PUT /orders` liste les commandes au lieu de répondre 405 ;
- `PATCH /orders/7` affiche la commande ;
- `GET /orders/7/` (barre finale) affiche aussi la commande ;
- `POST /orders/7/lines/2` et `POST /docs/…` sont acceptés ;
- `DELETE /orders/latest` exécute `latest` au lieu d'annuler la commande dont l'identifiant est `latest`.

## 1. `Routes()`

Réécris `Routes` avec un motif par route, sans aucun découpage de chemin à la main. Les handlers de `handlers.go` lisent leurs paramètres avec `r.PathValue`.

| Requête | Handler |
|---|---|
| `GET /` (exactement) | `home` |
| `GET /orders` | `list` |
| `POST /orders` | `create` |
| `GET /orders/latest` | `latest` |
| `GET /orders/{id}` | `show` |
| `DELETE /orders/{id}` | `cancel` |
| `GET /orders/{id}/lines/{n}` | `line` |
| `GET /docs/` suivi de n'importe quel chemin | `docs`, avec la valeur `path` |

Tout le reste doit recevoir le 404 ou le 405 (avec l'en-tête `Allow`) du `ServeMux`, sans que tu les écrives.

## 2. `Count(next, hits)`

`Count` compte aujourd'hui une étiquette par **chemin** : `GET /orders/1`, `GET /orders/2`… Avec un million de commandes, cela fait un million de séries dans ton outil de métriques. Compte plutôt par **motif de route** (`GET /orders/{id}`), et range les requêtes sans route sous `"unmatched"`.

Indice : le motif choisi est disponible dans un champ de `*http.Request` depuis Go 1.23, mais seulement à partir d'un certain moment.
