---
id: go-ch09-l01
title: "Modules, packages et imports"
source: { chapter: 10, pages: "247-255" }
duration_min: 45
concepts:
  - id: go-module
    label: "Un module est un ensemble de packages versionné comme une unité ; il est défini par un fichier go.mod (directive module : son chemin unique, directive go : la version minimale et le niveau de langage, require : ses dépendances)"
  - id: go-go-directive
    label: "La directive go fixe le niveau de langage du module : depuis Go 1.22, une boucle for crée une variable par tour seulement si le go.mod du module déclare go 1.22 ou plus ; toolchain et GOTOOLCHAIN choisissent la chaîne d'outils"
  - id: go-package
    label: "Un package est un répertoire de fichiers .go qui commencent par la même clause package ; son chemin d'import est le chemin du module suivi du répertoire, son nom est celui de la clause package"
  - id: go-export-capitalization
    label: "Un identifiant de package qui commence par une majuscule est exporté (partie de l'API), sinon il n'est visible que dans son package"
  - id: go-package-naming
    label: "Un nom de package est court, en minuscules, décrit ce qu'il fournit (pas util ni common) et ne se répète pas dans ses identifiants (jobs.New, pas jobs.NewJob) ; un alias d'import résout un conflit de noms"
glossary:
  - term: "module"
    definition: "Ensemble de packages distribué et versionné comme une unité, défini par un go.mod à sa racine."
  - term: "chemin de module"
    definition: "Identifiant unique du module (souvent l'URL de son dépôt, comme github.com/org/relay), préfixe de tous ses chemins d'import."
  - term: "package"
    definition: "Répertoire de code Go ; unité de compilation, d'espace de noms et de visibilité."
visuals: []
labs: [go-ch09-l01-lab-relay-packages]
xp: 45
checkpoints:
  - id: c1
    type: single
    prompt: "Qu'est-ce qui est versionné comme une unité, avec un numéro comme v1.4.2 ?"
    choices:
      - "Un package"
      - "Un module : tous ses packages sortent ensemble, avec la même version"
      - "Un fichier .go"
      - "Un dépôt, quel que soit le nombre de modules qu'il contient"
    answer: 1
    explanation: "Le module est l'unité de distribution et de version. Un dépôt peut techniquement contenir plusieurs modules, mais le livre le déconseille : il faut alors suivre plusieurs versions dans un seul dépôt."
    concept: go-module
  - id: c2
    type: single
    prompt: "Avec Go 1.27 installé, le même code `for _, v := range xs { ps = append(ps, &v) }` donne trois pointeurs identiques dans un module, et trois pointeurs différents dans un autre. Pourquoi ?"
    choices:
      - "Un bug du compilateur"
      - "Le premier module déclare go 1.21 dans son go.mod : la nouvelle sémantique des boucles (une variable par tour, Go 1.22) ne s'applique qu'aux modules qui déclarent go 1.22 ou plus"
      - "Le premier module a été compilé avec -race"
      - "L'ordre des fichiers dans le module"
    answer: 1
    explanation: "Vérifié dans le bac à sable : go 1.21 donne « true 3 3 3 », go 1.22 « false 1 2 3 ». La directive go fixe le niveau de langage de chaque module, ce qui permet à Go de changer une règle sans casser le code existant."
    concept: go-go-directive
  - id: c3
    type: single
    prompt: "Le répertoire `text-format` du module `github.com/acme/relay` contient des fichiers qui commencent par `package textfmt`. Comment l'utilise-t-on ?"
    choices:
      - "import \"github.com/acme/relay/textfmt\" puis textfmt.Job(j)"
      - "import \"github.com/acme/relay/text-format\" puis text-format.Job(j)"
      - "import \"github.com/acme/relay/text-format\" puis textfmt.Job(j)"
      - "import \"textfmt\" puis textfmt.Job(j)"
    answer: 2
    explanation: "Le chemin d'import suit le répertoire ; le nom utilisé dans le code est celui de la clause package. Un tiret n'est pas autorisé dans un identifiant, d'où un nom différent. Mieux vaut éviter cet écart, qui surprend le lecteur."
    concept: go-package
  - id: c4
    type: single
    prompt: "Quelle API respecte les conventions de nommage de Go ?"
    choices:
      - "package util, avec util.NewJob et util.FormatJob"
      - "package jobs, avec jobs.NewJob et jobs.JobPriority"
      - "package jobs, avec jobs.New et jobs.Priority"
      - "package jobsPackage, avec jobsPackage.New"
    answer: 2
    explanation: "Le nom du package fait partie de chaque appel : jobs.New se lit « nouveau job ». jobs.NewJob bégaie, util ne dit rien de ce que fournit le package, et un nom de package est en minuscules, sans majuscule interne."
    concept: go-package-naming
