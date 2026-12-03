## Contexte

Le planificateur de Relay garde les jobs différés **triés par heure d'exécution** : il doit trouver « le prochain job à lancer après 14 h 05 », lister « tous les jobs entre 14 h et 15 h », et en retirer à tout moment. Une `map` Go ne garde aucun ordre, et un slice trié coûte O(n) à chaque insertion. Il faut une **map triée**, générique, que la bibliothèque standard ne fournit pas.

Les clés sont de n'importe quel type ordonné (`cmp.Ordered` : entiers, flottants, chaînes), les valeurs de n'importe quel type. La valeur zéro d'une `OrderedMap` est une map vide et utilisable.

## Ta mission

Dans `omap.go` :

| Méthode | Rôle |
|---|---|
| `Put(k, v) bool` | associe `v` à `k` ; renvoie `true` si une valeur existante a été remplacée |
| `Get(k) (V, bool)` | la valeur de `k` |
| `Delete(k) bool` | retire `k` ; renvoie `true` s'il était présent |
| `Len() int` | le nombre de clés |
| `Height() int` | la hauteur de l'arbre : 0 si vide, 1 pour une seule clé |
| `All() iter.Seq2[K, V]` | les paires par clé croissante |
| `Backward() iter.Seq2[K, V]` | les paires par clé décroissante |
| `Range(lo, hi) iter.Seq2[K, V]` | les paires dont la clé est dans `[lo, hi)`, par clé croissante ; vide si `lo >= hi` |
| `Floor(k) (K, V, bool)` | la plus grande clé `<= k` |
| `Ceil(k) (K, V, bool)` | la plus petite clé `>= k` |

### Exigences

- `Put`, `Get`, `Delete`, `Floor` et `Ceil` en **O(log n)**, y compris quand les clés arrivent **déjà triées** (c'est le cas des heures d'exécution). Un test insère 100 000 clés croissantes et vérifie que la hauteur reste celle d'un arbre AVL ; il en supprime ensuite la moitié et vérifie à nouveau.
- `Range` ne visite pas les parties de l'arbre hors de l'intervalle.
- Tous les itérateurs respectent le `false` renvoyé par `yield`.
- Un test compare ta map à une `map` Go sur 20 000 opérations aléatoires.

Tu choisis la structure : arbre AVL, arbre rouge-noir, ou autre arbre équilibré dont la hauteur respecte la borne AVL (moins de 1,44 log₂(n + 2)).

Pas d'indice pour ce boss. Lance `go test ./...` pour vérifier.
