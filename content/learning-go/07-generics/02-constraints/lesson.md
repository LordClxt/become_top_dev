---
id: go-ch07-l02
title: "Fonctions génériques et contraintes"
source: { chapter: 8, pages: "211-218" }
duration_min: 50
concepts:
  - id: go-generic-functions
    label: "Une fonction générique abstrait un algorithme (Map, Filter, Reduce) une fois pour tous les types ; plusieurs paramètres de type se séparent par des virgules"
  - id: go-interface-constraint
    label: "Toute interface peut servir de contrainte : [T fmt.Stringer] exige la méthode ; une interface peut elle-même avoir un paramètre de type (Differ[T]) pour parler du même type T"
  - id: go-type-sets
    label: "Une contrainte décrit un ensemble de types ; les termes de type (int | float64) listent des types exacts, ~int accepte tout type dont le type sous-jacent est int ; les opérateurs permis sont ceux valables pour tous les types de l'ensemble"
  - id: go-cmp-ordered
    label: "cmp.Ordered regroupe les types ordonnés (nombres et chaînes, avec ~) ; cmp.Compare renvoie -1, 0 ou 1 et cmp.Less un booléen"
  - id: go-type-inference
    label: "Le compilateur déduit les types des arguments ; un paramètre de type utilisé seulement en retour, ou une fonction générique passée comme valeur, s'écrit explicitement : Convert[int, int64](x)"
  - id: go-constraint-only-interface
    label: "Une interface qui contient des termes de type ne sert que de contrainte (pas de variable de ce type) ; les constantes et opérateurs utilisables dépendent de tous les types de l'ensemble"
glossary:
  - term: "terme de type"
    definition: "Un type écrit dans une interface de contrainte, seul ou séparé par | : int | float64. ~int est un terme qui vise tous les types dont le type sous-jacent est int."
  - term: "ensemble de types (type set)"
    definition: "L'ensemble des types qui satisfont une contrainte. any : tous ; ~int | ~int64 : int, int64 et tous les types déclarés à partir d'eux."
  - term: "inférence de type"
    definition: "Le compilateur déduit les paramètres de type à partir des arguments de l'appel, pour qu'on n'ait pas à les écrire."
visuals: [go-ch07-type-sets]
labs: [go-ch07-l02-lab-stats]
xp: 50
checkpoints:
  - id: c1
    type: code-output
    prompt: "Map, Filter et Reduce génériques, enchaînés. Qu'affiche le programme ?"
    code: |
      package main

      import "fmt"

      func Map[T1, T2 any](s []T1, f func(T1) T2) []T2 {
      	r := make([]T2, len(s))
      	for i, v := range s {
      		r[i] = f(v)
      	}
      	return r
      }

      func Filter[T any](s []T, keep func(T) bool) []T {
      	var r []T
      	for _, v := range s {
      		if keep(v) {
      			r = append(r, v)
      		}
      	}
      	return r
      }

      func Reduce[T1, T2 any](s []T1, init T2, f func(T2, T1) T2) T2 {
      	r := init
      	for _, v := range s {
      		r = f(r, v)
      	}
      	return r
      }

      func main() {
      	words := []string{"One", "Potato", "Two", "Potato"}
      	kept := Filter(words, func(s string) bool { return s != "Potato" })
      	lengths := Map(kept, func(s string) int { return len(s) })
      	sum := Reduce(lengths, 0, func(acc, n int) int { return acc + n })
      	fmt.Println(kept, lengths, sum)
      }
    answer: "[One Two] [3 3] 6"
    explanation: "Filter garde One et Two ; Map transforme les []string en []int (T1 = string, T2 = int, déduits de la fonction passée) ; Reduce additionne à partir de 0."
    concept: go-generic-functions
  - id: c2
    type: code-output
    prompt: "La même fonction générique, avec trois types. Qu'affiche le programme ?"
    code: |
      package main

      import "fmt"

      type Number interface{ ~int | ~float64 }

      func Half[T Number](x T) T { return x / 2 }

      type Celsius float64

      func main() {
      	fmt.Println(Half(7), Half(7.0), Half(Celsius(9)))
      }
    answer: "3 3.5 4.5"
    explanation: "Le / s'applique avec le type réel : division entière pour un int (7 / 2 = 3), division flottante pour un float64. Celsius a float64 comme type sous-jacent : ~float64 l'accepte, et le résultat est un Celsius."
    concept: go-type-sets
  - id: c3
    type: single
    prompt: "`type Integer interface{ int | int64 }`, `func Sum[T Integer](xs ...T) T`, et `type Millis int`. Que donne `Sum(Millis(10), Millis(20))` ?"
    choices:
      - "30"
      - "Erreur : Millis does not satisfy Integer (possibly missing ~ for int in Integer)"
      - "Une panique à l'exécution"
      - "60"
    answer: 1
    explanation: "Sans ~, un terme de type n'accepte que le type exact : int, pas un type déclaré à partir de int. Avec ~int | ~int64, Millis est accepté et Sum renvoie un Millis."
    concept: go-type-sets
  - id: c4
    type: single
    prompt: "`func Convert[T1, T2 Integer](in T1) T2 { return T2(in) }`. Comment appeler Convert pour transformer un int en int64 ?"
    choices:
      - "Convert(x)"
      - "Convert[int64](x)"
      - "Convert[int, int64](x), car T2 n'apparaît que dans le type de retour : rien ne permet de le déduire"
      - "int64(Convert(x))"
    answer: 2
    explanation: "L'inférence part des arguments. T1 se déduit de x, pas T2 : « cannot infer T2 ». Les paramètres de type explicites se donnent dans l'ordre de la déclaration, donc il faut écrire les deux."
    concept: go-type-inference
