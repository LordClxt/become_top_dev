---
id: go-ch14-l04
title: "cgo : appeler du C pour s'intégrer, pas pour aller plus vite"
source: { chapter: 16, pages: "457-462" }
duration_min: 50
concepts:
  - id: go-cgo-basics
    label: "Un commentaire placé juste avant import \"C\" contient du C ; cgo en fait le pseudo-paquet C (C.add, C.int, C.CString). //export rend une fonction Go appelable depuis C, déclarée dans _cgo_export.h"
  - id: go-cgo-memory
    label: "C ne connaît pas le ramasse-miettes : on peut passer à C un pointeur vers de la mémoire Go sans pointeurs, que C ne garde pas après l'appel ; chaque allocation est libérée par celui qui l'a faite (C.CString avec C.free)"
  - id: go-cgo-handle
    label: "cgo.Handle transforme une valeur Go quelconque en entier que C peut garder et rendre ; Delete le libère"
  - id: go-cgo-cost
    label: "Un appel cgo coûte des dizaines de nanosecondes, une compilation C et la perte du binaire statique et de la compilation croisée simple : cgo sert à intégrer une bibliothèque C sans équivalent Go"
glossary:
  - term: "FFI (foreign function interface)"
    definition: "Mécanisme qui permet à un langage d'appeler des fonctions écrites dans un autre. cgo est la FFI de Go vers le C."
  - term: "préambule cgo"
    definition: "Commentaire placé immédiatement avant import \"C\", qui contient du code ou des déclarations C, et des directives #cgo (options du compilateur et de l'éditeur de liens)."
  - term: "binaire statique"
    definition: "Exécutable qui ne dépend d'aucune bibliothèque partagée du système. Un programme Go compilé sans cgo l'est ; avec cgo, il dépend en général de la libc."
visuals: []
labs: [go-ch14-l04-lab-cgo-bridge]
xp: 70
checkpoints:
  - id: c1
    type: single
    prompt: "D'où vient le paquet `C` dans `import \"C\"` ?"
    choices:
      - "De la bibliothèque standard, comme fmt"
      - "D'un module tiers à installer"
      - "C'est un pseudo-paquet généré par cgo à partir du préambule (le commentaire juste au-dessus) et des en-têtes qu'il inclut"
      - "Du compilateur C, qui le fournit au moment de l'exécution"
    answer: 2
    explanation: "Aucun paquet C n'existe dans la bibliothèque standard. cgo lit le préambule, appelle le compilateur C, et génère le code Go qui expose C.add, C.sqrt, les types C.int et C.char, et des aides comme C.CString. Le commentaire doit précéder import \"C\" sans ligne vide."
    concept: go-cgo-basics
  - id: c2
    type: multiple
    prompt: "Lesquelles de ces valeurs peut-on passer directement à une fonction C, sous les règles par défaut de cgo ?"
    choices:
      - "Un pointeur vers le premier octet d'une []byte, que C ne garde pas après l'appel"
      - "Un pointeur vers une structure Go qui contient un champ string"
      - "Un cgo.Handle converti en C.uintptr_t"
      - "Une valeur func(int) bool"
    answer: [0, 2]
    explanation: "Une mémoire Go sans pointeurs peut être prêtée à C le temps de l'appel. Une structure qui contient une chaîne contient un pointeur : le runtime panique avec « argument of cgo function has Go pointer to unpinned Go pointer ». Une fonction Go ne se passe pas à C ; on passe un handle, qui n'est qu'un entier."
    concept: go-cgo-memory
  - id: c3
    type: single
    prompt: "Une fonction C `char *lib_dup(const char *s)` renvoie une chaîne allouée par la bibliothèque, à rendre avec `lib_free`. Quel code Go est correct ?"
    choices:
      - "out := C.lib_dup(C.CString(s)); return C.GoString(out)"
      - "cs := C.CString(s); defer C.free(unsafe.Pointer(cs)); out := C.lib_dup(cs); defer C.lib_free(out); return C.GoString(out)"
      - "out := C.lib_dup(C.CString(s)); defer C.free(unsafe.Pointer(out)); return C.GoString(out)"
      - "return C.GoString(C.lib_dup((*C.char)(unsafe.Pointer(&s))))"
    answer: 1
    explanation: "C.CString alloue avec malloc : à libérer avec C.free. Le résultat appartient à la bibliothèque : à rendre avec sa propre fonction. C.GoString copie la chaîne en mémoire Go avant que les defer ne libèrent. La dernière réponse passe une chaîne Go, qui n'a pas de zéro final."
    concept: go-cgo-memory
  - id: c4
    type: single
    prompt: "Une bibliothèque C reçoit un `uintptr_t` « contexte » qu'elle rend plus tard à un rappel Go. Comment lui faire transporter une valeur Go qui contient des chaînes et des maps ?"
    choices:
      - "Passer unsafe.Pointer(&valeur) converti en uintptr"
      - "h := cgo.NewHandle(valeur), passer C.uintptr_t(h), puis dans le rappel cgo.Handle(x).Value(), et h.Delete() quand C n'en a plus besoin"
      - "Sérialiser la valeur en JSON à chaque appel"
      - "C'est impossible avec cgo"
    answer: 1
    explanation: "Un handle est un entier qui désigne une entrée dans une table du runtime : la valeur reste en mémoire Go, visible du ramasse-miettes. Sans Delete, l'entrée n'est jamais libérée : c'est une fuite."
    concept: go-cgo-handle
  - id: c5
    type: single
    prompt: "Sur une machine arm64, sans variable CGO_ENABLED définie, tu lances `GOARCH=amd64 go build` sur un programme dont le seul fichier fait `import \"C\"`. Que se passe-t-il ?"
    choices:
      - "Le binaire amd64 est produit normalement"
      - "cgo est désactivé par défaut en compilation croisée : le fichier est exclu, et go build répond « build constraints exclude all Go files »"
      - "Go télécharge un compilateur C pour amd64"
      - "Le programme compile mais plante au démarrage"
    answer: 1
    explanation: "go env CGO_ENABLED vaut 0 quand GOARCH diffère de la machine (vérifié avec Go 1.27). Et forcer CGO_ENABLED=1 échoue avec le gcc de la machine (« unrecognized command-line option '-m64' ») : il faut un compilateur C croisé."
    concept: go-cgo-cost
  - id: c6
    type: single
    prompt: "Dans le conteneur des exercices (Go 1.27, arm64), un appel à une fonction C `add` qui additionne deux entiers prend environ 43 ns, et la même fonction en Go environ 0,35 ns. Quelle conclusion le livre tire-t-il de ce genre de mesure ?"
    choices:
      - "Réécrire les boucles critiques en C pour aller plus vite"
      - "cgo sert à intégrer une bibliothèque C sans équivalent Go, pas à gagner en performance"
      - "Les mesures sont fausses : C est toujours plus rapide"
      - "Il faut appeler C dans une goroutine pour aller plus vite"
    answer: 1
    explanation: "Le titre de la section le dit : « Cgo Is for Integration, Not Performance ». Le livre cite environ 29 fois plus lent qu'un appel C vers C, et environ 40 ns par appel en Go 1.21. Notre mesure confirme l'ordre de grandeur."
    concept: go-cgo-cost
