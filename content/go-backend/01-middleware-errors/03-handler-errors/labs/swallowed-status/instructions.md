# Débogage : le statut avalé et le flux qui ne coule pas

Depuis qu'un collègue a ajouté le middleware de métriques (`metrics.go`), l'équipe du front signale :

- `DELETE /orders/7` répond **200** au lieu de 204, et l'application mobile, qui teste `204`, affiche une erreur après chaque suppression réussie ;
- le flux d'événements `GET /orders/events` envoie un premier événement, puis « streaming unsupported » ;
- une commande inconnue répond **500**, alors que le code prévoit un 404 ;
- le tableau de bord des métriques montre des réponses de statut **0**, et beaucoup trop de 500.

Le journal du serveur contient `http: superfluous response.WriteHeader call from comptoir/app.(*statusWriter).Write`.

`store.go` n'est pas à modifier. Trouve les causes dans `metrics.go` et `handlers.go`, et corrige-les. Les tests lancent un vrai serveur et vérifient les réponses reçues et les compteurs (clés « motif statut »).
