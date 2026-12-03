## Hint 1
Jalon 1 : `Push` ajoute à la fin du slice puis fait **remonter** l'élément : tant qu'il est plus prioritaire que son parent, on les échange. `Pop` garde `items[0]`, met le dernier élément à sa place, raccourcit le slice, puis fait **descendre** ce nouvel élément vers le plus prioritaire de ses deux enfants. Jalon 2 : `GroupBy` commence par `make(map[K][]T)`, et `Batch` copie chaque tranche avec `append([]T(nil), items[start:end]...)`.

## Hint 2
Jalon 3 : `Drain` est une boucle `for q.Len() > 0 { v, _ := q.Pop(); if !yield(v) { return } }` : on ne retire un élément qu'au moment où la boucle le demande. `Batches` accumule dans un slice `batch` ; quand il atteint `size`, il l'envoie avec `yield`, puis en crée un **nouveau** avec `make([]T, 0, size)` (réutiliser `batch[:0]` écraserait le lot déjà envoyé).

## Hint 3
Pièges des tests : `GroupBy` sur une liste vide doit renvoyer une map créée avec `make`, pas `nil`. Le dernier lot incomplet de `Batches` s'envoie **après** la boucle `range seq`, seulement s'il n'est pas vide, et seulement si la boucle n'a pas été interrompue (le `return` dans la boucle l'évite). Dans `Pop`, `q.items[last] = zero` évite de garder en mémoire un job déjà sorti.
