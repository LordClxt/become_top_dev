---
id: go-ch06-l02
title: "Types déclarés et iota : des énumérations sûres"
source: { chapter: 7, pages: "174-178" }
duration_min: 35
concepts:
  - id: go-types-as-documentation
    label: "Un type déclaré (type Celsius float64) documente l'intention et fait refuser au compilateur le mélange de deux grandeurs de même type sous-jacent"
  - id: go-type-not-inheritance
    label: "type Temp Celsius ne reprend aucune méthode de Celsius ; on passe de l'un à l'autre par conversion, gratuite, et les constantes non typées s'affectent sans conversion"
  - id: go-iota-enum
    label: "iota vaut 0 à la première ligne d'un bloc const et augmente de 1 à chaque ligne ; une ligne sans expression répète l'expression précédente"
  - id: go-iota-zero-invalid
    label: "Faire de la valeur zéro une valeur invalide (Unknown, ou iota + 1), et ne pas utiliser iota pour des valeurs stockées ou imposées de l'extérieur"
  - id: go-bit-flags
    label: "1 << iota donne des drapeaux de bits (1, 2, 4…) combinés avec | et testés avec &"
  - id: go-stringer
    label: "Une méthode String() string fait de l'énumération un fmt.Stringer : fmt l'appelle pour l'afficher ; y rappeler fmt sur la même valeur avec %v boucle à l'infini"
glossary:
  - term: "type sous-jacent"
    definition: "Le type dont un type déclaré reprend la représentation : float64 pour type Celsius float64."
  - term: "iota"
    definition: "Identifiant prédéclaré, utilisable seulement dans un bloc const : le numéro de la ligne dans le bloc, à partir de 0."
  - term: "fmt.Stringer"
    definition: "L'interface de la bibliothèque standard qui ne demande qu'une méthode String() string ; fmt l'utilise pour afficher une valeur."
visuals: []
labs: [go-ch06-l02-lab-levels]
xp: 35
checkpoints:
  - id: c1
    type: code-output
    prompt: "Un type déclaré à partir d'un autre type déclaré. Qu'affiche le programme ?"
    code: |
      package main

      import "fmt"

      type Score int

      func (s Score) Double() Score { return s * 2 }

      type HighScore Score

      func main() {
      	var h HighScore = 50
      	fmt.Println(Score(h).Double(), h+10)
      }
    answer: "100 60"
    explanation: "HighScore n'a pas la méthode Double : il faut convertir h en Score pour l'appeler. En revanche, 50 et 10 sont des constantes non typées : elles s'affectent et s'additionnent à un HighScore sans conversion."
    concept: go-type-not-inheritance
  - id: c2
    type: code-output
    prompt: "Un bloc const avec iota, une expression et une ligne sautée. Qu'affiche ce code ?"
    code: |
      type Level int
      const (
      	Debug Level = iota + 1
      	Info
      	_
      	Error
      )
      fmt.Println(Debug, Info, Error)
    answer: "1 2 4"
    explanation: "iota vaut 0, 1, 2, 3 sur les quatre lignes. Les lignes sans expression répètent « Level = iota + 1 » : Info vaut 2, la ligne _ consomme 3 sans créer de nom, Error vaut 4."
    concept: go-iota-enum
  - id: c3
    type: single
    prompt: "Relay charge un job depuis une ligne SQL où la colonne status est vide : le champ Status de la struct garde sa valeur zéro. Quelle déclaration évite qu'un tel job soit pris pour un job en attente et relancé ?"
    choices:
      - "const ( Queued Status = iota; Running; Done )"
      - "const ( Unknown Status = iota; Queued; Running; Done ), en traitant Unknown comme une erreur"
      - "const ( Queued Status = 1; Running = 1; Done = 1 )"
      - "Aucune : Go interdit les valeurs zéro dans une énumération"
    answer: 1
    explanation: "La valeur zéro d'un int est 0. Si 0 veut dire Queued, un champ jamais rempli ressemble à un vrai statut. En réservant 0 à Unknown (ou en partant de iota + 1), un statut absent se repère et se refuse."
    concept: go-iota-zero-invalid
  - id: c4
    type: code-output
    prompt: "Des drapeaux de bits. Qu'affiche ce code ?"
    code: |
      const (
      	Read = 1 << iota
      	Write
      	Exec
      )
      perm := Read | Exec
      fmt.Println(perm, perm&Write != 0, perm&Exec != 0)
    answer: "5 false true"
    explanation: "1 << iota donne 1, 2, 4. Read | Exec vaut 1 | 4 = 5 (binaire 101). perm & Write vaut 0, perm & Exec vaut 4."
    concept: go-bit-flags
---

## Pourquoi c'est important

Relay stocke le statut de chaque job dans une struct : `Status int`, avec `0` pour « en attente », `1` pour « en cours », `2` pour « terminé ». Un jour, une migration ajoute des jobs importés d'un autre système, dont la colonne de statut est vide. En Go, un champ jamais rempli vaut sa **valeur zéro**, ici `0` : tous ces jobs importés passent pour « en attente », et Relay les exécute. Certains l'avaient déjà été. Deux emails de facturation partent.

