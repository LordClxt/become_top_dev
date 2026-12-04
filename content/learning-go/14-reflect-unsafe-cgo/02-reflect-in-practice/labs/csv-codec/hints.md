## Hint 1
Écris une seule fonction `columns(st reflect.Type) []column` qui renvoie, pour chaque colonne, son nom et l'indice du champ. `Marshal` l'utilise pour l'en-tête et pour chaque ligne, `Unmarshal` pour trouver la position de chaque colonne dans l'en-tête (`map[string]int`). Une seule règle de nommage, utilisée des deux côtés : l'aller-retour ne peut pas diverger.

## Hint 2
Deux fonctions récursives, `format(fv reflect.Value) (string, error)` et `parse(fv reflect.Value, s string) error`, avec un `switch fv.Kind()`. Pour les entiers, `fv.Type().Bits()` donne la taille à passer à `ParseInt` ou `ParseUint`. Pour un pointeur : en écriture, `fv.IsNil()` puis `format(fv.Elem())` ; en lecture, `p := reflect.New(fv.Type().Elem())`, `parse(p.Elem(), s)`, puis `fv.Set(p)`.

## Hint 3
Pour remplacer le contenu : construis une nouvelle slice avec `reflect.MakeSlice(sv.Type(), 0, len(rows)-1)` et `reflect.Append`, puis un seul `sv.Set(out)` à la fin. Bonus : si une ligne est en erreur, la slice de l'appelant n'a pas été modifiée à moitié.
