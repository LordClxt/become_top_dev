---
id: go-ch06-l04
title: "Les interfaces implicites"
source: { chapter: 7, pages: "181-188" }
duration_min: 45
concepts:
  - id: go-interface-basics
    label: "Une interface est une liste de méthodes ; une variable de type interface contient n'importe quelle valeur dont l'ensemble de méthodes contient toutes ces méthodes"
  - id: go-implicit-interface
    label: "Un type satisfait une interface sans la nommer : pas de implements ; c'est le code qui utilise l'interface qui la déclare, avec les seules méthodes dont il a besoin"
  - id: go-small-interfaces
    label: "Les interfaces de la bibliothèque standard ont une ou deux méthodes (io.Reader, io.Writer, fmt.Stringer) ; on les compose par embedding d'interfaces (io.ReadWriter)"
  - id: go-accept-interfaces-return-structs
    label: "Une fonction accepte des interfaces (souplesse pour l'appelant) et renvoie des types concrets (on peut leur ajouter des méthodes sans casser personne)"
  - id: go-decorator
    label: "Un type qui contient une interface et la satisfait lui-même enveloppe une implémentation pour ajouter un comportement (compter, mettre en majuscules, mesurer) : le motif décorateur"
glossary:
  - term: "interface"
    definition: "Type qui liste des méthodes. Une valeur de n'importe quel type qui possède ces méthodes peut y être rangée."
  - term: "satisfaire (une interface)"
    definition: "Avoir dans son ensemble de méthodes toutes les méthodes de l'interface, avec les mêmes signatures."
  - term: "type concret"
    definition: "Tout type qui n'est pas une interface : struct, int, slice, pointeur… La valeur rangée dans une interface a toujours un type concret."
  - term: "décorateur"
    definition: "Valeur qui enveloppe une autre valeur de même interface et ajoute un comportement avant ou après lui avoir passé la main."
visuals: []
labs: [go-ch06-l04-lab-io-decorators]
xp: 45
checkpoints:
  - id: c1
    type: code-output
    prompt: "Un compteur d'octets qui ne déclare aucune interface. Qu'affiche le programme ?"
    code: |
      package main

      import "fmt"

      type ByteCounter int

      func (b *ByteCounter) Write(p []byte) (int, error) {
      	*b += ByteCounter(len(p))
      	return len(p), nil
      }

      func main() {
      	var c ByteCounter
      	fmt.Fprintf(&c, "hello %s", "gopher")
      	fmt.Fprintln(&c, "!")
      	fmt.Println(c)
      }
    answer: "14"
    explanation: "fmt.Fprintf attend un io.Writer : n'importe quelle valeur qui a Write([]byte) (int, error). *ByteCounter l'a, sans jamais nommer io.Writer. « hello gopher » fait 12 octets, « !\\n » en fait 2."
    concept: go-implicit-interface
  - id: c2
    type: single
    prompt: "Le package report de Relay a besoin de lire des jobs. Le package store expose un type concret *store.DB avec 25 méthodes. Où déclarer l'interface et avec quelles méthodes ?"
    choices:
      - "Dans store, une interface DBInterface avec les 25 méthodes, que *DB déclare implémenter"
      - "Dans report, une petite interface avec les seules méthodes que report appelle ; *store.DB la satisfait sans le savoir"
      - "Dans un package commun interfaces, importé par tout le monde"
      - "Nulle part : report importe store et utilise *store.DB directement, c'est toujours mieux"
    answer: 1
    explanation: "En Go, l'interface appartient à celui qui l'utilise : report déclare ce dont il a besoin (deux méthodes, par exemple), ce qui permet aussi de lui passer un faux en test. *store.DB la satisfait implicitement. Utiliser le type concret reste correct tant qu'on n'a ni deuxième implémentation ni besoin de faux."
    concept: go-implicit-interface
  - id: c4
    type: code-output
    prompt: "Un décorateur qui met en majuscules tout ce qu'on écrit à travers lui. Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"bytes"
      	"fmt"
      	"io"
      	"strings"
      )

      type upper struct{ w io.Writer }

      func (u upper) Write(p []byte) (int, error) { return u.w.Write(bytes.ToUpper(p)) }

      func main() {
      	var sb strings.Builder
      	w := upper{&sb}
      	fmt.Fprint(w, "relay ")
      	io.Copy(w, strings.NewReader("ok"))
      	fmt.Println(sb.String(), sb.Len())
      }
    answer: "RELAY OK 8"
    explanation: "upper contient un io.Writer et en est un lui-même. fmt.Fprint et io.Copy ne voient qu'un io.Writer : tout passe par upper.Write, qui met en majuscules puis transmet au strings.Builder."
    concept: go-decorator
  - id: c3
    type: single
    prompt: "Quelle signature suit « accepte des interfaces, renvoie des structs » ?"
    choices:
      - "func NewReporter(w io.Writer) Reporter, où Reporter est une interface"
      - "func NewReporter(w io.Writer) *Reporter, où Reporter est une struct"
      - "func NewReporter(f *os.File) *Reporter"
      - "func NewReporter(w any) any"
    answer: 1
    explanation: "Le paramètre io.Writer accepte un fichier, une réponse HTTP ou un tampon de test. Le retour concret laisse l'appelant utiliser toutes les méthodes, et permet d'en ajouter plus tard sans casser les autres implémentations d'une interface."
    concept: go-accept-interfaces-return-structs
