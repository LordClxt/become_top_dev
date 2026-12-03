---
id: go-ch09-l03
title: "Dépendances et versions : go get, go.sum et la sélection de version minimale"
source: { chapter: 10, pages: "264-285" }
duration_min: 50
concepts:
  - id: go-third-party
    label: "On importe un module tiers par son chemin ; go get l'ajoute au go.mod (require, avec // indirect pour les dépendances de dépendances) et go.sum garde l'empreinte de chaque module, vérifiée à chaque téléchargement ; go mod tidy synchronise les deux fichiers avec le code"
  - id: go-semver
    label: "Les versions suivent SemVer : vMAJEUR.MINEUR.CORRECTIF ; le correctif répare, la mineure ajoute sans casser, la majeure casse ; une pré-version (v1.4.0-beta1) précède la version finale et n'est jamais choisie sans être demandée"
  - id: go-mvs
    label: "La sélection de version minimale retient, pour chaque module, la plus haute des versions demandées par tous les go.mod du graphe : ni la dernière publiée, ni plusieurs versions à la fois"
  - id: go-semantic-import-versioning
    label: "Une version majeure à partir de v2 change le chemin du module, qui finit par /vN : v1 et v2 sont deux modules différents, qu'un programme peut importer en même temps"
  - id: go-exclude-retract
    label: "replace redirige un module vers un fork ou un répertoire ; exclude empêche ton module d'utiliser une version d'un autre ; retract, dans ton propre go.mod, retire une de tes versions publiées"
  - id: go-workspace
    label: "Un fichier go.work (go work init, go work use) fait utiliser des copies locales de modules à la place des versions publiées ; il reste sur ta machine et ne se commite pas"
  - id: go-module-proxy
    label: "go get passe par un proxy (proxy.golang.org) qui garde une copie de chaque version, et vérifie les empreintes auprès d'une base de sommes de contrôle ; GOPROXY change de proxy, GOPRIVATE contourne les deux pour les dépôts privés"
glossary:
  - term: "go.sum"
    definition: "Fichier qui contient l'empreinte (hash) de chaque version de module utilisée et de son go.mod. Un module téléchargé dont l'empreinte diffère est refusé."
  - term: "dépendance indirecte"
    definition: "Module qui n'est importé par aucun de tes packages, mais dont une de tes dépendances a besoin. Le go.mod la marque avec // indirect."
  - term: "pseudo-version"
    definition: "Version fabriquée par Go pour un commit sans étiquette, par exemple v0.0.0-20220918024742-1835a89362c9 (date et début du hash du commit)."
  - term: "liste de construction"
    definition: "La liste des modules et versions effectivement compilés, affichée par go list -m all."