---

## La bibliothèque qu'on ne peut pas réécrire

Relay doit vérifier la signature de certains fichiers avec une bibliothèque C fournie par un partenaire. Elle est certifiée, son code source n'est pas public, et personne ne la réécrira en Go. Autre cas, plus courant : tu veux utiliser une bibliothèque C mûre et énorme, comme SQLite ou ImageMagick, dont la réécriture prendrait des années.

C'est pour ces situations que Go a **cgo**, son interface vers le C. Le livre résume les trois outils de ce module par leur frontière : `reflect` pour les données textuelles qui entrent et sortent, `unsafe` pour les données binaires du système et du réseau, cgo pour les **bibliothèques C**.

## Appeler du C

Un programme cgo ressemble à ceci :

```go
package main

/*
#cgo LDFLAGS: -lm
#include <math.h>
#include "mylib.h"

int add(int a, int b) {
	return a + b;
}
*/
import "C"

import "fmt"

func main() {
	fmt.Println(C.add(3, 2))      // une fonction C écrite dans le commentaire
	fmt.Println(C.sqrt(100))      // la libm, grâce à math.h et -lm
	fmt.Println(C.multiply(10, 20)) // déclarée dans mylib.h, définie dans mylib.c
}
```

Le commentaire placé **juste avant** `import "C"` (sans ligne vide) s'appelle le **préambule**. `C` n'est pas un vrai paquet : cgo lit le préambule, compile le C avec le compilateur de la machine (`gcc` ou `clang`), et génère le code Go qui expose chaque fonction, variable et type C sous la forme `C.nom`. Les lignes `#cgo` passent des options au compilateur et à l'éditeur de liens. Les fichiers `.c` du répertoire sont compilés avec le paquet, et `go build` suffit.

::checkpoint{id="c1"}

Les types ne se mélangent pas : `C.int` n'est pas `int`, il faut convertir. Le pseudo-paquet fournit les conversions des chaînes, toutes par **copie** :

| Fonction | Fait | Libérer |
|---|---|---|
| `C.CString(s)` | copie une chaîne Go dans une mémoire `malloc`, avec un zéro final | `C.free(unsafe.Pointer(p))` |
| `C.CBytes(b)` | copie une `[]byte` dans une mémoire `malloc` | `C.free` |
| `C.GoString(p)` | copie une chaîne C dans une chaîne Go | rien côté Go |
| `C.GoBytes(p, n)` | copie `n` octets C dans une `[]byte` | rien côté Go |

