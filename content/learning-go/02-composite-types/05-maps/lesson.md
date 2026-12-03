---
id: go-ch02-l05
title: "Maps : associer une clé à une valeur"
source: { chapter: 3, pages: "80-85" }
duration_min: 20
concepts:
  - id: go-map-nil
    label: "Map nil : lecture possible, écriture interdite"
  - id: go-map-comma-ok
    label: "L'idiome comma ok"
  - id: go-map-as-set
    label: "Utiliser une map comme set"
  - id: go-map-keys
    label: "Les clés doivent être comparables"
glossary:
  - term: "map"
    definition: "Table de hachage intégrée au langage, de type map[Clé]Valeur."
  - term: "comma ok"
    definition: "Forme v, ok := m[k] qui indique si la clé existe vraiment."
  - term: "set"
    definition: "Ensemble sans doublons. Go n'en a pas : on utilise map[T]bool ou map[T]struct{}."
visuals: [go-ch02-map-buckets]
labs: [go-ch02-l05-lab-common-tags]
xp: 30
checkpoints:
- id: c1
  type: single
  prompt: '`var counts map[string]int` puis `counts["go"]++`. Que se passe-t-il ?'
  choices:
  - counts vaut map[go:1]
  - 'Une panic : assignment to entry in nil map'
  - Une erreur de compilation
  - 'Rien : l''écriture est ignorée'
  answer: 1
  explanation: Une map déclarée sans make (ni littéral) est nil. La lire fonctionne et renvoie la valeur zéro, mais y écrire panique. Il faut counts := map[string]int{} ou make(map[string]int).
  concept: go-map-nil
- id: c2
  type: code-output
  prompt: Une clé présente avec la valeur zéro, et une clé absente. Qu'affiche ce programme ?
  code: |
    m := map[string]int{"a": 0}
    v1, ok1 := m["a"]
    v2, ok2 := m["b"]
    fmt.Println(v1, ok1, v2, ok2)
  answer: 0 true 0 false
  explanation: 'Les deux lectures renvoient 0. Seul le second résultat, ok, distingue la clé présente (true) de la clé absente (false) : c''est l''idiome comma ok.'
  concept: go-map-comma-ok
- id: c3
  type: code-output
  prompt: Une map utilisée comme ensemble. Qu'affiche ce programme ?
  code: "seen := map[string]bool{}\nfor _, w := range []string{\"go\", \"java\", \"go\"} {\n\tseen[w] = true\n}\nfmt.Println(len(seen), seen[\"go\"], seen[\"rust\"])\n"
  answer: 2 true false
  explanation: 'Une clé n''existe qu''une fois : go n''est compté qu''une fois. Lire une clé absente renvoie false, la valeur zéro de bool : pratique pour un ensemble.'
  concept: go-map-as-set
---

## Pourquoi c'est important

Compter des occurrences, retrouver un utilisateur par son identifiant, éliminer des doublons : la map est l'outil pour tout ça. Elle a deux comportements surprenants qu'il faut connaître avant qu'ils ne provoquent un bug.

## Créer une map

```go
var nilMap map[string]int           // nil
ages := map[string]int{}            // vide, prête à l'emploi
ages = map[string]int{"Ana": 31, "Léo": 28}
big := make(map[string]int, 1000)   // taille prévue, mais len 0
```

## Surprise n°1 : la map nil

On peut **lire** une map nil : elle renvoie la valeur zéro. Mais **écrire** dedans provoque une panic :

```go
var m map[string]int
fmt.Println(m["x"]) // 0
m["x"] = 1          // panic: assignment to entry in nil map
```

Initialise toujours une map avant d'écrire : `map[K]V{}` ou `make(map[K]V)`.

::checkpoint{id="c1"}


## Surprise n°2 : une clé absente renvoie la valeur zéro

```go
wins := map[string]int{}
wins["Orcas"]++              // 0 + 1 : pratique pour compter
fmt.Println(wins["Lions"])   // 0, et pourtant la clé n'existe pas
```

C'est très pratique pour compter. Mais comment savoir si la clé existe vraiment ? Avec **comma ok** :

```go
v, ok := wins["Lions"]
if !ok {
    fmt.Println("pas d'équipe Lions")
}
```

