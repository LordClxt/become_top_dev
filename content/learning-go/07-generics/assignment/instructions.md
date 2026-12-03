## Contexte

Le chapitre 8 de *Learning Go* se termine par trois exercices. Tu les fais ici, avec des tests, et avec une petite extension : la liste chaînée se parcourt avec `range`, grâce à un itérateur (leçon 5).

## Ta mission

Dans `generics.go` :

| Élément | Rôle |
|---|---|
| `Number` | une contrainte qui accepte tous les entiers et flottants, **y compris** les types définis à partir d'eux (`type Score int`, `time.Duration`) |
| `Double[T Number](v T) T` | renvoie `v * 2`, dans le type de `v` |
| `Printable` | une contrainte : le type a une méthode `String() string` **et** son type sous-jacent est `int` ou `float64` |
| `Celsius` (`float64`), `Priority` (`int`) | deux types qui satisfont `Printable` : `Celsius(21.5).String()` vaut `"21.5°C"`, `Priority(3).String()` vaut `"P3"` |
| `Describe[T Printable](v T) string` | renvoie `"21.5°C (21.5)"` ou `"P3 (3)"` : l'affichage, puis la valeur brute |
| `List[T comparable]` | une liste simplement chaînée : chaque nœud garde une valeur et un pointeur vers le suivant |
| `Add(v)` | ajoute à la fin, **en temps constant** |
| `Insert(v, pos)` | insère à la position `pos` ; `pos <= 0` insère en tête, `pos >= Len()` à la fin |
| `Index(v) int` | position de la première occurrence, `-1` si absente |
| `Len() int` | nombre d'éléments |
| `All() iter.Seq[T]` | parcourt les valeurs de la tête à la queue |

### Règles

- La valeur zéro d'une `List` est une liste vide utilisable : `var l List[string]; l.Add("go")`.
- `Double` ne doit accepter que des nombres : `Double("go")` ne doit pas compiler.
- Pour la valeur brute de `Describe`, pas d'assertion de type : la contrainte suffit pour convertir `v`.
- `All` respecte le `false` renvoyé par `yield`.

Lance `go test ./...` pour vérifier, et `go test -bench . ./...` pour voir que `Add` reste rapide sur 10 000 éléments.

### Pour réfléchir

1. Pourquoi `Double(uint8(200))` vaut-il 144 ?
2. Pourquoi `List` exige-t-elle `comparable` et pas seulement `any` ? Quelle méthode en a besoin ?
3. Pourquoi `float64(v)` compile-t-il dans `Describe`, alors qu'il ne compilerait pas avec `T fmt.Stringer` ?
