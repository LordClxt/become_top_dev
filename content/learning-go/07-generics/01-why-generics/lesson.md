---
id: go-ch07-l01
title: "Pourquoi les generics : un premier type générique"
source: { chapter: 8, pages: "205-211" }
duration_min: 40
concepts:
  - id: go-generics-motivation
    label: "Sans generics, un conteneur réutilisable stocke des any : on perd la vérification du compilateur (assertions qui paniquent à l'exécution) et chaque valeur est emballée dans une interface"
  - id: go-type-parameter
    label: "Un paramètre de type se déclare entre crochets, avec une contrainte : [T any] ; on l'utilise ensuite comme un type ordinaire"
  - id: go-generic-type
    label: "Un type générique (type Stack[T any] struct) doit être instancié avec un type (Stack[int]) avant usage ; ses méthodes reprennent le paramètre dans le récepteur (s *Stack[T])"
  - id: go-generic-zero-value
    label: "Pour renvoyer « rien » d'un type T inconnu, on déclare var zero T : la valeur zéro de T, quelle qu'elle soit"
  - id: go-comparable
    label: "La contrainte any n'autorise ni == ni != ; la contrainte comparable les autorise, pour les types comparables (pas les slices, maps ni fonctions)"
glossary:
  - term: "paramètre de type"
    definition: "Nom (souvent T) déclaré entre crochets, qui représente un type choisi par l'appelant : comme un paramètre de fonction, mais pour un type."
  - term: "contrainte"
    definition: "Interface qui dit quels types peuvent remplacer un paramètre de type, et donc quelles opérations sont permises sur lui."
  - term: "instanciation"
    definition: "Le fait de remplacer les paramètres de type par des types réels : Stack[int] est une instanciation de Stack."
visuals: []
labs: [go-ch07-l01-lab-typed-stack]
xp: 40
checkpoints:
  - id: c1
    type: code-output
    prompt: "Une pile générique de strings, vidée une fois de trop. Qu'affiche le programme ?"
    code: |
      package main

      import "fmt"

      type Stack[T any] struct{ vals []T }

      func (s *Stack[T]) Push(v T) { s.vals = append(s.vals, v) }

      func (s *Stack[T]) Pop() (T, bool) {
      	if len(s.vals) == 0 {
      		var zero T
      		return zero, false
      	}
      	top := s.vals[len(s.vals)-1]
      	s.vals = s.vals[:len(s.vals)-1]
      	return top, true
      }

      func main() {
      	var s Stack[string]
      	s.Push("a")
      	s.Push("b")
      	v1, _ := s.Pop()
      	v2, _ := s.Pop()
      	v3, ok := s.Pop()
      	fmt.Printf("%s %s %q %v\n", v1, v2, v3, ok)
      }
    answer: "b a \"\" false"
    explanation: "Une pile rend le dernier élément ajouté en premier : b puis a. Le troisième Pop trouve la pile vide et renvoie var zero T, ici la chaîne vide, avec false."
    concept: go-generic-zero-value
  - id: c2
    type: single
    prompt: "Tu ajoutes à `Stack[T any]` une méthode `Contains(v T) bool` qui compare chaque élément avec `==`. Que se passe-t-il ?"
    choices:
      - "Ça compile : tous les types Go sont comparables"
      - "Erreur de compilation : invalid operation: v == val (incomparable types in type set) ; il faut la contrainte comparable"
      - "Ça compile, mais panique si T est une slice"
      - "Ça compile seulement si T est un pointeur"
    answer: 1
    explanation: "any accepte tous les types, y compris les slices et les maps, qu'on ne peut pas comparer avec ==. Le compilateur refuse donc == sur un T any. Avec [T comparable], l'opération est permise et Stack[[]int] devient impossible."
    concept: go-comparable
  - id: c3
    type: code-output
    prompt: "Une fonction générique de recherche, appelée avec trois types différents. Qu'affiche le programme ?"
    code: |
      package main

      import "fmt"

      func Index[T comparable](s []T, v T) int {
      	for i, x := range s {
      		if x == v {
      			return i
      		}
      	}
      	return -1
      }

      type Point struct{ X, Y int }

      func main() {
      	fmt.Println(
      		Index([]string{"a", "b"}, "b"),
      		Index([]Point{{1, 2}, {3, 4}}, Point{3, 4}),
      		Index([]float64{1.5}, 2),
      	)
      }
    answer: "1 1 -1"
    explanation: "Le compilateur déduit T de l'argument slice : string, Point, puis float64 (la constante 2 devient un float64). Une struct dont tous les champs sont comparables est comparable."
    concept: go-type-parameter
