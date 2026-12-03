---
id: go-ch00-l03
title: "go vet, Makefile et compatibilité"
source: { chapter: 1, pages: "31-38" }
duration_min: 20
concepts:
  - id: go-vet-printf
    label: "go vet attrape les bugs que le compilateur laisse passer"
  - id: go-fmt-print-spacing
    label: "Print, Sprint et Println : qui ajoute des espaces, et où"
  - id: go-vet-analyzers
    label: "vet est un ensemble d'analyseurs qui lisent le code typé"
  - id: go-makefile-targets
    label: "Un Makefile enchaîne fmt, vet et build"
  - id: go-compat-promise
    label: "La promesse de compatibilité Go 1"
glossary:
  - term: "go vet"
    definition: "Analyseur fourni avec Go : il signale du code valide mais très probablement faux (format Printf incohérent, copie d'un verrou…)."
  - term: "verbe de format"
    definition: "Un marqueur comme %s, %d ou %v dans une chaîne de format, remplacé par une valeur."
  - term: "cible (target)"
    definition: "Une opération nommée d'un Makefile, avec ses dépendances et ses commandes."
  - term: ".PHONY"
    definition: "Déclare des cibles qui ne correspondent à aucun fichier, pour que make les exécute toujours."
  - term: "promesse de compatibilité Go 1"
    definition: "Engagement de l'équipe Go : pas de changement cassant du langage ni de la bibliothèque standard dans les versions 1.x, sauf bug ou faille de sécurité."
visuals: [go-ch00-make-pipeline]
labs: [go-ch00-l03-lab-vet-fix, go-ch00-l03-lab-lying-version]
xp: 25
checkpoints:
- id: c1
  type: code-output
  prompt: Un Printf avec deux verbes et une seule valeur. Qu'affiche ce programme ?
  code: |
    name := "Ada"
    fmt.Printf("Bonjour, %s ! Tu as %d messages.\n", name)
  answer: Bonjour, Ada ! Tu as %!d(MISSING) messages.
  explanation: 'fmt ne plante pas : il remplace le verbe sans valeur par un marqueur %!d(MISSING). Le programme compile et tourne ; seul go vet (ou go test, qui en lance une partie) signale l''erreur avant l''exécution.'
  concept: go-vet-printf
- id: c2
  type: code-output
  prompt: Trois façons de coller des valeurs. Qu'affiche ce programme ?
  code: |
    fmt.Println(fmt.Sprint("relay", "v1", "ok"))
    fmt.Println(fmt.Sprint("a", 1, 2, "b"))
    fmt.Print(fmt.Sprintln("relay", "v1"))
  answer: |-
    relayv1ok
    a1 2b
    relay v1
  explanation: Sprint n'ajoute un espace qu'entre deux valeurs qui ne sont pas des strings (entre 1 et 2) ; Sprintln en met toujours un, et termine par un retour à la ligne. vet ne vérifie pas ces espaces.
  concept: go-fmt-print-spacing
- id: c3
  type: single
  prompt: 'Avec le Makefile de la leçon (`build: vet`, `vet: fmt`), `go vet` trouve une erreur. Que fait `make` ?'
  choices:
  - Il lance fmt, vet, puis build malgré l'erreur
  - 'Il lance fmt, puis vet, qui échoue : il s''arrête, build n''est jamais lancé'
  - Il lance build d'abord, puis vet
  - Il ignore vet, qui n'est qu'un avertissement
  answer: 1
  explanation: make remonte les dépendances (build → vet → fmt), les exécute dans l'ordre, et s'arrête à la première commande qui renvoie un code d'erreur.
  concept: go-makefile-targets
---

## Pourquoi c'est important

Le compilateur Go est strict sur la syntaxe et les types, mais il ne lit pas tes intentions. Un `Printf` avec un verbe sans valeur compile très bien, et affiche n'importe quoi en production. Les développeurs Go s'appuient donc sur une routine courte : **formater, analyser, compiler**, toujours dans cet ordre, avec la même commande pour tout le monde.

## `go vet` : le code valide mais faux

```go
func main() {
	name := "Ada"
	fmt.Printf("Bonjour, %s ! Tu as %d messages.\n", name)
}
```

Ce programme compile et s'exécute. Il affiche `Bonjour, Ada ! Tu as %!d(MISSING) messages.` : `fmt` ne plante pas, il insère un marqueur d'erreur dans le texte. `go vet` voit le problème avant l'exécution :

```bash
$ go vet ./...
./main.go:5:2: fmt.Printf format %d reads arg #2, but call has 1 arg
```