Rien n'a planté et le compilateur n'a rien dit, parce qu'un `int` accepte tout. Cette leçon montre deux outils qui rendent ce bug visible : les **types déclarés**, qui donnent un sens à un nombre, et **iota**, qui numérote les constantes d'une énumération, à condition de réserver le zéro.

## Un type, c'est de la documentation que le compilateur lit

Tu as déjà déclaré des structs. On peut aussi déclarer un type à partir d'un type simple :

```go
type Celsius float64
type Fahrenheit float64
```

`Celsius` et `Fahrenheit` ont le même **type sous-jacent** (`float64`) : même représentation en mémoire, mêmes opérations. Mais ce sont deux types différents, et le compilateur refuse de les mélanger :

```go
var x Celsius = 20
var f Fahrenheit = 68
_ = x < f // invalid operation: x < f (mismatched types Celsius and Fahrenheit)
```

Le nom du type dit **ce que représente** la valeur, pas seulement comment elle est stockée. Une fonction `func Notify(delay time.Duration)` documente son unité ; `func Notify(delay int)` oblige à lire le code pour savoir s'il s'agit de secondes ou de millisecondes. C'est exactement ce que fait la bibliothèque standard : `time.Duration` est déclaré `type Duration int64`.

## Un type déclaré n'hérite de rien

Déclarer `type Temp Celsius` crée un **nouveau** type, avec le même type sous-jacent, mais **sans aucune méthode** de `Celsius`. Ce n'est pas de l'héritage : `Temp` n'est pas une sorte de `Celsius`, et une variable `Celsius` ne peut pas recevoir un `Temp`. Pour passer de l'un à l'autre, on **convertit** : `Celsius(t)`. La conversion est gratuite : les deux types ont la même représentation, il n'y a rien à recopier ni à transformer.

Une exception rend ces types agréables à utiliser : une **constante non typée** (un littéral comme `50`, ou une constante déclarée sans type) s'affecte à n'importe quel type compatible, sans conversion.

::checkpoint{id="c1"}

## iota : numéroter les constantes

Go n'a pas de mot-clé `enum`. À la place, on déclare un type et un bloc de constantes de ce type, numérotées par **iota** :

```go
type Status int

const (
	Unknown Status = iota // 0
	Queued                // 1
	Running               // 2
	Done                  // 3
)
```

Deux règles suffisent pour tout comprendre :

1. Dans un bloc `const`, `iota` vaut le **numéro de la ligne**, en partant de 0. Il repart de 0 dans chaque nouveau bloc.
2. Une ligne **sans expression** répète l'expression (et le type) de la ligne précédente, avec le nouveau `iota`.

`Queued` est donc `Status = iota` évalué avec `iota = 1`. On peut utiliser `iota` dans une expression (`iota + 1`, `1 << iota`), et sauter un numéro avec `_`.

::checkpoint{id="c2"}

## Le zéro doit être invalide

Le scénario du début vient d'une règle simple : **toute variable Go non initialisée vaut la valeur zéro de son type**. Un champ `Status` jamais rempli, une clé absente d'une map, un JSON sans le champ : tous donnent `0`. Si `0` est un statut légitime, ces cas sont invisibles.

Deux façons de s'en protéger :

- commencer le bloc par une constante qui veut dire « pas renseigné » (`Unknown Status = iota`), et la refuser là où un vrai statut est requis ;
- commencer à `iota + 1`, pour qu'aucune constante ne vaille 0.

::checkpoint{id="c3"}

**Quand ne pas utiliser iota.** iota convient aux valeurs **internes** : leur nombre n'a pas d'importance, seul leur nom compte. Si la valeur est **stockée** (en base, dans un fichier, dans un message envoyé à un autre service) ou **imposée de l'extérieur** (un code HTTP, une valeur fixée par une spécification), écris-la explicitement. Avec iota, insérer une constante au milieu du bloc décale silencieusement toutes les suivantes : `Done`, enregistré `3` en base hier, devient `4` aujourd'hui. Pour une valeur stockée, un type chaîne est souvent plus sûr encore : `type Plan string` avec `Free Plan = "free"`, lisible en base et insensible à l'ordre.

## Des drapeaux avec 1 << iota

