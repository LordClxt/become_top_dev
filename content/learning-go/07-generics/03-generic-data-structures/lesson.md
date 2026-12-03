---
id: go-ch07-l03
title: "Structures de données génériques"
source: { chapter: 8, pages: "218-222" }
duration_min: 45
concepts:
  - id: go-generic-data-structure
    label: "Une structure générique (Tree[T], Node[T]) stocke des T et ses méthodes reçoivent le paramètre par le récepteur ; un constructeur générique (NewTree[T]) prépare ses champs"
  - id: go-ordering-func
    label: "Plutôt que d'exiger cmp.Ordered, une structure peut recevoir une fonction de comparaison func(a, b T) int : elle accepte alors aussi les structs (cmp.Compare[int], une fonction, ou une expression de méthode Person.Order)"
  - id: go-comparable-interface-panic
    label: "Une interface satisfait comparable à la compilation, mais == panique à l'exécution si la valeur rangée n'est pas comparable (une slice)"
  - id: go-method-constraint-limit
    label: "Une méthode ne peut pas durcir la contrainte du type (Set[T comparable] ne peut pas avoir une méthode réservée aux T ordonnés) : on écrit alors une fonction, avec sa propre contrainte"
glossary:
  - term: "fonction de comparaison"
    definition: "Fonction func(a, b T) int qui renvoie un nombre négatif si a vient avant b, 0 s'ils sont équivalents, positif sinon. cmp.Compare en est une pour les types ordonnés."
  - term: "expression de méthode"
    definition: "Person.Order : la méthode Order transformée en fonction dont le premier paramètre est le récepteur (module 6, leçon 1)."
visuals: []
labs: [go-ch07-l03-lab-generic-set]
xp: 45
checkpoints:
  - id: c1
    type: code-output
    prompt: "Un arbre générique qui reçoit sa fonction de comparaison. Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"cmp"
      	"fmt"
      )

      type Node[T any] struct {
      	val         T
      	left, right *Node[T]
      }

      type Tree[T any] struct {
      	cmp  func(a, b T) int
      	root *Node[T]
      	size int
      }

      func NewTree[T any](f func(a, b T) int) *Tree[T] { return &Tree[T]{cmp: f} }

      func (t *Tree[T]) Add(v T) {
      	p := &t.root
      	for *p != nil {
      		switch c := t.cmp(v, (*p).val); {
      		case c < 0:
      			p = &(*p).left
      		case c > 0:
      			p = &(*p).right
      		default:
      			return
      		}
      	}
      	*p = &Node[T]{val: v}
      	t.size++
      }

      type Person struct {
      	Name string
      	Age  int
      }

      func (p Person) Order(o Person) int {
      	return cmp.Or(cmp.Compare(p.Name, o.Name), cmp.Compare(p.Age, o.Age))
      }

      func main() {
      	ints := NewTree(cmp.Compare[int])
      	for _, v := range []int{10, 30, 15, 30} {
      		ints.Add(v)
      	}
      	people := NewTree(Person.Order)
      	people.Add(Person{"Bob", 30})
      	people.Add(Person{"Maria", 35})
      	people.Add(Person{"Bob", 30})
      	people.Add(Person{"Bob", 50})
      	fmt.Println(ints.size, people.size)
      }
    answer: "3 3"
    explanation: "Le doublon 30 est ignoré : 3 entiers. Pour les personnes, Person.Order compare le nom puis l'âge : le deuxième Bob 30 est un doublon, Bob 50 est différent. cmp.Compare[int] est instanciée explicitement, car elle est passée comme valeur ; Person.Order est une expression de méthode de type func(Person, Person) int."
    concept: go-ordering-func
  - id: c2
    type: code-output
    prompt: "Une fonction générique qui compare avec ==, appelée avec des interfaces. Qu'affiche le programme ?"
    code: |
      package main

      import "fmt"

      type Thinger interface{ Thing() }

      type ThingerInt int

      func (ThingerInt) Thing() {}

      type ThingerSlice []int

      func (ThingerSlice) Thing() {}

      func Same[T comparable](a, b T) bool { return a == b }

      func main() {
      	defer func() { fmt.Println("panic:", recover()) }()
      	var a, b Thinger = ThingerInt(2), ThingerInt(2)
      	fmt.Println(Same(a, b))
      	a, b = ThingerSlice{1}, ThingerSlice{1}
      	fmt.Println(Same(a, b))
      }
    answer: "true\npanic: runtime error: comparing uncomparable type main.ThingerSlice"
    explanation: "Thinger est une interface, et les interfaces sont comparables : Same[Thinger] compile. Mais à l'exécution, l'interface contient une slice, et == panique, exactement comme au module 6. Appeler Same directement avec deux ThingerSlice, en revanche, ne compilerait pas."
    concept: go-comparable-interface-panic
  - id: c3
    type: single
    prompt: "Tu as `type Set[T comparable] struct{ m map[T]struct{} }` et tu veux une opération qui renvoie les éléments triés. Comment l'écrire ?"
    choices:
      - "func (s Set[T]) Sorted() []T, en triant avec <"
      - "func (s Set[T cmp.Ordered]) Sorted() []T"
      - "Une fonction : func Sorted[T cmp.Ordered](s Set[T]) []T, qui pose sa propre contrainte"
      - "Impossible en Go"
    answer: 2
    explanation: "Les méthodes reprennent la contrainte du type : sur un Set[T comparable], < n'est pas permis. Une fonction peut exiger plus (cmp.Ordered) et n'accepter que les Set dont les éléments sont ordonnés : c'est le choix de slices.Sort face à slices.SortFunc."
    concept: go-method-constraint-limit