---

## Pourquoi c'est important

Le tableau de bord de Relay calcule des statistiques sur des latences (`time.Duration`), des tailles de file (`int`), des taux d'erreur (`float64`) et des températures de machines (`Celsius`). Il existe donc `MaxDuration`, `MaxInt`, `MaxFloat`… et le jour où on corrige un bug dans l'une (le cas de la slice vide), on oublie les trois autres. L'alternative, tout convertir en `float64` comme le fait `math.Max`, perd de la précision sur les grands `int64` et oblige à reconvertir partout.

Une seule fonction `Max` suffit, à condition de pouvoir dire au compilateur « n'importe quel type qui supporte `<` ». C'est le rôle des **contraintes**.

## Des fonctions génériques

Une fonction générique déclare ses paramètres de type après son nom. Elle peut en avoir plusieurs, séparés par des virgules : `Map[T1, T2 any]` transforme une slice de `T1` en slice de `T2`. Ces trois fonctions, données dans la proposition officielle des generics, sont le « bonjour le monde » des generics :

::checkpoint{id="c1"}

Avant les generics, il fallait les réécrire pour chaque type de slice. Depuis Go 1.21, le package `slices` fournit les plus utiles (`slices.Index`, `slices.Contains`, `slices.SortFunc`, `slices.Max`…) : préfère-les à tes propres versions.

## Une interface comme contrainte

Toute interface peut servir de contrainte. Avec `[T fmt.Stringer]`, seuls les types qui ont une méthode `String() string` sont acceptés, et le code peut appeler `v.String()` :

```go
type Pair[T fmt.Stringer] struct {
	Val1, Val2 T // deux valeurs du MÊME type
}
```

Ce qu'apporte le paramètre de type par rapport à une simple interface : `Val1` et `Val2` sont garanties **du même type concret**. Deux champs de type `fmt.Stringer` pourraient contenir un `Point2D` et un `time.Duration`.

Une interface peut elle-même avoir un paramètre de type, pour parler de « ce même type » dans ses méthodes :

```go
type Differ[T any] interface {
	fmt.Stringer
	Diff(T) float64
}

func FindCloser[T Differ[T]](p1, p2 Pair[T]) Pair[T] { … }
```

`[T Differ[T]]` se lit : « T doit avoir une méthode `Diff` qui prend un autre T ». Un `Point2D` qui a `Diff(Point2D) float64` convient.

## Les termes de type : autoriser des opérateurs

Les méthodes ne suffisent pas pour `<`, `+` ou `%` : aucune méthode ne les décrit. On liste donc des **types** dans l'interface, séparés par `|` :

```go
type Integer interface {
	int | int8 | int16 | int32 | int64 |
		uint | uint8 | uint16 | uint32 | uint64 | uintptr
}
```

L'idée clé : **une contrainte décrit un ensemble de types**, et le compilateur n'autorise sur `T` que ce qui marche pour **tous** les types de l'ensemble. `%` marche pour tous les entiers, donc `Integer` l'autorise. Le résultat dépend du type réel :

::checkpoint{id="c2"}

**Le tilde `~`.** Par défaut, un terme vise le type **exact**. `int` n'accepte pas `type Millis int`, et l'erreur le dit : « possibly missing ~ for int ». Écrire `~int` accepte **tout type dont le type sous-jacent est `int`** (module 6, leçon 2). Dans une contrainte numérique, mets presque toujours `~`, sinon tes propres types en sont exclus.

::checkpoint{id="c3"}

::visual{id="go-ch07-type-sets"}

**cmp.Ordered.** Le cas le plus courant, « tout ce qui se compare avec `<` », est fourni par le package `cmp` depuis Go 1.21 : `cmp.Ordered` contient les entiers, les flottants et les chaînes, tous avec `~`. Le même package offre `cmp.Compare(a, b)` (-1, 0 ou 1) et `cmp.Less(a, b)`. Attention aux opérateurs : `+` est permis sous `cmp.Ordered` (les chaînes se concatènent), mais pas `-` ni `%`, que les chaînes n'ont pas.

