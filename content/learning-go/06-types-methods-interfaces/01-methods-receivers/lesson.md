---
id: go-ch06-l01
title: "Méthodes : récepteur valeur ou pointeur"
source: { chapter: 7, pages: "167-175" }
duration_min: 40
concepts:
  - id: go-user-types
    label: "type Score int déclare un type nommé dont le type sous-jacent est int ; on peut lui attacher des méthodes, dans le même package uniquement"
  - id: go-method-receiver
    label: "Une méthode est une fonction avec un récepteur (func (s Score) Grade() string) ; nom court, jamais this ni self ; pas de surcharge"
  - id: go-pointer-vs-value-receiver
    label: "Récepteur pointeur si la méthode modifie le récepteur, doit gérer nil, ou si le type a déjà des méthodes pointeur (cohérence) ; récepteur valeur sinon"
  - id: go-method-set
    label: "Ensemble de méthodes : une valeur T n'a que les méthodes à récepteur valeur ; *T a les deux ; Go insère & ou * pour un appel direct sur une variable adressable"
  - id: go-nil-receiver
    label: "Une méthode à récepteur pointeur peut être appelée sur nil : l'arbre vide est un *IntTree nil ; mais elle ne peut pas rendre non-nil le pointeur de l'appelant"
  - id: go-method-value-expression
    label: "Valeur de méthode (f := c.Inc, liée à son récepteur) et expression de méthode (Counter.String, le récepteur devient le premier paramètre)"
glossary:
  - term: "récepteur"
    definition: "Paramètre spécial placé entre func et le nom de la méthode : l'objet sur lequel elle est appelée."
  - term: "ensemble de méthodes (method set)"
    definition: "Les méthodes qu'un type possède, au sens des interfaces : celles de T (récepteur valeur) pour une valeur, celles de T et *T pour un pointeur."
  - term: "type sous-jacent"
    definition: "Le type à partir duquel un type nommé est déclaré : int pour type Score int."
visuals: [go-ch06-method-sets]
labs: [go-ch06-l01-lab-int-tree]
xp: 40
checkpoints:
  - id: c1
    type: code-output
    prompt: "Un compteur, une méthode à récepteur pointeur, et une fonction qui reçoit le compteur par valeur. Qu'affiche le programme ?"
    code: |
      package main

      import "fmt"

      type Counter struct{ n int }

      func (c *Counter) Inc()          { c.n++ }
      func (c Counter) String() string { return fmt.Sprint(c.n) }

      func incCopy(c Counter) { c.Inc() }

      func main() {
      	var c Counter
      	c.Inc()
      	incCopy(c)
      	fmt.Println(c.String(), c)
      }
    answer: "1 1"
    explanation: "c.Inc() est réécrit (&c).Inc() : c passe à 1. incCopy reçoit une copie, et c'est l'adresse de cette copie que Inc modifie : l'original ne bouge pas. fmt.Println(c) appelle String, puisque Counter a une méthode String à récepteur valeur."
    concept: go-pointer-vs-value-receiver
  - id: c2
    type: code-output
    prompt: "Un arbre binaire dont l'arbre vide est un pointeur nil. Qu'affiche le programme ?"
    code: |
      package main

      import "fmt"

      type IntTree struct {
      	val         int
      	left, right *IntTree
      }

      func (it *IntTree) Insert(v int) *IntTree {
      	if it == nil {
      		return &IntTree{val: v}
      	}
      	if v < it.val {
      		it.left = it.left.Insert(v)
      	} else if v > it.val {
      		it.right = it.right.Insert(v)
      	}
      	return it
      }

      func (it *IntTree) Contains(v int) bool {
      	switch {
      	case it == nil:
      		return false
      	case v < it.val:
      		return it.left.Contains(v)
      	case v > it.val:
      		return it.right.Contains(v)
      	}
      	return true
      }

      func main() {
      	var root *IntTree
      	fmt.Println(root.Contains(5))
      	root = root.Insert(5).Insert(3).Insert(8)
      	fmt.Println(root.Contains(3), root.Contains(4))
      }
    answer: "false\ntrue false"
    explanation: "Appeler une méthode à récepteur pointeur sur nil est permis : it vaut nil dans la méthode, qui le teste. Insert renvoie le nouvel arbre, car une méthode ne peut pas modifier la variable root de l'appelant : elle n'en reçoit qu'une copie."
    concept: go-nil-receiver
  - id: c3
    type: code-output
    prompt: "Une valeur de méthode, appelée deux fois. Qu'affiche le programme ?"
    code: |
      package main

      import "fmt"

      type Counter struct{ n int }

      func (c *Counter) Inc() { c.n++ }

      func main() {
      	var c Counter
      	inc := c.Inc
      	inc()
      	inc()
      	fmt.Println(c.n)
      }
    answer: "2"
    explanation: "c.Inc sans parenthèses est une valeur de méthode : une fonction liée à son récepteur, évalué au moment de la création. Ici le récepteur est &c : chaque appel incrémente bien c. Avec un récepteur valeur, c'est une copie de c qui serait liée."
    concept: go-method-value-expression