---

## Pourquoi c'est important

Relay garde une pile des changements de configuration, pour pouvoir les annuler un par un. Elle a été écrite avant les generics, avec des `any` :

```go
type Stack struct{ vals []any }

func (s *Stack) Pop() any { … }

change := undo.Pop().(ConfigChange) // assertion de type
```

Un jour, un nouveau code pousse par erreur un `string` (le nom du paramètre au lieu du changement complet) dans cette pile. Tout compile. Trois semaines plus tard, à 3 heures du matin, quelqu'un lance une annulation : `panic: interface conversion: interface {} is string, not main.ConfigChange`.

Le compilateur aurait pu détecter ce bug, s'il avait su que la pile ne contient **que** des `ConfigChange`. C'est exactement ce que permettent les **generics** : écrire la pile une seule fois, pour n'importe quel type, en laissant le compilateur vérifier que chaque pile ne reçoit que le type prévu.

## Le problème des conteneurs de any

Avant Go 1.18, il y avait deux façons d'écrire une structure de données réutilisable, et aucune n'était bonne :

- **une version par type** (`IntStack`, `StringStack`, `ChangeStack`…) : du code dupliqué, corrigé trois fois quand il y a un bug ;
- **une version avec `any`** : un seul code, mais le compilateur ne vérifie plus rien. On récupère des `any`, qu'il faut convertir avec une assertion de type (module 6) qui panique si on s'est trompé.

La version `any` a un autre coût : chaque valeur rangée dans un `any` est emballée dans une interface de 16 octets, souvent copiée sur le tas. La bibliothèque standard a vécu avec ces compromis : `math.Max` ne prend que des `float64`, et `sort.Slice` utilise la réflexion.

## Un type générique

Avec les generics, on déclare la pile avec un **paramètre de type**, entre crochets :

```go
type Stack[T any] struct {
	vals []T
}

func (s *Stack[T]) Push(val T) {
	s.vals = append(s.vals, val)
}
```

Lis `[T any]` comme « pour n'importe quel type T ». `T` est le nom du paramètre (une majuscule, par convention), `any` est sa **contrainte** : l'interface qui dit quels types sont acceptés. Dans le corps, `T` s'utilise comme un type ordinaire. Les méthodes rappellent le paramètre dans leur récepteur : `(s *Stack[T])`.

Pour utiliser la pile, on l'**instancie** en donnant le type réel :

```go
var undo Stack[ConfigChange]
undo.Push(change)
undo.Push("timeout") // erreur de compilation :
// cannot use "timeout" (untyped string constant) as ConfigChange value in argument to undo.Push
```

Le bug du scénario devient une erreur de compilation. Et `Stack` seul, sans type, ne veut rien dire : `var s Stack` donne « cannot use generic type Stack[T any] without instantiation ».

## Renvoyer « rien » : var zero T

`Pop` doit renvoyer quelque chose quand la pile est vide. Mais quoi ? `nil` n'est pas une valeur valide pour un `int`, `0` ne l'est pas pour une `string`. La solution : déclarer une variable de type `T` sans l'initialiser. Elle vaut la **valeur zéro** de `T`, quel qu'il soit (module 1).

```go
func (s *Stack[T]) Pop() (T, bool) {
	if len(s.vals) == 0 {
		var zero T
		return zero, false
	}
	top := s.vals[len(s.vals)-1]
	s.vals = s.vals[:len(s.vals)-1]
	return top, true
}
```

Le booléen dit si la valeur est réelle : c'est l'idiome « virgule ok » que tu connais déjà pour les maps.

::checkpoint{id="c1"}

## any ne permet rien : comparable

`any` accepte tous les types, donc le compilateur n'autorise sur un `T any` que ce qui marche pour **tous** les types : le stocker, le copier, le renvoyer. Pas l'addition, pas la comparaison. Une méthode `Contains` qui ferait `v == val` est refusée, car `T` pourrait être une slice ou une map, qu'on ne peut pas comparer.

