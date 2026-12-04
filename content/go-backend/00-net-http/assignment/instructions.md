# Comptoir prêt pour la production

Ce devoir réunit les quatre leçons du module dans `app.go`. `store.go` fournit le stockage des commandes ; ne le modifie pas. Les tests lancent de vrais serveurs, avec `-race`.

## 1. Les routes (`New` et `ServeHTTP`)

| Route | Réponse |
|---|---|
| `GET /up` | `200 ok` : le processus vit (sonde de vie) |
| `GET /readyz` | `200 ready`, ou `503` pendant la vidange (sonde de disponibilité) |
| `POST /orders` | crée la commande : `201`, `Location: /orders/<id>`, `Content-Type: application/json`, la commande en JSON suivie d'un saut de ligne |
| `GET /orders/{id}` | la commande en JSON, ou `404` (identifiant inconnu ou non numérique) |

Le corps de `POST /orders` est un objet `{"item": "...", "qty": N}` :

- `Content-Type` autre que `application/json` : `415` ;
- plus de 4 Kio : `413` ;
- JSON invalide, champ inconnu ou plusieurs valeurs : `400` ;
- `item` vide ou `qty` inférieur ou égal à zéro : `422`.

Aucun message brut de `encoding/json` ne doit partir chez le client. Les `404` et `405` des routes inconnues viennent du `ServeMux`.

## 2. Le journal d'accès

Chaque requête produit **une** ligne `slog` de message `request`, après la réponse, avec les attributs `method`, `route` (le motif de la route, ou `unmatched`), `status` (le statut réellement envoyé), `bytes` (la taille du corps) et `duration`.

## 3. `Serve(ctx, ln, drain, grace)`

Sers l'application sur `ln` avec un `http.Server` qui a des délais et une limite d'en-têtes. À l'annulation de `ctx` :

1. **vidange** : `/readyz` répond `503` pendant `drain`, le temps que le répartiteur de charge retire l'instance, et toutes les autres routes continuent de servir ;
2. **arrêt gracieux** : `Shutdown`, avec `grace` pour finir les requêtes en cours ; un arrêt propre renvoie `nil` ;
3. **arrêt forcé** : au-delà de `grace`, annule les contextes des requêtes, ferme les connexions et renvoie une erreur qui enveloppe `context.DeadlineExceeded`.

Si `Serve` échoue tout seul, renvoie son erreur.