---

## Pourquoi c'est important

Relay garde un compteur de jobs traités par worker. Le développeur a écrit `func (s Stats) Record(d time.Duration) { s.count++; s.total += d }`. Ça compile, les tests unitaires de `Record` passent (ils vérifient seulement qu'il n'y a pas de panic), et le tableau de bord affiche zéro job traité, pour toujours. La méthode modifie une **copie** du récepteur. En Java, `this` est toujours une référence ; en Go, c'est toi qui choisis, et le mauvais choix ne produit aucune erreur.

## Des types, et des méthodes dessus

Go déclare des types à partir d'autres types :

```go
type Score int
type Person struct {
	FirstName, LastName string
	Age                 int
}
```

`Score` est un **type nommé** dont le **type sous-jacent** est `int`. On peut lui attacher des **méthodes** :

```go
func (s Score) Grade() string {
	if s >= 90 {
		return "A"
	}
	return "B"
}
```

Le **récepteur** `(s Score)` se place entre `func` et le nom. Par convention, son nom est court (la première lettre du type) et jamais `this` ou `self`. Une méthode se déclare **dans le même package** que son type, et il n'y a **pas de surcharge** : un nom, une méthode.

## Récepteur valeur ou pointeur

Comme pour un paramètre (module 5), un récepteur **valeur** est une copie, un récepteur **pointeur** désigne l'original. Les règles :

- la méthode **modifie** le récepteur : pointeur ;
- la méthode doit fonctionner sur un récepteur **nil** : pointeur ;
- sinon, valeur… sauf si le type a déjà des méthodes à récepteur pointeur : par **cohérence**, on les met toutes en pointeur.

Quand tu appelles `c.Inc()` sur une variable `c` de type `Counter` alors qu'`Inc` attend un `*Counter`, Go réécrit l'appel en `(&c).Inc()`. Dans l'autre sens, `p.String()` sur un `*Counter` devient `(*p).String()`. Ce sucre syntaxique rend les deux formes interchangeables à l'appel, mais pas la copie :

::checkpoint{id="c1"}

## Les ensembles de méthodes

Le sucre syntaxique a une limite : il ne marche que sur une **variable adressable**, c'est-à-dire une variable dont on peut prendre l'adresse avec `&`. Une **interface**, en une phrase (on la détaille en leçon 4), est une liste de méthodes : une variable de type interface peut contenir n'importe quelle valeur qui possède toutes ces méthodes. Or une valeur `Counter` copiée dans une interface n'a pas d'adresse accessible, donc Go ne peut pas lui appliquer `Inc`. D'où la règle des **ensembles de méthodes** (*method sets*), qui décide quels types satisfont une interface :

| Type | Méthodes à récepteur valeur | Méthodes à récepteur pointeur |
|---|---|---|
| `Counter` | ✓ | — |
| `*Counter` | ✓ | ✓ |

::visual{id="go-ch06-method-sets"}

N'écris pas d'accesseurs (`GetName`, `SetName`) pour des champs simples : en Go, on accède au champ directement, et on réserve les méthodes à la logique métier, ou aux mises à jour qui doivent rester cohérentes.

## Des méthodes pour nil

Appeler une méthode sur un pointeur `nil` n'est **pas** une erreur en soi : la méthode reçoit `nil` et peut le traiter. Une méthode à récepteur valeur, elle, panique, car Go doit déréférencer le pointeur pour copier la valeur. Cela permet un arbre binaire dont l'arbre vide est simplement un `*IntTree` nil :

::checkpoint{id="c2"}

Remarque `root = root.Insert(5)` : la méthode ne peut pas rendre non-nil le pointeur de l'appelant, car elle n'en a qu'une copie. Elle renvoie donc le (nouveau) nœud. Si ta méthode ne sait pas quoi faire de nil, ne le teste pas : laisser paniquer révèle le bug.

## Les méthodes sont aussi des fonctions

Une méthode s'utilise partout où une fonction convient :

- `inc := c.Inc` est une **valeur de méthode** : une fonction liée à son récepteur, comme une fermeture (module 4) ;
- `Counter.String` est une **expression de méthode** : une fonction dont le premier paramètre est le récepteur, `func(Counter) string`.