---

## Pourquoi c'est important

Relay indexe ses jobs par date d'échéance dans un arbre binaire de recherche, et ses machines par nom dans un autre. Le premier arbre range des `time.Time`, le second des structs `Machine`. Avec `cmp.Ordered` comme contrainte, aucun des deux ne marche : `time.Time` n'est pas un type ordonné au sens de `<` (on compare avec sa méthode `Compare`), et une struct non plus.

La solution du livre est élégante : ne pas demander au type de savoir se comparer, mais **demander à l'utilisateur de l'arbre une fonction de comparaison**. Un même `Tree[T]` sert alors pour les entiers, les dates, les structs, dans n'importe quel ordre.

## Une structure générique

On sépare l'arbre (ce que voit l'utilisateur) de ses nœuds (le détail interne). Les deux sont génériques, et un nœud pointe vers des nœuds **du même type** :

```go
type Node[T any] struct {
	val         T
	left, right *Node[T]
}

type Tree[T any] struct {
	cmp  func(a, b T) int
	root *Node[T]
}

func NewTree[T any](f func(a, b T) int) *Tree[T] {
	return &Tree[T]{cmp: f}
}
```

La contrainte est `any` : l'arbre ne compare jamais lui-même deux `T`, il appelle `t.cmp`. Une **fonction de comparaison** renvoie un nombre négatif si `a` vient avant `b`, zéro s'ils sont équivalents, positif sinon. C'est la convention de `cmp.Compare`, de `slices.SortFunc`, de `strings.Compare` et de la méthode `Compare` de `time.Time`.

## Trois façons de fournir l'ordre

- **`cmp.Compare[int]`** pour un type ordonné. Le `[int]` est obligatoire : on passe la fonction **comme valeur**, sans l'appeler, et aucun argument ne permet au compilateur de deviner le type (leçon 2).
- **Une fonction à toi**, pour une struct : comparer le nom, puis l'âge en cas d'égalité. `cmp.Or` (Go 1.22) renvoie le premier de ses arguments qui n'est pas zéro, ce qui rend ces comparaisons à plusieurs critères très lisibles.
- **Une expression de méthode** (module 6, leçon 1) : si `Person` a une méthode `Order(other Person) int`, alors `Person.Order` est une fonction `func(Person, Person) int`. Pour les dates, `time.Time.Compare` fait l'affaire.

::checkpoint{id="c1"}

## comparable et les interfaces

`comparable` paraît sûr : le compilateur refuse `Same([]int{1}, []int{1})`. Mais les **interfaces** sont comparables (module 6, leçon 5), donc `Same[Thinger]` compile, quelle que soit la valeur rangée dans l'interface. Si c'est une slice, `==` panique à l'exécution.

::checkpoint{id="c2"}

En pratique : une structure générique dont la contrainte est `comparable` (un ensemble, un cache, une map) peut paniquer si quelqu'un l'instancie avec un type interface et y range des valeurs non comparables. Préfère des clés de types concrets (chaînes, entiers, structs simples) ; si une API doit accepter des interfaces, documente-le.

## Une méthode ne peut pas exiger plus que son type

Un ensemble générique `Set[T comparable]` a des méthodes `Add`, `Has`, `Union`… qui n'ont besoin que de `==`. Pour renvoyer ses éléments **triés**, il faudrait `<`, donc `cmp.Ordered`. Une méthode ne peut pas durcir la contrainte du type : dans `func (s Set[T]) …`, `T` reste `comparable`. On écrit alors une **fonction** avec sa propre contrainte, qui n'acceptera que les `Set` dont les éléments s'ordonnent.