---

## Pourquoi c'est important

Relay tient dans un seul fichier `main.go` de 2 000 lignes. Tout est visible depuis partout : le handler HTTP modifie directement les champs internes de la file, et un test qui vérifie le format des jobs doit démarrer tout le serveur. Personne n'ose plus rien renommer, parce que n'importe quelle fonction peut être utilisée n'importe où.

Les **packages** découpent le code en morceaux qui ne montrent que ce qu'ils veulent bien exporter. Les **modules** regroupent ces packages, les versionnent et déclarent leurs dépendances. C'est la base de toute application Go de plus d'un fichier, et de tout framework comme Laravel Go.

## Dépôt, module, package

Trois notions, de la plus large à la plus fine :

- un **dépôt** (*repository*) : l'endroit où le code est stocké dans un gestionnaire de versions ;
- un **module** : un ensemble de packages distribué et versionné **comme une unité** ; en pratique, un module par dépôt ;
- un **package** : un répertoire de fichiers `.go`.

::checkpoint{id="c1"}

## Le fichier go.mod

Un répertoire devient la racine d'un module quand il contient un `go.mod`, créé avec `go mod init CHEMIN` :

```text
module github.com/acme/relay

go 1.27

require (
	github.com/shopspring/decimal v1.3.1
	golang.org/x/sys v0.25.0 // indirect
)
```

- **`module`** : le **chemin du module**, son identifiant unique, en général l'adresse de son dépôt. Il préfixe tous les chemins d'import du module.
- **`go`** : la version minimale de Go et le **niveau de langage** du module.
- **`require`** : les modules dont il dépend, avec leur version minimale. `// indirect` marque une dépendance de dépendance ; c'est un simple commentaire, sans effet.

La directive `go` a un effet concret. Depuis Go 1.22, une boucle `for` crée une nouvelle variable à chaque tour, mais **seulement** dans les modules dont le `go.mod` déclare `go 1.22` ou plus. Chaque module garde ainsi la sémantique pour laquelle il a été écrit. Si la directive demande une version plus récente que celle installée, Go 1.21 et suivants téléchargent la chaîne d'outils nécessaire ; la directive `toolchain` et la variable `GOTOOLCHAIN` règlent ce comportement (`GOTOOLCHAIN=local` l'interdit).

::checkpoint{id="c2"}

## Exporter : la majuscule

Pas de mot-clé `public` ni `private` : un identifiant de niveau package (constante, variable, type, fonction, méthode, champ) qui commence par une **majuscule** est exporté ; sinon, il n'est visible que dans son propre package.

```go
package jobs

var ErrInvalid = errors.New("invalid job") // exporté

type Job struct {
	ID       string // champ exporté
	priority int    // champ visible seulement dans le package jobs
}

func validPriority(p int) bool { return p >= 1 && p <= 5 } // non exporté
```

Tout ce que tu exportes fait partie de ton **API** : il faudra le documenter et le garder compatible. Exporte le minimum.

## Créer et importer un package

Chaque fichier commence par sa **clause package**. Tous les fichiers d'un répertoire portent la même. Pour l'utiliser ailleurs, on l'importe par son **chemin** : le chemin du module suivi du répertoire.

```go
// fichier main.go, à la racine du module github.com/acme/relay
import (
	"github.com/acme/relay/jobs"
	textfmt "github.com/acme/relay/text-format" // alias explicite
)

func main() {
	j, err := jobs.New("j1", 2)
	// …
	fmt.Println(textfmt.Job(j))
}
```

Le nom utilisé dans le code est celui de la **clause package**, pas celui du répertoire. Ils sont presque toujours identiques ; quand ils diffèrent (un répertoire `text-format`, impossible comme identifiant), écris un alias explicite pour que le lecteur ne se demande pas d'où vient `textfmt`.

