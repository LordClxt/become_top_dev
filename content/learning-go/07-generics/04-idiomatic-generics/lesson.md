---
id: go-ch07-l04
title: "Generics idiomatiques : limites, nouveautés et coût"
source: { chapter: 8, pages: "222-226" }
duration_min: 45
concepts:
  - id: go-generics-left-out
    label: "Go n'a ni surcharge d'opérateurs, ni paramètres de type variadiques, ni spécialisation, ni métaprogrammation ; une interface ne peut pas déclarer de méthode générique"
  - id: go-generic-methods
    label: "Depuis Go 1.27 (go.mod en go 1.27), une méthode peut déclarer ses propres paramètres de type (func (l List[E]) Map[F any](…) List[F]), ce qui permet d'enchaîner les appels ; le livre, antérieur, dit le contraire"
  - id: go-gc-shape-stenciling
    label: "Le compilateur génère une version de code par forme de type (go.shape.int, go.shape.*uint8 pour tous les pointeurs) et passe un dictionnaire caché par instanciation ; les types de même représentation partagent le code"
  - id: go-generics-when
    label: "Utiliser les generics pour du code identique sur plusieurs types (conteneurs, algorithmes sur slices et maps) ; garder une interface quand le comportement varie selon le type ; ne pas convertir une interface en paramètre de type pour la performance sans mesurer"
  - id: go-stdlib-generics
    label: "La bibliothèque standard fournit slices, maps, cmp et sync.OnceValue / OnceValues : à préférer aux versions maison"
glossary:
  - term: "forme de type (GC shape)"
    definition: "Catégorie de types que le compilateur traite avec le même code machine : même représentation en mémoire (int et MyInt), ou tous les pointeurs."
  - term: "dictionnaire"
    definition: "Paramètre caché, propre à chaque instanciation, qui donne au code partagé les informations sur le type réel (méthodes, taille, conversions)."
  - term: "méthode générique"
    definition: "Méthode qui déclare ses propres paramètres de type, en plus de ceux de son récepteur. Ajoutée en Go 1.27."
visuals: [go-ch07-gc-shapes]
labs: [go-ch07-l04-lab-latency-dashboard]
xp: 50
checkpoints:
  - id: c1
    type: code-output
    prompt: "Une méthode générique (Go 1.27) qui permet d'enchaîner Filter et Map. Qu'affiche le programme ?"
    code: |
      package main

      import "fmt"

      type List[E any] []E

      func (l List[E]) Filter(keep func(E) bool) List[E] {
      	var r List[E]
      	for _, x := range l {
      		if keep(x) {
      			r = append(r, x)
      		}
      	}
      	return r
      }

      func (l List[E]) Map[F any](f func(E) F) List[F] {
      	r := make(List[F], len(l))
      	for i, x := range l {
      		r[i] = f(x)
      	}
      	return r
      }

      func main() {
      	words := List[string]{"go", "relay", "laravel"}
      	lengths := words.
      		Filter(func(w string) bool { return len(w) > 2 }).
      		Map(func(w string) int { return len(w) })
      	fmt.Println(lengths)
      }
    answer: "[5 7]"
    explanation: "Map déclare son propre paramètre de type F, déduit de la fonction passée : la liste de string devient une liste de int. Avant Go 1.27, il fallait écrire Map(Filter(words, …), …) avec des fonctions."
    concept: go-generic-methods
  - id: c2
    type: single
    prompt: "Peut-on écrire `type Mapper interface { Map[F any](f func(int) F) []F }` en Go 1.27 ?"
    choices:
      - "Oui, depuis Go 1.27"
      - "Non : « interface method must have no type parameters » ; une méthode générique ne peut donc pas servir à satisfaire une interface"
      - "Oui, si F est comparable"
      - "Oui, mais seulement dans le même package"
    answer: 1
    explanation: "Go 1.27 autorise les paramètres de type sur les méthodes déclarées, pas dans les interfaces. Une méthode générique est donc appelable sur le type concret, mais elle n'entre dans aucune interface."
    concept: go-generics-left-out
  - id: c3
    type: code-output
    prompt: "sync.OnceValue, un générique de la bibliothèque standard. Qu'affiche ce code ?"
    code: |
      calls := 0
      load := sync.OnceValue(func() int {
      	calls++
      	return 42
      })
      fmt.Println(load(), load(), calls)
    answer: "42 42 1"
    explanation: "sync.OnceValue[T] renvoie une fonction qui exécute f une seule fois et mémorise son résultat, de type T (ici int, déduit de f). Les appels suivants renvoient la valeur gardée."
    concept: go-stdlib-generics
  - id: c4
    type: single
    prompt: "Une fonction `func Describe(a Ager) string` prend une interface. Un collègue propose de la réécrire `func Describe[T Ager](a T) string` « pour aller plus vite ». Que répondre ?"
    choices:
      - "Oui, les generics sont toujours plus rapides que les interfaces"
      - "Non : le code générique est partagé par forme de type et passe un dictionnaire ; le gain n'est pas garanti (le livre mesurait 30 % de perte en Go 1.20). On garde l'interface, et on mesure si la performance compte"
      - "Oui, car le compilateur génère une copie par type comme en C++"
      - "Non, car les generics ne peuvent pas appeler de méthode"
    answer: 1
    explanation: "Go ne génère pas une copie par type : tous les pointeurs, par exemple, partagent une version. Le choix entre interface et generic se fait sur la clarté ; la performance se mesure (module 13)."
    concept: go-generics-when