Les erreurs de format sont les plus courantes, mais vet vérifie d'autres choses : un verbe qui ne correspond pas au type (`%d` avec une string), `Println` qui reçoit un `%` (seules les fonctions en `f` comprennent les verbes), un verrou copié par valeur, une comparaison de fonction avec `nil` toujours vraie…

> **Au-delà du livre.** `go test` lance automatiquement une partie de vet (dont la vérification de `Printf`) avant d'exécuter les tests. Si vet trouve un problème, les tests ne tournent même pas : c'est ce qui se passe dans le TP de cette leçon. Pour aller plus loin que vet, les équipes ajoutent `staticcheck` ou `golangci-lint`, vus au module Outillage.

Petit mémo des verbes de `fmt` :

| Verbe | Pour | Exemple |
|---|---|---|
| `%v` | n'importe quelle valeur, format par défaut | `[1 2 3]` |
| `%d` | entier | `42` |
| `%s` | string | `Ada` |
| `%q` | string entre guillemets, échappée | `"Ada"` |
| `%f`, `%.2f` | flottant | `3.14` |
| `%T` | le type de la valeur | `[]int` |
| `%%` | un `%` littéral | `%` |

::checkpoint{id="c1"}


### `Print`, `Sprint`, `Println` : la règle des espaces

Les fonctions sans `f` n'ont pas de format, mais elles ont une règle d'espacement qu'il faut connaître, car **vet ne la vérifie pas** :

- `Println` / `Sprintln` mettent **toujours** un espace entre deux valeurs, et un retour à la ligne à la fin ;
- `Print` / `Sprint` ajoutent un espace entre deux valeurs **seulement si aucune des deux n'est une string**.

```go
fmt.Sprint("relay", "v1", "ok") // "relayv1ok" : trois strings, aucun espace
fmt.Sprint("a", 1, 2, "b")      // "a1 2b"     : un espace seulement entre 1 et 2
fmt.Sprintln("relay", "v1")     // "relay v1\n"
```

`Sprint` sert à coller des morceaux. Pour une phrase avec une présentation précise, utilise `Sprintf` : le format montre exactement le résultat.

::checkpoint{id="c2"}


## Automatiser : un Makefile

Un IDE aide, mais il ne s'automatise pas. Pour que chaque développeur et la CI fassent **exactement les mêmes étapes**, on les écrit dans un fichier. Dans l'écosystème Go, c'est souvent un `Makefile` :

```make
.DEFAULT_GOAL := build
.PHONY: fmt vet build

fmt:
	go fmt ./...

vet: fmt
	go vet ./...

build: vet
	go build
```

- Chaque bloc est une **cible**. Ce qui suit les deux-points est la liste des cibles à exécuter **avant**.
- `.DEFAULT_GOAL` choisit la cible lancée par un simple `make`.
- `.PHONY` dit à make que ces cibles ne sont pas des fichiers : sans lui, un dossier nommé `build` empêcherait la cible de s'exécuter.

Quand tu tapes `make`, make remonte les dépendances (build a besoin de vet, qui a besoin de fmt), puis les exécute dans l'ordre. Si une étape échoue, il s'arrête : un code qui ne passe pas vet n'est jamais compilé.

::visual{id="go-ch00-make-pipeline"}

Ajouter une cible est simple. Par exemple, pour supprimer le binaire :

```make
clean:
	rm -f hello_world
```

N'oublie pas d'ajouter `clean` à la ligne `.PHONY`.

::checkpoint{id="c3"}


## La promesse de compatibilité Go 1

Une nouvelle version de Go sort environ tous les six mois. L'équipe Go s'est engagée à ne **pas casser** le langage ni la bibliothèque standard dans les versions 1.x, sauf pour corriger un bug ou une faille. Russ Cox voit dans ce choix la décision de conception la plus importante de Go 1. En pratique, un code écrit pour Go 1.0 compile encore aujourd'hui.

Deux nuances :

- La promesse ne couvre **pas** l'outil `go` lui-même : ses options et son comportement ont déjà changé.
- Comme un programme Go est un binaire autonome, mettre à jour Go sur ta machine ne change rien aux programmes déjà déployés. Plusieurs binaires compilés avec des versions différentes peuvent tourner côte à côte.

> **Au-delà du livre.** Depuis Go 1.21, la ligne `go` de `go.mod` est une exigence stricte : un Go plus ancien refuse de compiler le module, ou télécharge la bonne version (`toolchain`). Et quand un changement de comportement est inévitable (comme la portée des variables de boucle `for` en 1.22), il ne s'applique qu'aux modules qui déclarent la nouvelle version.

