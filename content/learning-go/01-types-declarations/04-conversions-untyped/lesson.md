---
id: go-ch01-l04
title: "Conversions explicites et littéraux non typés"
source: { chapter: 2, pages: "50-52" }
duration_min: 20
concepts:
  - id: go-explicit-conversion
    label: "Conversions de type toujours explicites"
  - id: go-untyped-literals
    label: "Les littéraux et constantes ne sont pas typés"
glossary:
  - term: "conversion de type"
    definition: "Écriture T(x) qui produit une valeur de type T à partir de x. Go n'en fait jamais d'implicite entre types distincts."
  - term: "promotion automatique"
    definition: "Conversion silencieuse d'un type numérique vers un autre dans une expression (pratique courante en C ou Java, absente de Go)."
  - term: "troncature"
    definition: "Perte de la partie décimale ou des bits de poids fort lors d'une conversion vers un type plus petit."
  - term: "type par défaut"
    definition: "Type qu'un littéral prend quand rien ne précise celui qu'on veut : int, float64, rune ou string."
visuals: [go-ch01-untyped-constants]
labs: [go-ch01-l04-lab-convert]
xp: 25
checkpoints:
- id: c1
  type: code-output
  prompt: Un flottant converti en entier, puis un int trop grand converti en byte. Qu'affiche ce programme ?
  code: |
    f := 3.99
    fmt.Println(int(f), int(-f))
    big := 300
    fmt.Println(byte(big))
  answer: |-
    3 -3
    44
  explanation: 'Convertir un flottant en entier tronque vers zéro, sans arrondir. Convertir un entier vers un type plus petit garde les bits du bas : 300 - 256 = 44, sans erreur.'
  concept: go-explicit-conversion
- id: c2
  type: code-output
  prompt: Deux façons de « transformer 65 en string ». Qu'affiche ce programme ?
  code: |
    fmt.Println(string(rune(65)), strconv.Itoa(65))
  answer: A 65
  explanation: string(rune(65)) donne le caractère de code 65, A. Pour le texte d'un nombre, c'est strconv.Itoa (ou fmt.Sprint). go vet signale string(i) sur un entier, justement pour cette confusion.
  concept: go-explicit-conversion
- id: c3
  type: single
  prompt: Lequel de ces fragments compile ?
  choices:
  - '`var a int = 1` puis `var b float64 = a`'
  - '`const c = 1` puis `var d float64 = c`'
  - '`var e int8 = 200`'
  - '`x := 2.5` puis `var y int = x`'
  answer: 1
  explanation: 'c est une constante non typée : elle prend le type de la variable qui la reçoit, ici float64. Les deux variables typées demandent une conversion explicite, et 200 ne tient pas dans un int8 : le compilateur refuse.'
  concept: go-untyped-literals
---

## Pourquoi c'est important

Beaucoup de langages convertissent les nombres tout seuls (« promotion automatique ») : `int + float` donne un `float`, `byte + int` donne un `int`. C'est confortable… jusqu'au jour où les règles produisent un résultat que personne n'attendait. Go a fait le choix inverse : **rien n'est converti sans que tu l'écrives**. Tu perds quelques mots de plus, tu gagnes un code dont le comportement se lit.

## Toute conversion est explicite

```go
var x int = 10
var y float64 = 30.2

sum1 := float64(x) + y   // 40.2 : on convertit x en float64
sum2 := x + int(y)       // 40   : on convertit y en int, la partie décimale disparaît
```

`x + y` ne compile pas : `invalid operation: mismatched types int and float64`. Même règle entre entiers de tailles différentes :

```go
var count int = 10
var small byte = 100
total := count + int(small)   // il faut choisir un côté
```

### Ce qui se passe à la conversion

- **Flottant → entier** : la partie décimale est supprimée, en **tronquant vers zéro**. `int(-2.7)` vaut `-2`, pas `-3`. Pour arrondir, utilise `math.Round`, `math.Floor` ou `math.Ceil` d'abord.
- **Entier → entier plus petit** : seuls les bits de poids faible sont conservés, sans erreur. `byte(300)` appliqué à une *variable* vaut `44` (300 modulo 256).
- **Entier → flottant** : exact jusqu'à 2⁵³ pour un `float64`, au-delà il peut perdre des chiffres.