visuals: [go-ch09-mvs]
labs: [go-ch09-l03-lab-mvs-resolver]
xp: 50
checkpoints:
  - id: c1
    type: single
    prompt: "Ton module dépend de a, b et c. Leurs go.mod demandent d en v1.1.0, v1.2.3 et v1.2.0. La version v1.3.0 de d est publiée. Que retient `go list -m all` ?"
    choices:
      - "d v1.3.0 : Go prend toujours la dernière version publiée"
      - "d v1.1.0 : la plus petite version demandée"
      - "d v1.2.3 : la plus haute des versions demandées, qui les satisfait toutes"
      - "Trois copies de d, une par module"
    answer: 2
    explanation: "Vérifié avec Go 1.27 et un proxy local : d v1.2.3. Chaque go.mod dit « au moins cette version » ; v1.2.3 est la plus petite qui satisfait tout le monde. v1.3.0 n'est demandée par personne, et Go ne compile jamais deux versions mineures du même module."
    concept: go-mvs
  - id: c2
    type: single
    prompt: "Toujours avec a, b et c. Tu lances `go get example.com/d@v1.1.0` pour revenir à une version plus ancienne. Que fait Go ?"
    choices:
      - "Il refuse : b et c demandent plus"
      - "Il descend d en v1.1.0 et retire b et c du go.mod, puisque leurs versions exigent mieux que v1.1.0 ; ton code qui les importe ne compile plus"
      - "Il descend d, et b et c utilisent v1.1.0 malgré leur go.mod"
      - "Il ne change rien"
    answer: 1
    explanation: "Vérifié avec Go 1.27 : « go: removed example.com/b v1.0.0 », « go: removed example.com/c v1.0.0 », « go: downgraded example.com/d v1.2.3 => v1.1.0 ». Pour respecter « au moins », Go descend aussi les modules qui demandent plus, et faute de version plus ancienne, les retire."
    concept: go-mvs
  - id: c3
    type: single
    prompt: "simpletax publie une version qui casse son API. Quel chemin d'import utilise un programme qui veut cette nouvelle version ?"
    choices:
      - "github.com/learning-go-book-2e/simpletax, en changeant seulement la version dans go.mod"
      - "github.com/learning-go-book-2e/simpletax/v2"
      - "github.com/learning-go-book-2e/simpletax@v2"
      - "github.com/learning-go-book-2e/v2/simpletax"
    answer: 1
    explanation: "Règle d'import sémantique : à partir de v2, le chemin finit par /vN. v1 et v2 sont deux modules distincts ; le livre montre un go.mod qui requiert les deux en même temps."
    concept: go-semantic-import-versioning
  - id: c4
    type: single
    prompt: "Tu as publié v1.5.0 de ta bibliothèque avec un bug grave. Que mets-tu dans ton go.mod, avant de publier v1.5.1 ?"
    choices:
      - "exclude ton/module v1.5.0"
      - "retract v1.5.0 // perd des données"
      - "replace ton/module v1.5.0 => ton/module v1.5.1"
      - "Rien : supprimer l'étiquette v1.5.0 du dépôt suffit"
    answer: 1
    explanation: "retract retire une de **tes** versions : go get et go mod tidy ne la choisissent plus, et @latest l'ignore. exclude sert à ne pas utiliser la version d'un **autre** module. Supprimer l'étiquette ne sert à rien : le proxy garde déjà une copie."
    concept: go-exclude-retract
  - id: c5
    type: single
    prompt: "Tu modifies en même temps l'application relay et la bibliothèque relay-sdk, qui n'est pas encore publiée. Que fais-tu ?"
    choices:
      - "Ajouter `replace github.com/acme/relay-sdk => ../relay-sdk` dans le go.mod de relay et le commiter"
      - "Créer un go.work avec `go work init ./relay` et `go work use ./relay-sdk`, et ne pas le commiter"
      - "Copier le code de relay-sdk dans relay"
      - "Publier une version de relay-sdk à chaque modification"
    answer: 1
    explanation: "Le livre déconseille les replace vers un répertoire local : on oublie de les retirer, et le module ne compile plus chez les autres. Le go.work fait le même travail sur ta machine seulement."
    concept: go-workspace
---

## Pourquoi c'est important

Relay utilise une bibliothèque de calcul de taxes. Après une mise à jour, une commande en production affiche `unknown zip: 12345`, alors que tout marchait la veille. Sur le poste d'un collègue, en revanche, tout fonctionne. Les deux binaires n'utilisent pas la même version de la bibliothèque, et personne ne sait dire laquelle.

Cette leçon explique comment Go choisit les versions, comment le savoir à coup sûr, et comment revenir en arrière. L'idée centrale tient en une phrase : **chaque `go.mod` dit « au moins cette version », et Go retient la plus petite version qui satisfait tout le monde.**

## Ajouter un module tiers

On importe un package tiers comme un package de la bibliothèque standard, avec son chemin complet, qui indique le dépôt :

```go
import (
	"github.com/learning-go-book-2e/formatter"
	"github.com/shopspring/decimal"
)
```