::checkpoint{id="c3"}

Les imports sont **par fichier** : chaque fichier importe ce qu'il utilise, et un import inutilisé est une erreur de compilation.

## Nommer ses packages

- Un nom **court, en minuscules**, qui dit ce que le package **fournit** : `jobs`, `queue`, `textfmt`. Pas `util`, `common` ou `helpers`, qui ne disent rien et attirent tout.
- Le nom du package fait partie de chaque appel : **ne le répète pas** dans les identifiants. `jobs.New` plutôt que `jobs.NewJob`, `queue.Push` plutôt que `queue.QueuePush`.
- Pour un conflit de noms (deux packages `rand`), un **alias** : `crand "crypto/rand"`. Évite le point (`. "fmt"`, qui rend l'origine des noms invisible) ; le blank import (`_ "pkg"`) importe seulement pour les effets de bord du package.

::checkpoint{id="c4"}

> **Sous le capot :** la sémantique des boucles par module se vérifie en deux lignes. Dans le bac à sable du cours (Go 1.27.2, `GOTOOLCHAIN=local`), le même programme qui garde `&v` à chaque tour affiche `true 3 3 3` (une seule variable) avec `go 1.21` dans le `go.mod`, et `false 1 2 3` (une variable par tour) avec `go 1.22`. Avec `go 1.99`, la commande refuse de compiler : « go.mod requires go >= 1.99 (running go 1.27.2; GOTOOLCHAIN=local) ». C'est ce mécanisme, le niveau de langage par module, qui a permis à Go de changer la règle des boucles sans casser les dépendances écrites avant.

> **Si tu viens de Java/Groovy :** un package Go ressemble à un package Java, mais la visibilité n'a que deux niveaux (exporté ou non, par la majuscule), sans `protected` ni `private` de classe : l'unité d'encapsulation est le **package**, pas la classe. Un module Go est l'équivalent d'un artefact Maven (`groupId:artifactId:version`) ; le chemin de module joue le rôle du `groupId` en nom de domaine inversé. Le `go.mod` est un `pom.xml` ou un `build.gradle` réduit aux dépendances, sans plugins ni phases de build. En Grails, le découpage se fait souvent par couche (`controllers/`, `services/`, `domain/`) ; en Go, on découpe par **fonctionnalité** (leçon 2).

> **Dans Laravel Go :** « Your application's Go module is always named app » : les packages de ton application s'importent donc par des chemins comme `app/models`, et un répertoire `billing` que tu ajoutes devient le package `app/billing`. Ceux du framework ont des chemins `go.laravel.com/…` (`go.laravel.com/web`, `go.laravel.com/model`). La documentation reprend aussi la règle de nommage de cette leçon : « Name each package for what it provides, such as billing with a billing.Charge function, not for the kind of code it holds (like util) ». Le framework exige Go 1.27 ou plus : c'est la directive `go` du `go.mod` qui l'impose ([Directory Structure](https://laravel.com/go/docs/structure), [Installation](https://laravel.com/go/docs/installation)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Tout exporter « au cas où »** : chaque identifiant exporté est une promesse de compatibilité.
- **Un package `util`** : il grossit sans fin et crée des dépendances partout.
- **Un nom de package différent du répertoire sans alias** : le lecteur cherche d'où vient le nom.
- **Une majuscule dans un chemin de module** : il est sensible à la casse ; évite les majuscules.
- **Oublier que `go` dans le go.mod change le langage** : monter la version peut changer le comportement des boucles.

## À retenir

- Dépôt ⊃ module ⊃ package ; le module est l'unité de version.
- `go.mod` : `module` (le chemin), `go` (version minimale et niveau de langage), `require`.
- Majuscule = exporté ; le package est l'unité d'encapsulation.
- Chemin d'import = chemin du module + répertoire ; nom = clause package.
- Des noms de package courts, utiles, sans bégaiement.

## Pour aller plus loin

- [Référence des modules Go : go.mod](https://go.dev/ref/mod#go-mod-file)
- [Le blog Go : Package names](https://go.dev/blog/package-names)
- [La documentation sur les chaînes d'outils (toolchain, GOTOOLCHAIN)](https://go.dev/doc/toolchain)

> **Source :** *Learning Go*, 2e éd., chapitre 10, pages 247 à 255.