## Sous le capot : comment vet lit un `Printf`

`go vet` n'est pas un seul programme qui cherche des motifs dans le texte. C'est un **pilote** qui fait tourner une liste d'**analyseurs** indépendants : 35 avec Go 1.27 (`go tool vet help` les liste). Chacun reçoit le code de chaque package déjà **parsé et typé** : l'AST de la leçon 2, plus les types calculés par `go/types`. C'est pour ça que l'analyseur `printf` sait que `ms` est un `int` quand tu écris `%s`. Il ne devine pas, il lit le type que le compilateur aurait calculé.

Le plus malin est la détection des **fonctions relais**. Si tu écris ton propre helper :

```go
func logf(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}
```

l'analyseur remarque que `logf` transmet `format` et `args...` à une fonction de la famille `Printf`. Il marque alors `logf` elle-même comme « de type printf », et vérifie **ses** appels : `logf("%d items", "x")` est signalé. Cette marque (un *fact*, dans le vocabulaire des analyseurs) est enregistrée avec le package. Elle suit donc ton helper dans tous les packages qui l'importent. Et si le relais oublie les trois points (`fmt.Sprintf(format, args)`), vet le signale aussi : `missing ... in args forwarded to printf-like function`.

Pourquoi `go test` ne lance-t-il qu'une partie de vet ? Parce qu'un test qui ne s'exécute pas à cause d'un faux positif serait insupportable. `go test` garde donc les analyseurs **sans faux positifs connus** : atomic, bools, buildtag, directive, errorsas, ifaceassert, nilfunc, printf, stdversion, stringintconv et tests (liste de `go help test`). `go vet ./...` lance tout, `go test -vet=off` ne lance rien.

> **Ce que vet ne verra jamais.** Il vérifie que le format est **cohérent** avec les valeurs, pas qu'il est **juste**. Deux strings passées dans le mauvais ordre, ou un `Sprint` qui colle les mots, passent sans un mot. Le TP de débogage de cette leçon en contient.

> **Si tu viens de Java/Groovy.** `go vet` joue le rôle des inspections d'IntelliJ ou de SpotBugs, mais il est livré avec Go et tourne tout seul dans `go test`. En Groovy, une GString `"Tu as ${n} messages"` ne peut pas oublier sa valeur ; en Go, `Printf` sépare le format des valeurs, comme `String.format` en Java, d'où l'intérêt de vet. Et pas de Gradle : un Makefile de dix lignes suffit, car `go build` sait déjà trouver les dépendances et l'ordre de compilation.


## Pièges fréquents

- **Ignorer vet parce que « ça compile »** : la compilation ne prouve pas que le format est correct.
- **Indenter un Makefile avec des espaces** : les commandes d'une cible doivent commencer par une **tabulation**, sinon `missing separator`.
- **Oublier `.PHONY`** : le jour où un fichier porte le nom d'une cible, make répond `is up to date` et ne fait rien.
- **Utiliser `Println` avec des `%`** : seules `Printf`, `Sprintf`, `Errorf`… interprètent les verbes.
- **Croire que vet a tout vérifié** : `Sprint("relay", version)` donne `relayv1.4.2`, et vet ne dit rien.
- **Coller du code sensible dans le Go Playground** : il tourne sur les serveurs de Google, et un lien partagé est public.

## À retenir

- `go vet ./...` trouve le code valide mais faux, à commencer par les formats `Printf` incohérents. `go test` en lance une partie automatiquement.
- `Print`/`Sprint` n'ajoutent un espace qu'entre deux valeurs qui ne sont pas des strings ; `Println` en met toujours.
- vet fait tourner des analyseurs sur le code typé. Il repère tes propres fonctions relais de `Printf`, mais pas un format cohérent qui produit un résultat faux.
- Un Makefile fixe l'ordre fmt → vet → build pour tout le monde. Une étape qui échoue arrête la suite.
- Indentation des Makefiles : des tabulations, et `.PHONY` pour les cibles qui ne sont pas des fichiers.
- Go 1.x ne casse pas ton code : langage et bibliothèque standard restent compatibles, l'outil `go` non.

## Pour aller plus loin

- [La documentation de go vet](https://pkg.go.dev/cmd/vet) : la liste des analyseurs et ce que chacun vérifie.
- [Go by Example : String Formatting](https://gobyexample.com/string-formatting) : tous les verbes de fmt, avec leur sortie.
- [Go 1 and the Future of Go Programs](https://go.dev/doc/go1compat) : le texte de la promesse de compatibilité.