::checkpoint{id="c3"}

**Fonction ou méthode ?** Si le résultat dépend d'un état configuré au démarrage ou modifié en cours de route (un compteur, une connexion, un cache), c'est une méthode sur une struct qui porte cet état. Si seuls les paramètres comptent, une fonction suffit.

> **Sous le capot :** pour le compilateur, une méthode est une fonction ordinaire dont le récepteur est le premier argument. Elle apparaît dans le binaire sous un nom qui dit son récepteur : `go tool nm` montre `main.(*Counter).Inc` et `main.Counter.String`, les mêmes noms que dans les traces de pile. Une valeur de méthode `c.Inc` est une petite fermeture qui capture le récepteur évalué à ce moment-là (ici `&c`). Et quand on appelle une méthode à récepteur valeur à travers un pointeur, par exemple `String` via une interface qui contient un `*Counter`, le code généré déréférence le pointeur pour copier la valeur : si le pointeur est nil, on obtient `runtime error: invalid memory address or nil pointer dereference`. Une méthode à récepteur pointeur, elle, reçoit nil sans rien déréférencer.

> **Si tu viens de Java/Groovy :** en Java, `this` est toujours une référence vers l'objet, et une méthode d'instance le modifie toujours « sur place ». En Go, le récepteur est un paramètre comme un autre : `(c Counter)` reçoit une copie, comme un `int` passé à une méthode Java, et `(c *Counter)` reçoit l'adresse, comme une référence Java. Trois autres différences : pas de surcharge (`add(int)` et `add(String)` ne peuvent pas coexister), pas de méthode déclarée hors du package du type (pas de *metaClass* ni d'extension Groovy), et appeler une méthode **à récepteur pointeur** sur un pointeur nil ne provoque pas d'erreur à l'appel, contrairement au `NullPointerException` de Java : la méthode s'exécute et reçoit nil.

> **Dans Laravel Go :** les deux sortes de récepteurs se côtoient. Un job de queue est « une struct avec une méthode `Handle(ctx context.Context) error` », écrite avec un récepteur valeur (`func (j ProcessPodcast) Handle(…)`), car le job ne modifie pas ses champs. Un formulaire validé déclare ses règles avec un récepteur pointeur (`func (f *NewPost) Rules() validation.Rules`), parce que les règles visent les adresses des champs (`&f.Title`). Sources : [Queues](https://laravel.com/go/docs/queues) et [Handlers](https://laravel.com/go/docs/handlers), documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Une méthode qui modifie un récepteur valeur** : elle travaille sur une copie, rien ne change.
- **Mélanger les deux sortes** de récepteurs sur un type : on oublie lequel est lequel ; tout en pointeur dès qu'une méthode l'est.
- **Copier une struct qui a des méthodes pointeur** (un compteur passé par valeur) : les mises à jour se perdent.
- **Croire qu'une méthode peut rendre non-nil le pointeur de l'appelant** : renvoie le résultat.
- **Des accesseurs pour chaque champ**, à la Java.

## À retenir

- Une méthode est une fonction avec un récepteur, déclarée dans le package de son type.
- Pointeur si la méthode modifie, gère nil, ou par cohérence ; valeur sinon.
- `T` n'a que les méthodes valeur, `*T` a toutes les méthodes : c'est ce qui compte pour les interfaces.
- Une méthode pointeur peut gérer un récepteur nil, sans pouvoir changer le pointeur de l'appelant.
- Valeurs et expressions de méthode transforment une méthode en fonction.

## Pour aller plus loin

- [Tour of Go : méthodes](https://go.dev/tour/methods/1), les exercices interactifs officiels.
- [FAQ Go : récepteur valeur ou pointeur ?](https://go.dev/doc/faq#methods_on_values_or_pointers)
- [Effective Go : pointeurs ou valeurs](https://go.dev/doc/effective_go#pointers_vs_values)
- [La spécification : ensembles de méthodes](https://go.dev/ref/spec#Method_sets), [valeurs de méthode](https://go.dev/ref/spec#Method_values) et [expressions de méthode](https://go.dev/ref/spec#Method_expressions).
- [Go Code Review Comments : type](https://go.dev/wiki/CodeReviewComments#receiver-type) et [nom](https://go.dev/wiki/CodeReviewComments#receiver-names) du récepteur.
- [Guide de style Google : type du récepteur](https://google.github.io/styleguide/go/decisions#receiver-type)
- [Go by Example : méthodes](https://gobyexample.com/methods)

> **Source :** *Learning Go*, 2e éd., chapitre 7, pages 167 à 175.