::checkpoint{id="c2"}

Pour comparer avec `==` et `!=`, il faut la contrainte prédéclarée **`comparable`** : les types numériques, les strings, les booléens, les pointeurs, les channels, les interfaces, et les structs ou tableaux composés de ces types. C'est aussi la contrainte des clés de map.

## Des fonctions génériques

Une fonction peut aussi avoir des paramètres de type, placés entre son nom et ses paramètres ordinaires :

```go
func Index[T comparable](s []T, v T) int { … }
```

À l'appel, on n'écrit en général pas le type : le compilateur le **déduit** des arguments (c'est l'inférence de type, détaillée en leçon 2).

::checkpoint{id="c3"}

> **Sous le capot :** contrairement à Java, Go ne remplace pas `T` par une interface à l'exécution : une `Stack[int]` contient une vraie `[]int`, avec des éléments de 8 octets, sans emballage. Mesuré avec Go 1.27 : empiler 1 000 entiers (de 1000 à 1999) dans une pile de `any` coûte 1 011 allocations (une par valeur emballée, plus l'agrandissement de la slice), contre 12 pour `Stack[int]` (seulement l'agrandissement). Chaque élément d'une `[]any` occupe 16 octets, contre 8 pour un `int`. La leçon 4 montre comment le compilateur génère le code d'une fonction générique, en le partageant entre types de même forme.

> **Si tu viens de Java/Groovy :** `Stack[T any]` correspond à `class Stack<T>`, et `[T comparable]` à une borne comme `<T extends Comparable<T>>`, en plus simple. Trois différences importantes. **Pas d'effacement de type** : en Java, `List<Integer>` devient `List` d'`Object` à l'exécution, chaque `int` est emballé dans un `Integer` ; en Go, `Stack[int]` stocke des `int`. **Pas de types bruts** : Java tolère `List` sans paramètre, Go refuse `Stack` sans instanciation. **Pas de jokers** (`? extends T`, `? super T`) : ils n'existent pas en Go. Et Groovy, qui ignore les generics à l'exécution comme Java, n'a pas d'équivalent à la vérification que fait le compilateur Go.

> **Dans Laravel Go :** les paramètres de type servent surtout à **nommer le type que le framework doit fabriquer ou lire**. `model.Query[models.Post]()` construit une requête qui renvoie des `Post`, `r.Validate[NewPost]()` décode et valide le formulaire dans une struct `NewPost`, et `model.FromRoute[models.Post](r, "post")` charge le modèle nommé par l'URL ([Handlers](https://laravel.com/go/docs/handlers)). Dans ces trois cas, aucun argument ne permet au compilateur de deviner le type : on l'écrit entre crochets. Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Utiliser `Stack` sans instanciation** : il faut `Stack[int]`.
- **Renvoyer `nil` pour un `T` quelconque** : ne compile pas ; `var zero T`.
- **Comparer des `T any`** : il faut `[T comparable]`.
- **Écrire des generics par réflexe** : si une seule version concrète existe, un type concret suffit (leçon 4).
- **Garder une API en `any`** quand tous les appelants rangent le même type : la vérification du compilateur est gratuite.

## À retenir

- Un conteneur de `any` déplace les erreurs de type à l'exécution et emballe chaque valeur.
- `[T any]` déclare un paramètre de type ; la contrainte dit quels types sont acceptés.
- Un type générique s'instancie avant usage : `Stack[int]`.
- `var zero T` donne la valeur zéro de n'importe quel `T`.
- `any` ne permet ni `==` ni `!=` ; `comparable` les permet.

## Pour aller plus loin

- [Tour of Go : paramètres de type](https://go.dev/tour/generics/1) et [types génériques](https://go.dev/tour/generics/2)
- [Tutoriel officiel : débuter avec les generics](https://go.dev/doc/tutorial/generics)
- [Le blog Go : An Introduction To Generics](https://go.dev/blog/intro-generics)
- [La spécification : déclarations de paramètres de type](https://go.dev/ref/spec#Type_parameter_declarations)
- [Go by Example : generics](https://gobyexample.com/generics)

> **Source :** *Learning Go*, 2e éd., chapitre 8, pages 205 à 211.
