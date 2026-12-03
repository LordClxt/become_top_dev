---
id: go-ch09-l02
title: "Organiser un module : documentation, internal, cycles et init"
source: { chapter: 10, pages: "255-264" }
duration_min: 45
concepts:
  - id: go-doc-comments
    label: "Un commentaire placé juste avant une déclaration la documente ; il commence par le nom de ce qu'il décrit ; go doc et pkg.go.dev l'affichent, avec titres (#), listes, blocs de code indentés et liens [Nom]"
  - id: go-internal-package
    label: "Un package situé sous un répertoire internal ne peut être importé que par le code situé sous le parent de ce répertoire : le compilateur refuse les autres (« use of internal package … not allowed »)"
  - id: go-import-cycle
    label: "Go interdit les dépendances circulaires entre packages (« import cycle not allowed ») ; on les casse en fusionnant les packages, en extrayant ce qu'ils partagent dans un troisième, ou en inversant la dépendance avec une interface"
  - id: go-module-layout
    label: "Un petit module tient dans un package ; une application garde un main minimal et range son code par fonctionnalité (jobs, queue, web), pas par couche (models, services)"
  - id: go-type-alias
    label: "type Ancien = Nouveau déclare un alias : le même type sous deux noms, avec les mêmes méthodes, ce qui permet de renommer un type exporté sans casser ses utilisateurs"
  - id: go-init
    label: "Les variables de package sont initialisées dans l'ordre de leurs dépendances, puis les fonctions init s'exécutent avant main, implicitement : à éviter, sauf pour initialiser des valeurs de package qui ne changeront plus"
glossary:
  - term: "commentaire de documentation"
    definition: "Commentaire placé juste avant une déclaration de niveau package (ou la clause package), sans ligne vide, qui sert de documentation."
  - term: "internal"
    definition: "Nom de répertoire spécial : ce qu'il contient n'est importable que depuis le sous-arbre de son parent."
  - term: "alias de type"
    definition: "Deuxième nom pour un type existant (type A = B). Contrairement à type A B, aucun nouveau type n'est créé."
visuals: [go-ch09-import-rules]
labs: [go-ch09-l02-lab-break-the-cycle]
xp: 50
checkpoints:
  - id: c1
    type: single
    prompt: "Dans le module github.com/acme/relay, quel package peut importer `github.com/acme/relay/jobs/internal/codec` ?"
    choices:
      - "github.com/acme/relay/cmd/relay"
      - "github.com/acme/relay/jobs/store"
      - "github.com/acme/relay/web"
      - "N'importe quel package du même module"
    answer: 1
    explanation: "Seul le code situé sous jobs, le parent du répertoire internal, peut l'importer : jobs, jobs/store et leurs sous-packages. cmd/relay et web sont refusés, même dans le même module."
    concept: go-internal-package
  - id: c2
    type: single
    prompt: "Le package jobs importe queue (pour la méthode `Job.Submit(q *queue.Queue)`), et queue importe jobs (pour stocker des `jobs.Job`). Le compilateur répond « import cycle not allowed ». Quelle correction est la plus simple ?"
    choices:
      - "Ajouter un blank import pour casser le cycle"
      - "Déplacer Submit dans le package queue (queue.Submit ou q.Push(j)) : jobs n'a plus besoin d'importer queue"
      - "Copier le type Job dans queue"
      - "Mettre les deux packages sous internal"
    answer: 1
    explanation: "Le cycle vient d'une seule fonction placée du mauvais côté. On la déplace là où sont ses dépendances. Si deux packages partagent vraiment beaucoup, on les fusionne, ou on extrait la partie commune dans un troisième package."
    concept: go-import-cycle
  - id: c3
    type: code-output
    prompt: "Dans quel ordre Go initialise-t-il ce programme ?"
    code: |
      package main

      import "fmt"

      var B = trace("B", A+1)
      var A = trace("A", 1)

      func trace(name string, v int) int {
      	fmt.Println("var", name)
      	return v
      }

      func init() { fmt.Println("init 1") }
      func init() { fmt.Println("init 2") }

      func main() { fmt.Println("main", A, B) }
    answer: |
      var A
      var B
      init 1
      init 2
      main 1 2
    explanation: "B dépend de A : Go initialise A d'abord, quel que soit l'ordre d'écriture. Viennent ensuite les fonctions init, dans l'ordre où elles apparaissent, puis main. Tout cela se passe avant main, sans appel visible."
    concept: go-init
  - id: c4
    type: single
    prompt: "Tu veux renommer le type exporté `jobs.Task` en `jobs.Job` sans casser les programmes qui utilisent encore `jobs.Task`. Que garder ?"
    choices:
      - "type Task Job : un nouveau type défini à partir de Job"
      - "type Task = Job : un alias, le même type sous deux noms, avec les mêmes méthodes"
      - "var Task = Job"
      - "Rien : Go met à jour les appelants automatiquement"
    answer: 1
    explanation: "type Task Job créerait un type différent, sans les méthodes de Job, et les appelants ne pourraient pas passer un Task là où un Job est attendu. L'alias garde un seul type : les deux noms sont interchangeables."
    concept: go-type-alias