`C.free` est disponible dès que le préambule inclut `<stdlib.h>`.

## Appeler Go depuis C

Une fonction Go précédée de **`//export nom`** devient appelable depuis C. cgo génère alors un en-tête, **`_cgo_export.h`**, à inclure dans tes fichiers `.c`. Une contrainte : dans un fichier qui exporte, le préambule ne peut contenir que des **déclarations** C, pas de définitions. Le code C va dans un fichier `.c` à part.

```go
//export doubler
func doubler(i int) int {
	return i * 2
}
```

```c
#include "_cgo_export.h"

int add(int a, int b) {
	return doubler(a) + b;
}
```

## Le problème de la mémoire

Le livre pointe la vraie difficulté : **Go a un ramasse-miettes, C n'en a pas**. Le ramasse-miettes doit savoir où sont tous les pointeurs vers la mémoire Go ; une copie cachée dans une variable C lui échappe. D'où deux règles :

- tu peux passer à C un pointeur vers de la mémoire Go, **à condition que cette mémoire ne contienne pas elle-même de pointeurs Go**. Une `[]byte`, un tableau d'entiers : oui. Une structure avec un champ `string`, une slice ou une map : non, car ces types contiennent des pointeurs ;
- C ne doit **pas garder** de pointeur Go après le retour de l'appel.

Si tu enfreins la première règle, le runtime de Go te prévient dans les cas qu'il sait détecter.

> **Sous le capot :** vérifié avec Go 1.27. Passer à une fonction C l'adresse d'une structure qui contient un pointeur fait paniquer le programme avec « runtime error: argument of cgo function has Go pointer to unpinned Go pointer ». Le mot « unpinned » vient de `runtime.Pinner` (Go 1.21), qui permet d'épingler explicitement un objet pour le partager avec C. La vérification se règle avec `GODEBUG=cgocheck` ; ne la désactive pas pour faire taire l'erreur.

::checkpoint{id="c2"}

Pour la mémoire allouée par C, la règle est celle de tout code C : **celui qui alloue libère**. `C.CString` alloue avec `malloc` : tu libères avec `C.free`. Une bibliothèque qui renvoie un bloc qu'elle a alloué fournit en général sa propre fonction de libération : utilise celle-là.

::checkpoint{id="c3"}

### Faire transporter une valeur Go par du C : cgo.Handle

Beaucoup de bibliothèques C prennent un « contexte » opaque (un `void *` ou un `uintptr_t`) qu'elles rendent plus tard à une fonction de rappel. Tu ne peux pas y mettre l'adresse d'une valeur Go qui contient des pointeurs. Le paquet **`runtime/cgo`** fournit la solution, que le livre montre avec une `Person` :

```go
h := cgo.NewHandle(p)              // p peut contenir chaînes, maps, fonctions…
C.in_c(C.uintptr_t(h))             // C ne voit qu'un entier

//export processor
func processor(handle C.uintptr_t) {
	h := cgo.Handle(handle)
	p := h.Value().(Person)
	fmt.Println(p.Name, p.Age)
	h.Delete()                     // sinon, la valeur ne sera jamais libérée
}
```

Un handle est un entier qui désigne une entrée dans une table gardée par le runtime : la valeur reste dans la mémoire Go, visible du ramasse-miettes, et C peut garder l'entier aussi longtemps qu'il veut. `Delete` retire l'entrée ; un handle jamais supprimé est une fuite.

::checkpoint{id="c4"}

### D'autres limites

