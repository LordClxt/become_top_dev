## Contexte

Relay compare sans cesse des groupes : les workers attendus et ceux qui répondent, les étiquettes d'un job et celles qu'un worker accepte, les machines de deux régions. Chaque fois, quelqu'un réécrit une boucle sur une `map[string]bool`. Tu écris un ensemble générique, une fois pour toutes.

## Ta mission

Dans `set.go`, `Set[T comparable]` :

| Élément | Rôle |
|---|---|
| `NewSet(items...)` | crée un ensemble avec ces éléments (doublons ignorés) |
| `Add(v)`, `Remove(v)` | ajoute, retire (retirer un absent ne fait rien) |
| `Has(v)`, `Len()` | présence, nombre d'éléments |
| `Union(o)`, `Intersect(o)`, `Difference(o)` | renvoient un **nouvel** ensemble, sans modifier les deux autres ; `Difference` garde ce qui est dans l'ensemble mais pas dans `o` |
| `Equal(o)` | mêmes éléments |
| `Values()` | les éléments, dans un ordre quelconque |

Une valeur zéro `var s Set[string]` doit être utilisable : `Has` et `Len` répondent, et `Add` fonctionne.

Puis deux **fonctions** (pas des méthodes : relis la leçon pour savoir pourquoi) :

- `Sorted(s)` renvoie les éléments triés, pour un ensemble d'éléments ordonnés ;
- `SortedFunc(s, cmp)` renvoie les éléments triés avec une fonction de comparaison, pour n'importe quel ensemble.

Ne modifie que `set.go`.
