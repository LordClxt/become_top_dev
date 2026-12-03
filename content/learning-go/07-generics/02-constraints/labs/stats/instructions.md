## Contexte

Le tableau de bord de Relay a une fonction de statistique par type : `float64` partout, avec des conversions dans tous les sens, et des latences `time.Duration` arrondies au passage. Tu remplaces le tout par des fonctions génériques.

## Ta mission

Dans `stats.go` :

| Fonction | Rôle |
|---|---|
| `Number` | une contrainte qui accepte tous les entiers et flottants **et les types déclarés à partir d'eux** (`time.Duration`, `Celsius`) |
| `Sum(xs)` | la somme, du même type que les éléments ; `0` pour une slice vide |
| `Mean(xs)` | la moyenne en `float64`, et `false` pour une slice vide |
| `Max(xs)` | le plus grand élément et `true` ; valeur zéro et `false` si vide ; marche aussi pour des chaînes |
| `MinMax(xs)` | le plus petit, le plus grand, et `false` si vide |
| `Clamp(v, lo, hi)` | `v` ramené dans l'intervalle `[lo, hi]` |
| `SortedKeys(m)` | les clés d'une map, triées |
| `CountBy(xs, key)` | combien d'éléments par valeur de `key(x)` |

Choisis pour chaque paramètre de type la contrainte **la plus large** qui permet d'écrire la fonction : `CountBy` doit accepter n'importe quels éléments, et des clés de n'importe quel type utilisable dans une map.

Ne modifie que `stats.go`.