Tant que le `go.mod` ne mentionne pas ces modules, `go build` refuse et suggère la commande : `no required module provides package github.com/shopspring/decimal; to add it: go get github.com/shopspring/decimal`.

Deux façons de les ajouter :

- **`go get ./...`** lit les imports de ton code et ajoute les modules manquants ;
- **`go get chemin`**, ou `chemin@version`, ajoute ou change la version d'un module précis.

Le `go.mod` obtient alors des lignes `require`. Les modules que ton code n'importe pas lui-même, mais dont tes dépendances ont besoin, sont marqués `// indirect`. Un module sans étiquette de version reçoit une **pseudo-version**, comme `v0.0.0-20220918024742-1835a89362c9`.

Un second fichier apparaît : **`go.sum`**. Pour chaque module, il garde une empreinte du code et une de son `go.mod`. À chaque téléchargement, Go recalcule l'empreinte et refuse le module si elle diffère. Vérifié dans le bac à sable du cours : en modifiant une empreinte de `go.sum`, `go run` répond `verifying example.com/d@v1.2.3: checksum mismatch`, puis `SECURITY ERROR`.

Commite toujours `go.mod` et `go.sum` : quiconque reconstruit ton module obtient exactement le même binaire. Et lance **`go mod tidy`** pour synchroniser les deux fichiers avec ton code : il ajoute ce qui manque, retire ce qui ne sert plus et corrige les marques `// indirect`.

## Changer de version

```
$ go list -m -versions github.com/learning-go-book-2e/simpletax
github.com/learning-go-book-2e/simpletax v1.0.0 v1.1.0
$ go get github.com/learning-go-book-2e/simpletax@v1.0.0
go: downgraded github.com/learning-go-book-2e/simpletax v1.1.0 => v1.0.0
```

C'est la réponse au bug du début : `go list -m all` affiche la version de chaque module compilé, et `go get module@version` en change une.

Les versions suivent **SemVer** : `vMAJEUR.MINEUR.CORRECTIF`. Le **correctif** répare un bug, la **mineure** ajoute une fonctionnalité sans rien casser, la **majeure** casse la compatibilité. Pour monter :

- `go get -u=patch module` : le dernier correctif de la même mineure ;
- `go get -u module` : la dernière version mineure ou corrective.

Une **pré-version** comme `v1.4.0-beta1` vient avant `v1.4.0`. Go ne la choisit jamais seul : il faut la demander explicitement avec `@v1.4.0-beta1`.

## La sélection de version minimale

Que se passe-t-il quand plusieurs dépendances demandent des versions différentes d'un même module ? Go applique la **sélection de version minimale** (MVS, *Minimal Version Selection*) : il retient la plus haute des versions demandées dans tous les `go.mod` du graphe.

Le mot « minimale » trompe souvent. Chaque exigence veut dire « au moins cette version ». La plus haute des exigences est donc la **plus petite version qui les satisfait toutes**. Go ne prend pas la dernière version publiée, et ne compile jamais deux versions mineures du même module.

::visual{id="go-ch09-mvs"}

::checkpoint{id="c1"}

`go mod graph` affiche toutes les exigences, une par ligne : `parent dépendance@version`. Dans l'exemple du livre, `fatih/color` demande `go-isatty` v0.0.14 et `go-colorable` demande v0.0.12 : Go retient v0.0.14, même si v0.0.16 existe.

Et si un module ne fonctionne pas avec la version retenue ? La **règle de compatibilité des imports** répond : « If an old package and a new package have the same import path, the new package must be backward compatible with the old package. » Une version mineure qui casse quelque chose est un bug du module. Le livre le reconnaît : la réponse n'est pas toujours satisfaisante, mais elle évite les copies multiples d'un même package, avec leurs états globaux en double, que connaissent d'autres écosystèmes comme npm.

Redescendre peut avoir des effets de bord :