---

## Pourquoi c'est important

Relay est maintenant découpé en packages (leçon 1). Trois problèmes apparaissent vite :

- une équipe voisine importe `relay/jobs/codec`, un détail d'implémentation, et chaque changement de format casse son service ;
- `jobs` importe `queue`, `queue` importe `jobs`, et le compilateur refuse de construire le projet ;
- un nouveau développeur ne sait pas à quoi sert chaque package, et doit lire tout le code.

Go donne un outil pour chacun : la **documentation** dans le code, le répertoire **`internal`**, et l'interdiction des **cycles**, qui force une structure claire.

## Documenter dans le code

Un commentaire placé **juste avant** une déclaration, sans ligne vide, la documente. Il commence par le nom de ce qu'il décrit :

```go
// Package jobs définit les jobs de Relay et leur validation.
package jobs

// New crée un job valide, ou renvoie une erreur qui enveloppe [ErrInvalid].
//
// La priorité va de 1 (urgent) à 5.
func New(id string, priority int) (Job, error)
```

- un paragraphe vide sépare les paragraphes ; `# Titre` crée un titre ; une ligne indentée est un bloc de code ; `- ` une liste ;
- `[ErrInvalid]` ou `[queue.Queue]` créent des liens ;
- le commentaire du package va avant la clause `package`, dans un seul fichier (souvent `doc.go` quand il est long).

`go doc jobs.New` l'affiche dans le terminal, et pkg.go.dev le publie pour les modules publics. Documente **tout ce qui est exporté**.

## internal : un package réservé

Un package situé sous un répertoire nommé **`internal`** ne peut être importé que par le code situé **sous le parent** de ce répertoire. Le compilateur refuse tous les autres, y compris dans le même module. Choisis un package importateur et un package importé dans le visuel ci-dessous :

::visual{id="go-ch09-import-rules"}

::checkpoint{id="c1"}

C'est l'outil pour partager du code entre plusieurs packages d'un module **sans** l'ajouter à l'API publique.

## Pas de cycles

Si `jobs` importe `queue` et `queue` importe `jobs`, directement ou à travers d'autres packages, la compilation échoue : `import cycle not allowed`. C'est voulu : les cycles ralentissent la compilation et emmêlent le code. Trois sorties :

1. **déplacer** la fonction qui crée le cycle du côté de ses dépendances ;
2. **fusionner** les deux packages, s'ils sont si liés qu'ils n'en forment qu'un ;
3. **extraire** ce qu'ils partagent dans un troisième package, ou **inverser** la dépendance avec une interface déclarée chez l'utilisateur (module 6).

::checkpoint{id="c2"}

## Organiser un module

- Un petit module (une bibliothèque) tient souvent dans **un seul package**, à la racine.
- Une application garde un `main` minimal (dans `cmd/nom/` si le module produit plusieurs programmes) qui assemble les packages.
- Découpe par **fonctionnalité** (`jobs`, `queue`, `web`), pas par couche (`models`, `services`, `controllers`) : un changement de fonctionnalité touche alors un seul package.
- Le livre met en garde contre les gabarits de répertoires « standard » qui circulent sur internet : ce ne sont pas des règles de Go, et ils ajoutent souvent des niveaux inutiles.