Le livre en cite trois : cgo **ne peut pas appeler une fonction C variadique** comme `printf` (cgo répond « unexpected type: ... » ; écris une petite fonction C non variadique qui l'appelle), les `union` C deviennent des tableaux d'octets, et on ne peut pas appeler directement un pointeur de fonction C depuis Go. Ajoutons une limite de test : **un fichier `_test.go` ne peut pas utiliser cgo** (« use of cgo in test … not supported »). Les tests appellent les fonctions Go qui enveloppent le C, ce qui est de toute façon la bonne frontière.

## Le prix de cgo

Le titre de la section du livre est un avertissement : « Cgo Is for Integration, Not Performance ». Un appel de Go vers C n'est pas un simple saut : le runtime change de pile, prévient l'ordonnanceur que le thread peut rester bloqué, puis revient. Le livre cite un appel environ **29 fois plus lent** qu'un appel de C vers C, et une mesure d'environ **40 ns** par appel en Go 1.21.

> **Sous le capot :** vérifié avec Go 1.27 dans le conteneur des exercices (arm64), sur 2 millions d'appels : environ 43 ns par appel de `C.add`, contre 0,35 ns pour la même addition en Go, que le compilateur peut d'ailleurs intégrer à l'appelant. Sauf pour un calcul C qui dure lui-même des microsecondes, la traversée coûte plus que ce qu'on gagne.

::checkpoint{id="c6"}

Et le prix ne se limite pas à la vitesse :

- il faut un **compilateur C** sur chaque machine de build, et la compilation est plus lente ;
- le binaire dépend en général de la **libc** de la machine : il n'est plus statique ;
- la **compilation croisée** devient difficile : sans compilateur C pour la cible, cgo est désactivé.

::checkpoint{id="c5"}

> **Sous le capot :** vérifié avec Go 1.27. `go env CGO_ENABLED` vaut 1 dans le conteneur, mais 0 dès que `GOARCH=amd64` est demandé sur cette machine arm64. Avec cgo actif, même un programme sans `import "C"` qui utilise `net/http` dépend de la libc (`ldd` affiche `libc.so.6`), car le paquet `net` peut utiliser le résolveur DNS du système ; compilé avec `CGO_ENABLED=0`, le même programme est un binaire statique (« not a dynamic executable »).

La recommandation du livre : n'utilise cgo que si tu **dois** utiliser une bibliothèque C sans remplaçant en Go, et cherche d'abord un module qui l'enveloppe déjà.

## Le lab

Tu vas envelopper **textlib**, l'ancienne bibliothèque C de Relay : une somme de contrôle sur une `[]byte` prêtée sans copie, une fonction qui renvoie une chaîne allouée par la bibliothèque (les tests comptent les blocs non libérés), et un parcours où C rappelle Go pour chaque valeur, grâce à `//export` et à un `cgo.Handle`.

> **Si tu viens de Java/Groovy :** cgo joue le rôle de JNI, avec moins de cérémonie : pas de `javah`, pas de `System.loadLibrary`, le C se compile avec `go build`. Le problème de fond est le même : JNI a ses références locales et globales (`NewGlobalRef`, `DeleteGlobalRef`) pour que le ramasse-miettes de la JVM ne libère pas un objet que C utilise ; `cgo.Handle` et son `Delete` en sont l'équivalent. Et comme pour JNI, la traversée coûte cher : l'API Foreign Function & Memory de Java et cgo te poussent tous deux à faire peu d'appels qui travaillent beaucoup.

> **Dans Laravel Go :** la documentation de déploiement compte sur la compilation croisée : « If your server runs a different operating system or processor than your machine, such as Linux on an x86 server while you work on a Mac, set GOOS and GOARCH when you build » ([Deployment](https://laravel.com/go/docs/deployment)). C'est exactement ce que cgo complique : avec `GOOS` et `GOARCH`, cgo est désactivé par défaut, et une dépendance qui l'exige ne compile plus. Avant d'ajouter à ton application une dépendance qui contient `import "C"`, vérifie qu'elle a une alternative en Go pur, ou prévois une compilation sur une machine de la même architecture que le serveur. Le framework lui-même fait ce choix : son `go.mod` (version v0.2.0, vérifié le 4 décembre 2026) dépend de `modernc.org/sqlite`, une traduction de SQLite en Go pur, et non d'un pilote cgo. Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Une ligne vide entre le préambule et `import "C"`** : le préambule est ignoré.
- **Oublier `C.free`** après `C.CString` : une fuite à chaque appel.
- **Libérer avec `C.free`** une mémoire allouée par la bibliothèque, qui a son propre allocateur.
- **Passer une structure Go qui contient des pointeurs**, ou laisser C garder un pointeur Go.
- **Oublier `Delete`** sur un `cgo.Handle`.
- **Appeler C dans une boucle serrée** pour gagner en vitesse : la traversée coûte plus que le calcul.
- **Découvrir au moment du déploiement** qu'une dépendance exige cgo et casse la compilation croisée.

## À retenir

- Le préambule, `import "C"`, `C.nom` : cgo génère le pont, `go build` compile le C.
- `//export` et `_cgo_export.h` pour appeler Go depuis C.
- Mémoire Go sans pointeurs prêtée le temps de l'appel ; chaque allocation libérée par son propriétaire.
- `cgo.Handle` pour faire transporter une valeur Go par du C, puis `Delete`.
- Environ 40 ns par appel, un compilateur C, la libc, une compilation croisée compliquée : cgo pour l'intégration, pas pour la vitesse.

## Pour aller plus loin

- [La documentation de cgo](https://pkg.go.dev/cmd/cgo)
- [Le paquet runtime/cgo et cgo.Handle](https://pkg.go.dev/runtime/cgo)
- [« C? Go? Cgo! » sur le blog Go](https://go.dev/blog/cgo)
- [La page cgo du wiki Go](https://go.dev/wiki/cgo)

> **Source :** *Learning Go*, 2e éd., chapitre 16, pages 457 à 462.