---

## Pourquoi c'est important

Après l'arrivée des generics, une équipe de Relay les a mis partout : `Repository[T any]`, `Service[T Entity]`, `Handler[Req, Resp any]`, et des contraintes à cinq méthodes. Le code compile, mais chaque nouveau développeur met une journée à comprendre une simple requête, les messages d'erreur font dix lignes, et la « version générique plus rapide » d'une fonction chaude est en fait plus lente.

Les generics de Go sont volontairement **limités**. Savoir ce qu'ils ne font pas, ce qui a changé depuis le livre, et ce qu'ils coûtent vraiment, permet de les utiliser là où ils simplifient, et seulement là.

## Ce que Go ne fait pas

- **Pas de surcharge d'opérateurs** : un type à toi ne peut pas définir `+` ou `[]`. Le livre ajoute qu'on ne peut pas utiliser `range` sur un conteneur maison : c'était vrai à sa parution, ce ne l'est plus depuis Go 1.23 et les **itérateurs** (leçon 5).
- **Pas de paramètres de type variadiques** : `...T` exige que tous les arguments aient le même type.
- **Pas de spécialisation** (une version particulière pour `int` à côté de la version générique), pas de **curryfication** de paramètres de type, pas de **métaprogrammation** à la compilation.

## Ce qui a changé : les méthodes génériques (Go 1.27)

Le livre explique qu'une méthode ne peut pas avoir ses propres paramètres de type, ce qui empêche d'enchaîner `liste.Map(…).Reduce(…)`. **Go 1.27 a levé cette limite** : une méthode peut déclarer des paramètres de type, en plus de ceux de son récepteur.

::checkpoint{id="c1"}

Trois précisions, vérifiées avec Go 1.27 :

- il faut que le `go.mod` déclare `go 1.27` ou plus, sinon : « generic method requires go1.27 or later » ;
- une **interface ne peut pas** déclarer de méthode générique : « interface method must have no type parameters » ;
- comme une fonction générique, une méthode générique doit être instanciée pour servir de valeur : `words.Map[int]`.

::checkpoint{id="c2"}

## Ce qu'il faut préférer : la bibliothèque standard

Avant d'écrire une fonction générique, vérifie qu'elle n'existe pas déjà :

- `slices` : `Index`, `Contains`, `Insert`, `Delete`, `Sort`, `SortFunc`, `BinarySearch`, `Max`, `Compact`, `Equal`… ;
- `maps` : `Clone`, `Equal`, `Keys`, `Values`, `Collect`… ;
- `cmp` : `Ordered`, `Compare`, `Less`, `Or` ;
- `sync.OnceValue` et `sync.OnceValues` : une fonction exécutée une seule fois, qui mémorise son résultat (module 10).

::checkpoint{id="c3"}

## Quand utiliser les generics

Une règle simple, tirée du blog officiel : **utilise un paramètre de type quand tu écris exactement le même code pour plusieurs types**. Les cas typiques : les conteneurs (pile, ensemble, cache, file de priorité) et les algorithmes sur slices, maps et channels.

Ne les utilise **pas** :

- quand le comportement **varie** selon le type : c'est le rôle des interfaces et de leurs méthodes ;
- pour remplacer un paramètre interface « pour la performance » sans mesurer ;
- pour une seule instanciation : un type concret est plus simple à lire.

::checkpoint{id="c4"}

## Ce que coûtent les generics