---

## Pourquoi c'est important

Relay produit chaque nuit un rapport des jobs. La première version s'écrit `func WriteReport(f *os.File, jobs []Job) error`. Puis on veut le même rapport dans une réponse HTTP, et l'envoyer compressé, et le vérifier dans un test sans créer de fichier. À chaque fois, il faut une nouvelle fonction, ou un fichier temporaire.

Si la fonction avait été écrite `func WriteReport(w io.Writer, jobs []Job) error`, les trois cas marchaient sans rien changer : un fichier, une réponse HTTP, un gzip et un tampon mémoire savent tous **écrire des octets**. Aucun de ces types ne déclare « je suis un io.Writer » : en Go, il suffit d'avoir la bonne méthode. C'est l'idée la plus importante de ce module.

## Une interface est une liste de méthodes

```go
type Writer interface {
	Write(p []byte) (n int, err error)
}
```

C'est la déclaration de `io.Writer` dans la bibliothèque standard. Une variable de type `io.Writer` peut contenir **n'importe quelle valeur** dont l'ensemble de méthodes (leçon 1) contient `Write` avec cette signature : un `*os.File`, un `*bytes.Buffer`, un `*strings.Builder`, une `http.ResponseWriter`… et ton propre type. Tant que la variable est de type `io.Writer`, on ne peut appeler que `Write` dessus, quelle que soit la valeur rangée.

## Satisfaire sans le dire

Il n'y a pas de mot-clé `implements` en Go. Un type **satisfait** une interface dès qu'il a toutes ses méthodes, et le compilateur le vérifie à l'endroit où la valeur est utilisée comme interface :

::checkpoint{id="c1"}

On appelle souvent cela du *duck typing* vérifié à la compilation : « si ça écrit comme un Writer, c'est un Writer », mais le compilateur refuse une valeur qui n'a pas la méthode, avec un message qui dit laquelle manque.

Conséquence directe : **c'est le code qui utilise l'interface qui la déclare**, avec les seules méthodes dont il a besoin. Le package qui fournit le type concret n'a pas à la connaître. Un package `report` peut déclarer :

```go
type JobLister interface {
	ListJobs(ctx context.Context, day time.Time) ([]Job, error)
}
```

…et recevoir le `*store.DB` réel en production, un faux de dix lignes en test, sans que `store` ait changé.

::checkpoint{id="c2"}

Pour vérifier à la compilation qu'un type satisfait une interface, sans attendre qu'il soit utilisé quelque part, on écrit une affectation à l'identifiant vide `_` :

```go
var _ io.Writer = (*ByteCounter)(nil) // ne compile pas si *ByteCounter perd Write
```

## De petites interfaces, composées

`io.Reader` et `io.Writer` ont une seule méthode, `fmt.Stringer` aussi. C'est voulu : plus une interface est petite, plus il y a de types qui la satisfont, et plus le code qui l'accepte est réutilisable. Rob Pike le résume dans ses *Go Proverbs* : « The bigger the interface, the weaker the abstraction » (plus l'interface est grande, plus l'abstraction est faible).

Quand on a besoin de plusieurs comportements, on **compose** des interfaces en les embarquant, comme on embarque des structs (leçon 3) :

```go
type ReadWriter interface {
	Reader
	Writer
}
```

`io.ReadWriter` contient `Read` et `Write`. Une valeur le satisfait si elle a les deux.

## Accepte des interfaces, renvoie des structs

Une règle de conception que tu verras partout dans du Go idiomatique :

- les **paramètres** sont des interfaces, aussi petites que possible : l'appelant peut passer ce qu'il veut, y compris un faux en test ;
- les **retours** sont des types concrets : l'appelant a accès à toutes les méthodes, et tu peux ajouter une méthode plus tard sans casser personne. Ajouter une méthode à une interface publique, au contraire, casse tous les types qui la satisfaisaient.

::checkpoint{id="c3"}

Exception courante : une fonction qui peut renvoyer plusieurs types concrets selon la configuration (un stockage en mémoire ou sur disque) renvoie une interface. Et `error` est une interface, renvoyée partout (module 8).

## Le décorateur : envelopper une interface

Un type qui **contient** un `io.Writer` et **en est un** peut s'insérer devant n'importe quel autre Writer pour ajouter un comportement : compter les octets, mettre en majuscules, compresser, mesurer le temps. C'est le motif **décorateur**, et la bibliothèque standard en est pleine (`gzip.NewWriter(w)`, `bufio.NewWriter(w)`, `io.TeeReader(r, w)`, `io.LimitReader(r, n)`).

::checkpoint{id="c4"}

C'est aussi exactement ce que fait un **middleware HTTP** : un handler qui enveloppe un autre handler (tu en écriras dans le parcours backend).

