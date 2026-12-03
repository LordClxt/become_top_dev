## Hint 1
Une struct avec un champ `m map[T]struct{}`. Pour que la valeur zéro marche, `Add` crée la map si elle est nil ; `Has`, `Len`, `Remove` et les lectures fonctionnent déjà sur une map nil (lire une map nil renvoie la valeur zéro, `delete` sur une map nil ne fait rien).

## Hint 2
Les méthodes ont un récepteur pointeur (`Add` modifie l'ensemble) : garde-les toutes en pointeur par cohérence. `Union` : un nouvel ensemble, on ajoute les éléments des deux. `Intersect` : on parcourt le plus petit des deux et on garde ce que l'autre contient. `Equal` : même taille, et chaque élément de l'un est dans l'autre.

## Hint 3
`func Sorted[T cmp.Ordered](s *Set[T]) []T` : `slices.Sort(s.Values())`. `func SortedFunc[T comparable](s *Set[T], cmp func(a, b T) int) []T` : `slices.SortFunc(values, cmp)`. Les deux fonctions sont dans le même package que `Set`, elles peuvent donc lire le champ non exporté `m`, mais `Values()` suffit.