::checkpoint{id="c3"}

La bibliothèque standard suit cette règle partout : `slices.Sort` (qui exige `cmp.Ordered`) et `slices.SortFunc` (qui accepte tout type, avec une fonction de comparaison) sont deux fonctions, et `maps.Keys` renvoie des clés que `slices.Sorted` trie seulement si elles sont ordonnées.

> **Sous le capot :** `struct{}` est un type de taille nulle : `unsafe.Sizeof(struct{}{})` vaut 0. On lit souvent qu'un ensemble `map[T]struct{}` économise de la mémoire par rapport à `map[T]bool`. Mesuré avec Go 1.27 sur un million de clés `int64`, c'est faux : les deux occupent 36,1 octets par entrée, car le runtime aligne chaque case de la table. On écrit `struct{}` pour **dire** « seules les clés comptent », pas pour gagner de la place. Côté code généré, `Node[*Job]` et `Node[*Machine]` partagent les mêmes méthodes compilées : tous les types pointeurs ont la même forme pour le compilateur (leçon 4). Enfin, l'appel `t.cmp(v, n.val)` passe par une valeur de fonction : un appel indirect, que le compilateur ne peut en général pas *inliner*. Pour un arbre de `int` sur un chemin critique, une version spécialisée peut être plus rapide ; mesure avant de t'en soucier (module 13).

> **Si tu viens de Java/Groovy :** le motif est celui de `TreeMap(Comparator<? super K>)` : la collection reçoit un comparateur au lieu d'exiger `Comparable`. La fonction de comparaison Go joue le rôle du `Comparator`, `cmp.Or` celui de `Comparator.comparing(...).thenComparing(...)`, et l'expression de méthode `Person.Order` celui de la référence de méthode `Person::order`. En Groovy, l'opérateur `<=>` renvoie aussi -1, 0 ou 1 : c'est exactement la convention de `cmp.Compare`.

> **Dans Laravel Go :** les types génériques apparaissent dans l'API publique. Un choix proposé dans une commande de console est un `console.Item[Environment]`, dont le champ `Value` a le type de l'énumération ([Console](https://laravel.com/go/docs/console)). Le fournisseur d'utilisateurs de l'authentification est `auth.ModelUsers[User]`, une struct générique que l'on peut **embarquer** (module 6, leçon 3) pour remplacer certaines méthodes : `type Users struct{ auth.ModelUsers[User] }` ([Authentication](https://laravel.com/go/docs/authentication)). Et une règle de validation qui vérifie qu'un identifiant existe en base s'écrit `model.Exists[models.Tag]()` ([Model relationships](https://laravel.com/go/docs/model-relationships)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Exiger `cmp.Ordered`** pour une structure qui devrait aussi accepter des structs ou des `time.Time` : une fonction de comparaison est plus souple.
- **Oublier l'instanciation** en passant `cmp.Compare` comme valeur : il faut `cmp.Compare[int]`.
- **Une fonction de comparaison incohérente** (qui dit `a < b` et `b < a`) : l'arbre perd des éléments sans erreur.
- **Instancier une structure `comparable` avec un type interface** et y ranger des slices : panique à l'exécution.
- **Chercher à durcir la contrainte dans une méthode** : écris une fonction.

## À retenir

- Une structure générique se compose de types génériques (`Tree[T]`, `Node[T]`) et d'un constructeur générique.
- Une fonction de comparaison `func(a, b T) int` rend la structure utilisable avec tous les types.
- `cmp.Compare[int]`, une fonction à toi, ou une expression de méthode fournissent l'ordre.
- `comparable` accepte les interfaces, dont `==` peut paniquer à l'exécution.
- Une méthode garde la contrainte de son type ; pour exiger plus, écris une fonction.

## Pour aller plus loin

- [Le blog Go : All your comparable types](https://go.dev/blog/comparable), l'article de Robert Griesemer cité par le livre.
- [La documentation de cmp.Or](https://pkg.go.dev/cmp#Or) et [de slices.SortFunc](https://pkg.go.dev/slices#SortFunc)
- [Tour of Go : types génériques](https://go.dev/tour/generics/2)
- [Le blog Go : Deconstructing Type Parameters](https://go.dev/blog/deconstructing-type-parameters), sur la signature de `slices.Clone`.

> **Source :** *Learning Go*, 2e éd., chapitre 8, pages 218 à 222.