```go
n := 300
fmt.Println(byte(n))        // 44 : conversion à l'exécution, pas d'erreur
fmt.Println(byte(300))      // erreur de compilation : la constante déborde
```

> **Habitude pro.** Quand une conversion peut perdre de l'information et que la valeur vient de l'extérieur (fichier, réseau, utilisateur), **vérifie la plage avant de convertir**. C'est exactement le travail du TP de cette leçon.

::checkpoint{id="c1"}


### Pas de conversion vers `bool`

Aucun type ne se convertit en `bool`, ni implicitement ni avec `bool(x)`. On écrit une comparaison : `n != 0`, `s == ""`, `p != nil`.

### Les pièges de string

`string(65)` ne produit pas `"65"` mais `"A"` : un entier converti en string est interprété comme un point de code. `go vet` te prévient. Pour afficher un nombre, utilise `strconv.Itoa` ou `fmt.Sprint`.

::checkpoint{id="c2"}


## Les littéraux sont non typés

Pourtant, ceci compile sans aucune conversion :

```go
var f float64 = 10        // le littéral 10 devient un float64
var y float64 = 200.3 * 5 // 5 est un littéral : pas de conversion à écrire
```

Un **littéral** (et, on le verra, une constante non typée) n'a pas de type propre : il prend celui que le contexte demande, tant que la valeur y tient.

```go
var b byte = 100     // OK : 100 tient dans un byte
var i int8 = 200     // erreur : 200 déborde int8
var s string = 65    // erreur : un nombre n'est pas une string
var n int = 3.5      // erreur : 3.5 n'est pas un entier
```

::visual{id="go-ch01-untyped-constants"}

Quand rien ne précise le type, le littéral prend son **type par défaut** :

| Littéral | Type par défaut |
|---|---|
| `42` | `int` |
| `3.14` | `float64` |
| `'x'` | `rune` |
| `"go"` | `string` |

C'est aussi pour ça que `7 / 2` vaut `3` (deux littéraux entiers, division entière) et `7 / 2.0` vaut `3.5` (un des deux est un flottant).

::checkpoint{id="c3"}


> **Sous le capot :** le compilateur calcule les constantes non typées en **précision arbitraire** (la spécification exige au moins 256 bits pour les entiers). `const big = 1 << 100` est donc permis, et `big >> 98` vaut 4, qui tient dans un `int`. L'erreur n'arrive qu'au moment de ranger la valeur dans une variable : `var x int = big` est refusé avec `cannot use big (untyped int constant 1267650600228229401496703205376) as int value in variable declaration (overflows)`. C'est aussi pourquoi `0.1 + 0.2 == 0.3` est vrai entre constantes, et faux entre variables `float64`.


> **Si tu viens de Java/Groovy.** Java élargit tout seul `int` vers `long` ou `double` ; Go ne convertit **jamais** implicitement, même de `int32` vers `int64`. `T(v)` est une conversion de valeur, pas un cast d'objet : elle crée une nouvelle valeur. Et `string(65)` donne `"A"`, comme `(char) 65` en Java : pour obtenir `"65"`, il faut `strconv.Itoa`, l'équivalent d'`Integer.toString`.


## Pièges fréquents

- **Convertir sans vérifier la plage.** `int8(n)` sur une valeur inconnue fait le tour en silence.
- **Oublier de convertir avant de diviser.** `float64(total / count)` tronque *avant* de convertir ; écris `float64(total) / float64(count)`.
- **`string(n)` pour afficher un entier.** Utilise `strconv.Itoa(n)`.
- **Croire qu'un littéral a un type.** `x := 10` donne un `int` parce que `int` est le type par défaut, pas parce que `10` était un `int`.

## À retenir

- Go ne convertit jamais deux types différents tout seul : écris `T(x)`.
- Flottant → entier tronque vers zéro ; entier → plus petit entier garde les bits de poids faible, sans erreur.
- Rien ne se convertit en `bool` : on écrit une comparaison.
- Les littéraux n'ont pas de type : ils s'adaptent à leur contexte et retombent sur `int`, `float64`, `rune` ou `string` par défaut.

## Pour aller plus loin

- [Constants](https://go.dev/blog/constants) : l'article de Rob Pike sur les constantes non typées et leur type par défaut.
- [La spécification : Conversions](https://go.dev/ref/spec#Conversions) : toutes les conversions permises et leurs règles.
