# Écrire une réponse JSON et mesurer ce qui part vraiment

Comptoir, l'API de commandes que tu construis, a deux aides HTTP dans `web.go`. Elles ont l'air justes. Elles mentent toutes les deux.

## 1. `WriteJSON(w, status, v) error`

Le client reçoit `text/plain` au lieu de `application/json`, et un objet impossible à encoder part avec un statut 200 et un corps vide. Corrige :

- les en-têtes `Content-Type: application/json` et `X-Content-Type-Options: nosniff` doivent arriver au client ;
- le statut demandé doit partir ;
- le corps est le JSON suivi d'un saut de ligne (comme `json.Encoder`) ;
- si `v` ne s'encode pas (par exemple `math.Inf(1)`), rien ne doit être parti : réponds 500 avec `http.Error` et renvoie l'erreur d'encodage.

## 2. `Measure(next, record) http.Handler`

`Measure` doit appeler `record(status, bytes)` **une fois**, après le handler, avec le statut **réellement envoyé** au client et le nombre d'octets du corps. Aujourd'hui, il rate le 200 implicite, compte zéro octet, et croit le second `WriteHeader` (que le serveur ignore).

Contrainte : un handler enveloppé doit encore pouvoir appeler `http.NewResponseController(w).Flush()`. Le contrôleur cherche une méthode `Unwrap() http.ResponseWriter` sur ton enveloppe.

Les tests lancent un vrai serveur (`httptest.NewServer`) : ce que tu vois est ce que le client reçoit.