Tu retrouveras cet idiome avec les channels et les assertions de type.

::checkpoint{id="c2"}


## Supprimer et vider

```go
delete(m, "Ana") // ne fait rien si la clé n'existe pas
clear(m)         // supprime toutes les clés : len devient 0
```

Attention : `clear` vide une map, alors que sur une slice il remet seulement les éléments à zéro.

## Les clés doivent être comparables

Une clé doit supporter `==` : nombres, strings, booleans, arrays, structs de champs comparables. **Pas de slice ni de map comme clé.**

## L'ordre de parcours est aléatoire

```go
for k, v := range m { … }
```

L'ordre change d'une exécution à l'autre, volontairement. Si tu as besoin d'un ordre, récupère les clés et trie-les :

```go
keys := slices.Sorted(maps.Keys(m)) // Go 1.23+
```

(`fmt.Println` affiche toujours une map triée par clé, pour faciliter le débogage.)

::visual{id="go-ch02-map-buckets"}

## Une map comme set

Go n'a pas de type set. On utilise une map dont seule la clé compte :

```go
seen := map[string]bool{}
for _, w := range words {
    seen[w] = true
}
if seen["go"] { … } // false si absent : valeur zéro
```

Variante : `map[string]struct{}`. Une `struct{}` vide occupe 0 octet, mais il faut alors utiliser comma ok pour tester la présence. Pour des sets de taille normale, `map[T]bool` est plus lisible.

::checkpoint{id="c3"}


## Comparer deux maps

`==` ne fonctionne pas entre maps. Utilise `maps.Equal(a, b)`.

## Map ou slice ?

- L'ordre compte, ou tu parcours tout dans l'ordre → **slice**.
- Tu cherches par une clé (nom, identifiant) → **map**.

> **Sous le capot :** depuis Go 1.24, une map est une **Swiss table** (`internal/runtime/maps`, inspirée de la bibliothèque Abseil de Google). Les cases sont rangées par **groupes de 8**, avec un mot de contrôle de 8 octets : un octet par case, qui contient 7 bits du hachage de la clé. Pour chercher une clé, le runtime compare ces 8 octets en une seule opération, et ne compare vraiment les clés que pour les cases dont les 7 bits correspondent. Une table grandit quand elle est remplie aux 7/8. Deux détails expliquent ce que tu as vu plus haut : chaque map reçoit sa propre **graine de hachage aléatoire** à sa création (`m.seed = uintptr(rand())` dans `map.go`), et chaque parcours `range` démarre à une position tirée au hasard (`it.entryOffset = rand()` dans `table.go`). D'où l'ordre qui change d'une exécution à l'autre : c'est voulu, pour que personne n'en dépende et pour résister aux attaques qui fabriquent des collisions. Enfin, une variable de type map ne contient qu'un pointeur (`unsafe.Sizeof` vaut 8) : la passer à une fonction ne copie pas les données.


> **Si tu viens de Java/Groovy.** La map remplace `HashMap` et la map littérale `[a: 1]` de Groovy, avec trois différences qui piègent. Lire une clé absente ne renvoie pas `null` mais la **valeur zéro** : d'où `v, ok := m[k]`. Une map déclarée sans `make` est `nil` : la lire marche, y écrire panique. Et l'ordre de parcours n'est **pas** l'ordre d'insertion : pas d'équivalent de `LinkedHashMap`, alors que les maps Groovy gardent l'ordre par défaut. Pour un ordre stable, il faut trier les clés avant de les parcourir.


## Pièges fréquents

- Écrire dans une map déclarée avec `var m map[K]V` sans l'initialiser.
- Confondre « clé absente » et « valeur zéro » sans utiliser comma ok.
- Supposer un ordre de parcours stable (tests qui passent « par hasard »).

## À retenir

- Lecture d'une map nil : OK. Écriture : panic.
- Une clé absente renvoie la valeur zéro ; comma ok fait la différence.
- L'ordre de `range` sur une map est aléatoire.
- Un set en Go : `map[T]bool`.

## Pour aller plus loin

- [Go maps in action](https://go.dev/blog/maps) : l'usage courant, sets et compteurs compris.
- [Faster Go maps with Swiss Tables](https://go.dev/blog/swisstable) : l'article de l'équipe Go sur la nouvelle implémentation.