::checkpoint{id="c2"}

## Les versions majeures changent le chemin

Une version qui casse l'API ne peut pas garder le même chemin : d'après la règle de compatibilité, ce ne serait plus le même package. D'où la **règle d'import sémantique** :

- la version majeure augmente ;
- à partir de v2, le chemin du module finit par `/vN`.

```go
import "github.com/learning-go-book-2e/simpletax/v2"
```

v1 et v2 sont alors deux modules distincts. Un programme peut utiliser les deux en même temps, et migrer petit à petit. Vérifié avec Go 1.27 : un même `main.go` importe `example.com/d` et `example.com/d/v2`, et `go mod tidy` écrit les deux lignes `require`.

::checkpoint{id="c3"}

Pour publier une v2 de ton propre module : le `module` du `go.mod` et tous les imports internes finissent par `/v2`. Le livre conseille de ranger le code dans un sous-répertoire `v2`, ou dans une branche, puis de poser l'étiquette `v2.0.0`.

## Publier, remplacer, exclure, retirer

Publier un module, c'est le pousser dans un dépôt et poser une étiquette SemVer comme `v1.3.4`. Il n'y a pas de dépôt central où téléverser. Ajoute un fichier `LICENSE` : la communauté Go préfère les licences permissives (BSD, MIT, Apache), car le code tiers est compilé dans chaque binaire.

Trois directives du `go.mod` règlent les cas difficiles :

| Directive | Dans quel go.mod | Effet |
|---|---|---|
| `replace a => fork v1.0.0` | le tien | utilise un fork, ou un répertoire local, à la place de `a` |
| `exclude a v1.2.3` | le tien | ignore toute exigence vers `a v1.2.3` |
| `retract v1.5.0 // raison` | celui du module publié | demande aux autres de ne plus utiliser une de **tes** versions |

Deux comportements vérifiés avec Go 1.27 :

- **exclude ne passe pas à la version suivante.** a, b et c demandent d en v1.1.0, v1.2.3 et v1.2.0 ; avec `exclude example.com/d v1.2.3`, Go retient **v1.2.0**. L'exigence de b est simplement ignorée ;
- **retract laisse les anciens builds tranquilles.** `go list -m -versions` cache la version retirée, `@latest` et `go get -u` l'évitent, mais `go get d@v1.3.0` l'installe quand même, avec l'avertissement `retracted by module author: corrompt les données`.

::checkpoint{id="c4"}

## Travailler sur deux modules à la fois

Tu corriges une bibliothèque et l'application qui l'utilise, avant de publier quoi que ce soit. Un `replace` vers `../ma-lib` marche, mais le livre le déconseille : on oublie de le retirer, et le module ne compile plus chez personne.

L'outil prévu est l'**espace de travail** :

```
$ go work init ./app
$ go work use ./lib
```

Le fichier `go.work` liste les modules locaux ; les imports entre eux utilisent les copies locales. Vérifié dans le bac à sable : `app` importe `example.com/lib` sans aucun `require`, et `go run .` affiche `5`. Avec `GOWORK=off`, le même code échoue : `no required module provides package example.com/lib`.

**Ne commite pas `go.work`.** Il décrit ta machine, pas le projet.

::checkpoint{id="c5"}

## D'où viennent les modules

Par défaut, `go get` ne contacte pas directement GitHub : il passe par **proxy.golang.org**, un proxy de Google qui garde une copie de chaque version demandée. Une version supprimée du dépôt reste donc disponible. Une **base de sommes de contrôle** garde l'empreinte de chaque version : si quelqu'un réécrit une étiquette, l'empreinte ne correspond plus, et le module est refusé.

Trois variables d'environnement changent ce comportement :

- `GOPROXY=direct` télécharge depuis les dépôts, sans proxy ;
- `GOPROXY=https://mon-proxy` utilise ton propre proxy (Athens, Artifactory…) ;
- `GOPRIVATE=*.example.com,company.com/repo` télécharge ces modules directement, sans révéler leur nom au proxy public.

