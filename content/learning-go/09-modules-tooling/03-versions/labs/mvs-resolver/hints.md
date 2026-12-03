## Hint 1
Découpe une version en deux temps : `strings.CutPrefix(v, "v")`, puis `strings.Cut(reste, "-")` pour séparer le cœur de la pré-version. Le cœur doit donner exactement trois morceaux avec `strings.Split(coeur, ".")`. Garde le résultat dans une petite structure non exportée : `Compare` et `CheckPath` en auront besoin.

## Hint 2
Pour `Compare`, traite les cas dans cet ordre : validité, puis les trois nombres, puis « l'une a une pré-version et pas l'autre », puis les identifiants un par un, puis la longueur. `v1.0.0-alpha < v1.0.0-alpha.1 < v1.0.0-alpha.beta < v1.0.0-beta.2 < v1.0.0-beta.11 < v1.0.0`.

## Hint 3
`BuildList` est un parcours en largeur :
```go
selected := map[string]string{} // chemin -> plus haute version vue
seen := map[Module]bool{root: true}
queue := []Module{root}
```
Pour chaque module retiré de la file, lis `g[m]` (absent : `ErrMissing`), et pour chaque exigence non exclue, mets `selected` à jour avec `Compare`, puis ajoute-la à la file si tu ne l'as jamais vue. Trie avec `slices.SortFunc` et `cmp.Compare` sur le chemin.