Quand plusieurs options peuvent être vraies **en même temps** (des permissions, des options d'affichage), on donne à chaque constante son propre bit : `1 << iota` vaut 1, 2, 4, 8… (`<<` décale les bits vers la gauche : `1 << 2` vaut `100` en binaire, soit 4). On **combine** avec `|` (ou bit à bit) et on **teste** avec `&` (et bit à bit) :

::checkpoint{id="c4"}

## Afficher une énumération : la méthode String

`fmt.Println(Running)` affiche `2`, ce qui ne dit rien dans un log. Si le type a une méthode `String() string`, `fmt` l'appelle à la place :

```go
func (s Status) String() string {
	switch s {
	case Queued:
		return "queued"
	case Running:
		return "running"
	case Done:
		return "done"
	}
	return fmt.Sprintf("Status(%d)", int(s))
}
```

Un type qui a cette méthode satisfait l'interface `fmt.Stringer` de la bibliothèque standard ; tu verras en leçon 4 comment `fmt` le détecte. Deux détails :

- prévois le cas **hors liste** (`Status(42)`) : une conversion `Status(n)` accepte n'importe quel entier ;
- dans `String`, ne passe **jamais** `s` lui-même à `fmt` avec `%v` ou `%s` : `fmt` rappellerait `String`, qui rappellerait `fmt`… jusqu'au débordement de pile (`fatal error: stack overflow`). Convertis d'abord vers le type sous-jacent : `int(s)`. `go vet` détecte ce piège : « fmt.Sprintf format %v with arg s causes recursive String method call ».

Sur un gros projet, on génère ces méthodes avec l'outil [stringer](https://pkg.go.dev/golang.org/x/tools/cmd/stringer) et `go generate` (module 9).

> **Sous le capot :** une constante n'existe qu'à la compilation. Elle n'a pas d'adresse (`&Debug` est refusé : « cannot take address of Debug (constant 1 of int type Level) ») et le compilateur recopie sa valeur partout où elle sert : un bloc iota ne coûte rien à l'exécution. Les conversions entre types de même type sous-jacent ne génèrent aucune instruction. Côté affichage, `fmt` cherche la méthode `String` au moment de l'appel, avec un *type switch* (leçon 5) dans `handleMethods` de `fmt/print.go` ; il protège cet appel par un `defer` qui rattrape une panique. Un `String()` qui indexe un tableau avec une valeur hors bornes ne fait donc pas planter `fmt.Println(Category(5))`, qui affiche `%!v(PANIC=String method: runtime error: index out of range [5] with length 3)`, alors qu'un appel direct à `Category(5).String()` panique. Vérifié avec Go 1.27.

> **Si tu viens de Java/Groovy :** un `enum` Java est une classe : chaque constante est un objet, avec ses champs, ses méthodes, `values()` et `valueOf()`, et le compilateur garantit qu'une variable de ce type ne contient qu'une des constantes (ou `null`). En Go, une énumération n'est qu'un entier nommé : rien n'empêche `Status(42)`, il n'y a pas de `values()`, et `valueOf` s'écrit à la main (`ParseStatus`, dans le TP). En échange, c'est un simple `int` : gratuit à copier, comparable avec `==`, utilisable comme clé de map. L'équivalent du `toString()` est `String()`.

> **Dans Laravel Go :** la documentation utilise les trois formes de cette leçon. Une énumération interne part de `iota + 1` (`Production Environment = iota + 1` dans [Console](https://laravel.com/go/docs/console)). Une valeur stockée en base est un type chaîne : `type Plan string` avec `Free Plan = "free"`, lu et écrit comme du texte « sans méthode supplémentaire » ([Models](https://laravel.com/go/docs/models)). Et une énumération passée dans une URL reçoit une méthode `String` qui renvoie le texte à placer dans l'URL ([URL Generation](https://laravel.com/go/docs/urls)) ; l'exemple indexe un tableau, pratique mais à protéger contre une valeur hors liste. Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Une valeur zéro qui a un sens métier** : un champ oublié se fait passer pour une vraie valeur.
- **iota pour une valeur stockée ou imposée** : insérer une constante décale toutes les suivantes.
- **Croire qu'un type déclaré hérite des méthodes** : `type Temp Celsius` repart de zéro.
- **Mélanger deux unités** avec le même type sous-jacent sans types distincts : le compilateur ne peut pas aider.
- **`fmt.Sprintf("%v", s)` dans `String()`** : récursion infinie.
- **Un `String()` qui suppose une valeur valide** : `Status(42)` existe.

## À retenir

- `type X Y` crée un nouveau type, de même représentation que `Y`, sans ses méthodes ; on passe de l'un à l'autre par conversion.
- Un type nommé documente l'intention et empêche les mélanges.
- `iota` numérote les lignes d'un bloc `const` ; une ligne sans expression répète la précédente.
- La valeur zéro d'une énumération doit vouloir dire « pas renseigné ».
- `1 << iota` pour des drapeaux combinables ; valeurs explicites (ou chaînes) pour ce qui est stocké.
- `String()` rend une énumération lisible ; convertis en `int` avant de la formater.

## Pour aller plus loin

- [Effective Go : constantes et iota](https://go.dev/doc/effective_go#constants)
- [La spécification : iota](https://go.dev/ref/spec#Iota)
- [Go by Example : énumérations](https://gobyexample.com/enums)
- [Uber Go Style Guide : commencer les énumérations à un](https://github.com/uber-go/guide/blob/master/style.md#start-enums-at-one)
- [L'outil stringer](https://pkg.go.dev/golang.org/x/tools/cmd/stringer) et [l'article du blog Go sur go generate](https://go.dev/blog/generate)

> **Source :** *Learning Go*, 2e éd., chapitre 7, pages 174 à 178.
