## Le ticket

> **#402. Le tableau de bord des latences ment, puis plante.** Depuis qu'on a « généricisé » les utilitaires de statistiques, la latence minimale affichée vaut toujours 0 ms, sur toutes les routes. Pire : après avoir ouvert la vue « requêtes lentes » ou le résumé d'une route, la liste complète des requêtes affiche des doublons et des requêtes disparues. Et le tableau de bord s'arrête net quand on clique sur le détail d'une route. Tout compile, et le code a été relu.

Le comportement attendu :

| Appel | Résultat attendu |
|---|---|
| `Min(xs)` | la plus petite valeur de `xs`, `false` si `xs` est vide |
| `Filter(xs, keep)` | un nouveau slice ; `xs` n'est **jamais** modifié |
| `d.Summarize(route)` | `Count`, `Min`, `Max` des requêtes de la route (`""` = toutes) |
| `d.Slow(limit)` | les requêtes plus lentes que `limit`, dans l'ordre |
| `d.Cached(route)` | le résumé de la route, calculé une seule fois par route ; `d.Misses()` compte les calculs |

## Ta mission

Le code est réparti entre `stats.go`, `filter.go`, `cache.go` et `dashboard.go`. Trouve **toutes** les causes racines et corrige-les là où elles sont, sans changer les signatures exportées de `Min`, `Max`, `Filter`, `Map`, `NewCache`, `GetOrCompute`, `NewDashboard`, `Summarize`, `Cached`, `Slow`, `Requests` et `Misses`.

Avant de corriger, note pour toi-même, cause par cause :

1. pourquoi le code compile ;
2. quel est le plus petit exemple qui reproduit le bug.

Pour la troisième cause, cherche la correction qui fait que le compilateur **refuse** le code fautif, plutôt qu'une correction qui l'évite seulement à l'exécution.

Lance `go test ./...` pour vérifier.