**Méthodes et termes ensemble.** Une contrainte peut exiger les deux : `interface{ ~int; String() string }` accepte un type déclaré à partir de `int` **et** doté de `String`. Le compilateur accepte même une contrainte impossible (`interface{ int; String() string }`, puisque `int` n'a pas de méthode), mais refuse toute instanciation : « int does not satisfy … (missing method String) ».

**Seulement des contraintes.** Une interface qui contient des termes de type ne peut pas servir de type ordinaire : `var x Integer` donne « cannot use type Integer outside a type constraint: interface contains type constraints ».

## Inférence de type, et ses limites

À l'appel, on n'écrit presque jamais les types : le compilateur les **déduit** des arguments (`Map(kept, func(s string) int {…})` donne `T1 = string`, `T2 = int`). Deux cas où il faut les écrire :

- un paramètre de type qui n'apparaît que dans le **retour** ;
- une fonction générique utilisée comme **valeur** sans contexte qui fixe son type : `f := Sum` donne « cannot use generic function Sum without instantiation » ; il faut `f := Sum[int]`.

::checkpoint{id="c4"}

**Les constantes aussi sont limitées par l'ensemble.** Avec `Integer`, qui contient `int8`, `in + 1_000` est refusé (« cannot convert 1_000 (untyped int constant 1000) to type T ») : 1 000 ne tient pas dans un `int8`. `in + 100` est accepté.

> **Sous le capot :** une contrainte n'existe qu'à la compilation. Le compilateur s'en sert pour deux choses : vérifier chaque instanciation (le type est-il dans l'ensemble ?) et vérifier le corps de la fonction (l'opération est-elle valable pour tout l'ensemble ?). C'est pour cela que l'erreur sur `1_000` apparaît dès la déclaration de la fonction, avant tout appel. À l'exécution, une fonction comme `Half` est compilée en une version par « forme » de type (leçon 4) : `Half[int]` et `Half[float64]` sont deux codes machine différents, l'un avec une division entière, l'autre avec une division flottante. Vérifié avec Go 1.27.

> **Si tu viens de Java/Groovy :** une contrainte d'interface comme `[T fmt.Stringer]` ressemble à une borne Java `<T extends Stringer>`, et `[T Differ[T]]` à la borne récursive `<T extends Comparable<T>>`. Les termes de type, eux, n'ont pas d'équivalent : Java ne permet pas d'écrire « `int` ou `double` », et ses generics ne marchent qu'avec des objets, d'où `Integer` et l'emballage. En Go, `Max[T cmp.Ordered]` compare directement des `int` avec `<`. Pas de jokers `? extends` non plus : l'inférence et les contraintes couvrent la plupart des besoins.

> **Dans Laravel Go :** la documentation des vues illustre la limite de l'inférence. On peut rendre une fonction des packages `str`, `number` ou `date` disponible dans les templates en l'ajoutant aux `ViewFuncs` de l'application, mais « une fonction générique a besoin de son type entre crochets » : `number.Cents[int64]` ([Templates](https://laravel.com/go/docs/templates)). Passée comme valeur, sans appel, la fonction ne fournit aucun argument dont déduire le type : il faut l'instancier. Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Oublier `~`** dans une contrainte numérique : tes types nommés (`Celsius`, `Millis`) sont refusés.
- **Supposer un opérateur** que tous les types de l'ensemble n'ont pas : `-` sous `cmp.Ordered`, `%` sous un ensemble qui contient `float64`.
- **Une constante trop grande** pour l'un des types de l'ensemble.
- **Utiliser une interface à termes de type comme type de variable** : réservée aux contraintes.
- **Réécrire `slices.Index` ou `slices.Max`** : la bibliothèque standard les fournit.

## À retenir

- Une fonction générique écrit un algorithme une fois pour tous les types.
- Toute interface peut être une contrainte ; une interface générique (`Differ[T]`) relie des valeurs du même type.
- Une contrainte décrit un ensemble de types ; les opérations permises sont celles de tous les types de l'ensemble.
- `~int` accepte les types déclarés à partir de `int` ; `cmp.Ordered` couvre les types ordonnés.
- Le compilateur déduit les types des arguments ; sinon, on les écrit entre crochets.

## Pour aller plus loin

- [Tour of Go : fonctions génériques](https://go.dev/tour/generics/1)
- [Le blog Go : An Introduction To Generics](https://go.dev/blog/intro-generics) (ensembles de types et `~`)
- [Le blog Go : Everything You Always Wanted to Know About Type Inference](https://go.dev/blog/type-inference)
- [La spécification : ensembles de types et interfaces générales](https://go.dev/ref/spec#General_interfaces)
- [La documentation du package cmp](https://pkg.go.dev/cmp) et [du package slices](https://pkg.go.dev/slices)

> **Source :** *Learning Go*, 2e éd., chapitre 8, pages 211 à 218.