> **Sous le capot :** toutes les sorties de cette leçon viennent d'un faux proxy construit dans le bac à sable : un répertoire servi avec `GOPROXY=file:///…`, qui contient pour chaque version un `list`, un `.info`, un `.mod` et un `.zip`. C'est exactement le protocole d'un vrai proxy, sans réseau. `go mod graph` y montre aussi des nœuds `go@1.27` et `toolchain@go1.27` : depuis Go 1.21, la version de Go est traitée comme une dépendance, sélectionnée elle aussi par MVS. Le livre ne parle pas d'un dernier détail : depuis Go 1.17, un module en `go 1.17` ou plus liste dans son `go.mod` **toutes** les dépendances nécessaires à ses packages, directes et indirectes. Go peut alors ignorer le reste du graphe (« graph pruning ») et ne lit plus les `go.mod` des dépendances lointaines. Dans le lab, tu écriras l'algorithme d'origine, celui de l'article de Russ Cox : parcourir tout le graphe et garder la plus haute version de chaque module.

> **Si tu viens de Java/Groovy :** Maven, face à deux versions d'une même dépendance, prend la plus **proche** de ton projet dans l'arbre (« nearest wins »), et Gradle la plus **haute** du graphe, ce qui rapproche Gradle de MVS. Mais il n'y a pas de dépôt central comme Maven Central : le chemin du module est l'adresse du dépôt, et le proxy de Google n'est qu'un cache. Pas de plage de versions comme `[1.2,2.0)`, pas de `SNAPSHOT` : une version est immuable, vérifiée par `go.sum`. Et une version majeure change le chemin d'import, comme si `com.acme:tax` devenait `com.acme:tax2`.

> **Dans Laravel Go :** une bibliothèque se gère comme n'importe quel module : « General-purpose Go modules, such as an SDK for a payment provider, work in any Go program, and you add them with go get as usual ». Pour un package Laravel développé en même temps que l'application, la documentation recommande le même outil que le livre : « you may point Go at your local checkout instead by creating a workspace with go work init . ../inspire » ([Packages](https://laravel.com/go/docs/packages)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Ne pas commiter `go.sum`** : les builds ne sont plus reproductibles.
- **Croire que Go prend la dernière version** : il prend la plus haute version **demandée**. Pour monter, `go get -u`.
- **Changer la majeure sans changer le chemin** : une v2 doit finir par `/v2`, dans le `go.mod` et dans chaque import.
- **Commiter un `replace` vers un répertoire local, ou un `go.work`** : le module ne compile plus chez les autres.
- **Confondre `exclude` et `retract`** : `exclude` concerne les versions des autres, `retract` les tiennes.

## À retenir

- `go get` ajoute ou change une version ; `go mod tidy` aligne `go.mod` et `go.sum` sur le code ; `go list -m all` dit ce qui est compilé.
- MVS retient la plus haute des versions demandées : la plus petite qui satisfait tout le monde.
- À partir de v2, le chemin finit par `/vN` : chaque majeure est un module distinct.
- `replace`, `exclude` et `retract` règlent forks, versions à éviter et versions à retirer.
- `go.work` pour travailler sur plusieurs modules, jamais commité.

## Pour aller plus loin

- [La référence des modules Go](https://go.dev/ref/mod)
- [Russ Cox, Minimal Version Selection](https://research.swtch.com/vgo-mvs)
- [Le blog Go : Go Modules: v2 and Beyond](https://go.dev/blog/v2-go-modules)
- [Tutoriel : Getting started with multi-module workspaces](https://go.dev/doc/tutorial/workspaces)
- [La spécification SemVer 2.0.0](https://semver.org/)

> **Source :** *Learning Go*, 2e éd., chapitre 10, pages 264 à 285.