> **Sous le capot :** une variable d'interface occupe **deux mots** : `unsafe.Sizeof` donne 16 octets sur une machine 64 bits, quelle que soit la valeur rangée. Le runtime les déclare dans `runtime/runtime2.go` : `type iface struct { tab *itab; data unsafe.Pointer }`, et `eface` pour `any` (un pointeur de type à la place de l'itab, puisqu'il n'y a pas de méthode). L'**itab** (`internal/abi/iface.go`) relie un couple (interface, type concret) : elle contient le type concret et un tableau `Fun` d'adresses de méthodes. Le runtime calcule chaque itab une fois et la garde dans une table de hachage globale (`itabTable`, `runtime/iface.go`). Appeler `w.Write(p)` revient à lire l'adresse dans `tab.Fun` puis à faire un appel indirect, que le compilateur ne peut pas *inliner*… sauf s'il sait quel type concret est rangé : `go build -gcflags=-m` affiche alors « devirtualizing s.Area to Sq ». Le second mot, `data`, pointe vers la valeur : ranger une struct dans une interface la **copie sur le tas** (1 allocation mesurée), sauf petits cas que le runtime évite (un entier de 0 à 255 pointe vers un tableau statique, `staticuint64s` : 0 allocation, contre 1 pour 1000). Ranger un pointeur ne copie rien. Vérifié avec Go 1.27.

> **Si tu viens de Java/Groovy :** en Java, une classe doit déclarer `implements Writer`, et seule une classe que tu contrôles peut le faire : impossible de faire implémenter ton interface à `FileOutputStream`. On compense avec des adaptateurs. En Go, l'interface se déclare côté consommateur, après coup, et tous les types existants qui ont les bonnes méthodes la satisfont déjà. C'est proche du *duck typing* de Groovy, mais vérifié à la compilation, sans `@CompileStatic` ni `respondsTo`. Pas de méthodes par défaut dans une interface Go : une interface ne contient que des signatures.

> **Dans Laravel Go :** pour ajouter un stockage de cache que le framework ne fournit pas (Memcached par exemple), on « implémente l'interface `cache.Store` », qui ne demande que de garder des octets par clé ([Cache](https://laravel.com/go/docs/cache)). Ici l'interface a neuf méthodes, parce que c'est le **framework** qui l'utilise et qui sait de quoi il a besoin : la règle « l'interface appartient à celui qui l'utilise » s'applique. De même, une page Inertia typée est une struct qui a une méthode `Component() string`, et cela suffit à « satisfaire `inertia.Page` » ([Inertia](https://laravel.com/go/docs/inertia)), sans rien déclarer. Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Déclarer l'interface à côté de l'implémentation**, avec toutes ses méthodes, « au cas où » : réflexe Java ; en Go, c'est le consommateur qui déclare ce qu'il utilise.
- **Créer une interface pour un seul type et sans faux de test** : un type concret suffit, on extraira l'interface le jour où on en a besoin.
- **Des interfaces trop grosses** : peu de types les satisfont, et chaque nouvelle méthode casse les implémentations existantes.
- **Un pointeur vers une interface** (`*io.Writer`) : presque toujours une erreur ; l'interface contient déjà un pointeur vers la valeur.
- **Oublier que l'ensemble de méthodes compte** : si `Write` a un récepteur pointeur, c'est `&c` qu'il faut passer, pas `c`.

## À retenir

- Une interface est une liste de méthodes ; elle est satisfaite implicitement.
- Le consommateur déclare l'interface, avec les seules méthodes dont il a besoin.
- Préfère les petites interfaces, et compose-les par embedding.
- Accepte des interfaces, renvoie des types concrets.
- Un décorateur enveloppe une interface pour ajouter un comportement.
- `var _ I = (*T)(nil)` vérifie à la compilation que `*T` satisfait `I`.

## Pour aller plus loin

- [Tour of Go : les interfaces](https://go.dev/tour/methods/9) et [leur satisfaction implicite](https://go.dev/tour/methods/10)
- [Effective Go : interfaces et généralité](https://go.dev/doc/effective_go#interfaces), [vérifier qu'un type implémente une interface](https://go.dev/doc/effective_go#blank_implements)
- [Go Code Review Comments : où déclarer une interface](https://go.dev/wiki/CodeReviewComments#interfaces)
- [Guide de style Google : interfaces](https://google.github.io/styleguide/go/best-practices#interfaces)
- [Uber Go Style Guide : vérifier la conformité à une interface](https://github.com/uber-go/guide/blob/master/style.md#verify-interface-compliance)
- [Russ Cox : Go Data Structures: Interfaces](https://research.swtch.com/interfaces), l'article de référence sur la représentation des interfaces (2009 : les noms ont changé depuis, le principe non).
- [Go Proverbs](https://go-proverbs.github.io/)
- [Dave Cheney : SOLID Go Design](https://dave.cheney.net/2016/08/20/solid-go-design)

> **Source :** *Learning Go*, 2e éd., chapitre 7, pages 181 à 188.