En C++, le compilateur génère une copie complète du code pour chaque type utilisé. Go fait un compromis : il génère une copie par **forme de type** (*GC shape*). Deux types ont la même forme quand ils ont la même représentation en mémoire : `int` et `type MyInt int`, `float64` et `type Celsius float64`, et **tous les pointeurs**, quel que soit le type pointé. Pour que le code partagé sache à quel type il a affaire (pour appeler une méthode, par exemple), l'appelant lui passe un **dictionnaire** caché, propre à chaque instanciation.

::visual{id="go-ch07-gc-shapes"}

Conséquence : le binaire reste petit, la compilation rapide, et un appel de méthode à travers une contrainte peut coûter une indirection de plus. Le livre mesurait, en Go 1.20, un appel générique 30 % plus lent que l'appel par interface équivalent. Le compilateur a progressé depuis : dans le bac à sable du cours (Go 1.27, arm64), le même test donne 2,2 ns contre 2,1 ns, soit quelques pour cent. Le seul conseil durable : mesurer (module 13).

> **Sous le capot :** `go tool nm` sur un programme qui appelle `Max(1, 2)`, `Max(MyInt(3), 4)`, `Max(1.5, 2.5)`, `Max(Celsius(1), 2)` et `Max("a", "b")` ne montre que trois fonctions : `main.Max[go.shape.int]`, `main.Max[go.shape.float64]` et `main.Max[go.shape.string]`. Avec `First([]*A{…})` et `First([]*B{…})`, une seule : `main.First[go.shape.*uint8]`. L'assembleur (`go build -gcflags=-S`) montre l'appelant qui charge `main..dict.Max[main.MyInt]` dans un registre avant d'appeler le code partagé : c'est le dictionnaire. La fonction `Max[go.shape.int]` reçoit 24 octets d'arguments, le dictionnaire plus deux entiers. Vérifié avec Go 1.27.

> **Si tu viens de Java/Groovy :** Java efface les types (un seul code, tout en `Object`, des conversions à l'exécution) ; C++ et Rust copient le code pour chaque type ; Go est entre les deux, avec ses formes et ses dictionnaires. Les méthodes génériques de Go 1.27 ressemblent aux méthodes génériques Java (`<R> Stream<R> map(Function<T, R>)`), avec une restriction que Java n'a pas : elles ne peuvent pas figurer dans une interface. Et la bibliothèque `slices` remplit le rôle des méthodes de `Collections` et d'une partie de l'API `Stream`, en fonctions plutôt qu'en méthodes chaînées.

> **Dans Laravel Go :** le framework exige Go 1.27 et utilise les méthodes génériques dans son API. Le constructeur de requêtes `db.Table("users")` a des méthodes comme `LazyByIDDesc[User](ctx, 500, "id")`, qui interroge la table page par page (500 lignes) et renvoie les lignes une à une, décodées en `User` : le paramètre de type est déclaré **sur la méthode**, pas sur `db.Table` ([Queries](https://laravel.com/go/docs/queries)). Sans méthodes génériques, une telle API devrait passer par une fonction qui prend la requête en argument. Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Des generics partout** : du code plus difficile à lire, pour un seul type réel.
- **Remplacer une interface par un paramètre de type pour la vitesse** sans mesurer.
- **Réécrire ce que `slices`, `maps` et `cmp` fournissent.**
- **Utiliser une méthode générique avec un `go.mod` antérieur à 1.27**, ou espérer qu'elle satisfasse une interface.
- **Croire le livre sur les méthodes génériques et `range`** : deux points ont changé depuis (Go 1.27 et Go 1.23).

## À retenir

- Pas de surcharge d'opérateurs, de paramètres variadiques typés, ni de spécialisation.
- Depuis Go 1.27, les méthodes peuvent avoir leurs propres paramètres de type, mais pas dans une interface.
- Le compilateur partage le code par forme de type et passe un dictionnaire par instanciation.
- Generics pour du code identique sur plusieurs types ; interfaces pour un comportement qui varie.
- Préfère `slices`, `maps`, `cmp` et `sync.OnceValue` à tes propres versions.

## Pour aller plus loin

- [Le blog Go : When To Use Generics](https://go.dev/blog/when-generics)
- [La spécification : déclarations de méthodes (méthodes génériques)](https://go.dev/ref/spec#Method_declarations)
- [La note de conception sur les formes GC et les dictionnaires](https://github.com/golang/proposal/blob/master/design/generics-implementation-dictionaries-go1.18.md)
- [La documentation de sync.OnceValue](https://pkg.go.dev/sync#OnceValue) et [du package maps](https://pkg.go.dev/maps)

> **Source :** *Learning Go*, 2e éd., chapitre 8, pages 222 à 226.