## Renommer sans casser

Un identifiant exporté est une promesse. Pour renommer sans casser les utilisateurs, on garde l'ancien nom en plus du nouveau :

- une **fonction** : l'ancienne appelle la nouvelle ;
- une **constante** : `const OldName = NewName` ;
- un **type** : un **alias**, `type Task = Job`. C'est le même type sous deux noms, avec les mêmes méthodes. Il n'existe pas d'alias pour une variable ou un champ de struct.

::checkpoint{id="c4"}

## Éviter init

Une fonction `func init()` (sans paramètre ni résultat) s'exécute automatiquement au chargement du package, après l'initialisation de ses variables, et avant `main`. Un package peut en avoir plusieurs. Le problème : rien dans le code appelant ne montre qu'elle s'exécute. Le livre recommande de **l'éviter**, sauf pour initialiser des variables de package qui ne changeront plus (une table, une expression régulière). Les anciens « blank imports » qui enregistrent un pilote par effet de bord (`_ "github.com/lib/pq"`) sont un motif à ne pas reproduire : préfère un enregistrement explicite.

::checkpoint{id="c3"}

> **Sous le capot :** messages et ordre vérifiés avec Go 1.27. Importer `jobs/internal/codec` depuis `cmd/relay` donne `use of internal package lab/jobs/internal/codec not allowed`, alors que `jobs/store` compile. Deux packages qui s'importent mutuellement donnent `imports lab/b from a.go` / `imports lab/a from b.go: import cycle not allowed`. Pour l'initialisation, la spécification ne garantit pas l'ordre des fichiers, mais la commande `go` les présente au compilateur triés par nom : les `init` de `a.go` passent avant ceux de `b.go`. Les variables, elles, suivent leurs dépendances, quel que soit le fichier. Enfin, `fmt.Printf("%T", v)` sur une valeur déclarée avec l'alias `Bar` affiche `main.Foo` : l'alias n'existe que dans le code source.

> **Si tu viens de Java/Groovy :** Java autorise les cycles entre packages (et Grails en crée facilement entre services) ; Go les refuse, ce qui force une hiérarchie claire. `internal` ressemble aux modules Java (JPMS), où seuls les packages listés dans `exports` sont visibles de l'extérieur, mais sans fichier de déclaration : c'est le nom du répertoire qui fait la règle. La doc Go est du texte simple dans les commentaires, sans balises `@param` ni `@return` comme en Javadoc. Et `init` rappelle les blocs `static { }` Java : du code exécuté implicitement au chargement, avec les mêmes défauts.

> **Dans Laravel Go :** la documentation de la structure d'une application tranche sur `internal` : « Put them at the root rather than in an internal directory, because no other module imports your application » : une application n'a pas d'API publique à protéger. Les packages du framework, eux, sont importés par toutes les applications, et c'est là que la frontière entre API publique et détails internes compte ([Directory Structure](https://laravel.com/go/docs/structure)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Un commentaire qui ne commence pas par le nom** : il se lit mal dans `go doc`, et les outils le signalent.
- **Exposer un détail d'implémentation** hors d'`internal` : quelqu'un finira par l'importer.
- **Casser un cycle en copiant du code** : deux copies divergeront.
- **Découper par couche** : chaque fonctionnalité touche tous les packages, et les cycles apparaissent.
- **Un `init` qui fait des entrées-sorties** (ouvrir une base, lire un fichier) : invisible, impossible à tester, et il s'exécute même dans les tests.

## À retenir

- Un commentaire juste avant une déclaration la documente ; il commence par son nom.
- `internal` réserve un package au sous-arbre de son parent.
- Pas de cycles d'imports : déplacer, fusionner ou extraire.
- Découper par fonctionnalité ; un `main` minimal.
- `type Ancien = Nouveau` renomme un type sans casser.
- `init` s'exécute implicitement : à éviter.

## Pour aller plus loin

- [Go Doc Comments](https://go.dev/doc/comment)
- [Organizing a Go module](https://go.dev/doc/modules/layout)
- [La spécification : initialisation des packages](https://go.dev/ref/spec#Package_initialization)

> **Source :** *Learning Go*, 2e éd., chapitre 10, pages 255 à 264.
