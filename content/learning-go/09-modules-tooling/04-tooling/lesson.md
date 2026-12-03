---
id: go-ch09-l04
title: "L'outillage : linters, embed, go generate, build info et contraintes de build"
source: { chapter: 11, pages: "287-310" }
duration_min: 50
concepts:
  - id: go-run-install
    label: "go run compile et lance un programme sans garder le binaire ; go install outil@version installe un outil dans GOBIN ; depuis Go 1.24, la directive tool du go.mod versionne les outils du projet, lancés avec go tool"
  - id: go-vet-linters
    label: "go vet signale des erreurs probables (format Printf, copie de verrou…) ; staticcheck, revive et golangci-lint vont plus loin ; govulncheck cherche les vulnérabilités connues que ton code appelle vraiment"
  - id: go-embed
    label: "//go:embed copie des fichiers dans le binaire, dans une variable de package de type string, []byte ou embed.FS ; un répertoire exclut les fichiers commençant par . ou _, sauf avec /* (premier niveau) ou all: (tous les niveaux)"
  - id: go-generate
    label: "go generate exécute les commandes des commentaires //go:generate (protoc, stringer…) ; le code généré se commite, et la génération s'automatise avant le build"
  - id: go-buildinfo
    label: "Chaque binaire contient ses informations de build : version de Go, modules et versions, réglages, révision Git ; go version -m les affiche, runtime/debug.ReadBuildInfo les lit depuis le programme"
  - id: go-build-tags
    label: "GOOS et GOARCH choisissent la plateforme cible ; un fichier est réservé à une plateforme par un suffixe de nom (_windows, _arm64) ou par une contrainte //go:build placée avant la clause package"
glossary:
  - term: "linter"
    definition: "Outil qui analyse le code source sans l'exécuter et signale des erreurs probables ou du code peu idiomatique."
  - term: "directive"
    definition: "Commentaire spécial lu par les outils Go, écrit sans espace après // : //go:embed, //go:generate, //go:build."
  - term: "contrainte de build"
    definition: "Condition booléenne (//go:build linux && !arm64) qui décide si un fichier fait partie de la compilation."
  - term: "compilation croisée"
    definition: "Produire un binaire pour un autre système ou un autre processeur que la machine qui compile, en fixant GOOS et GOARCH."
visuals: []
labs: [go-ch09-l04-lab-help-system]
xp: 50
checkpoints:
  - id: c1
    type: single
    prompt: "Ce code compile, et go vet ne dit rien. banner.txt contient « Relay ». Qu'affiche `fmt.Printf(\"%q\\n\", banner)` ?"
    code: |
      import _ "embed"

      // go:embed banner.txt
      var banner string
    choices:
      - "\"Relay\\n\""
      - "\"\" : avec un espace après //, ce n'est plus une directive, juste un commentaire ; banner garde sa valeur zéro"
      - "Une erreur de compilation : pattern banner.txt: no matching files"
      - "Une panique au démarrage"
    answer: 1
    explanation: "Vérifié avec Go 1.27 : banner vaut \"\", et ni le compilateur ni go vet ne le signalent. Une directive s'écrit //go:embed, collée."
    concept: go-embed
  - id: c2
    type: single
    prompt: "Le répertoire help contient a.txt, _order.txt, .hidden, sub/v.txt et sub/_s.txt. Quels fichiers contient `//go:embed help/*` ?"
    choices:
      - "help/a.txt et help/sub/v.txt"
      - "help/.hidden, help/_order.txt, help/a.txt et help/sub/v.txt"
      - "Les cinq fichiers"
      - "Seulement help/a.txt"
    answer: 1
    explanation: "Vérifié avec Go 1.27 : `help` donne [help/a.txt help/sub/v.txt] ; `help/*` ajoute les fichiers cachés du premier niveau ; `all:help` ajoute aussi help/sub/_s.txt."
    concept: go-embed
  - id: c3
    type: single
    prompt: "Un package contient open_unix.go et open_windows.go, qui déclarent tous deux `func open() string`. Que donne `GOOS=windows go build` ?"
    choices:
      - "Il compile open_windows.go seulement"
      - "« open redeclared in this block » : unix n'est pas un suffixe de nom reconnu, donc open_unix.go est compilé partout"
      - "Il compile open_unix.go seulement"
      - "Il refuse de compiler pour Windows depuis Linux"
    answer: 1
    explanation: "Vérifié avec Go 1.27. Les suffixes de nom reconnus sont des valeurs de GOOS et de GOARCH. unix existe comme contrainte //go:build unix, pas comme suffixe : il faut l'écrire dans le fichier."
    concept: go-build-tags
  - id: c4
    type: single
    prompt: "Tu génères du code avec stringer. Le livre conseille :"
    choices:
      - "De ne jamais commiter le code généré, et de lancer go generate à chaque build en CI"
      - "De commiter le code généré, et d'automatiser go generate avant go build (par exemple dans le Makefile)"
      - "De remplacer go generate par un Makefile"
      - "De modifier le code généré à la main quand il ne convient pas"
    answer: 1
    explanation: "Commiter permet de lire tout le code et de compiler sans installer protoc ou stringer. Automatiser évite d'oublier de régénérer. Exceptions : un outil qui ne produit pas un résultat identique à chaque fois, ou trop lent."
    concept: go-generate
  - id: c5
    type: single
    prompt: "Un serveur tourne depuis des mois avec un binaire dont personne ne connaît la version. Une faille est publiée dans une bibliothèque. Que fais-tu d'abord ?"
    choices:
      - "Recompiler et redéployer par sécurité"
      - "`go version -m binaire` pour lire les modules et versions compilés dedans, ou `govulncheck -mode binary binaire`"
      - "Chercher dans l'historique Git"
      - "Rien : Go n'est pas concerné par les failles de bibliothèques"
    answer: 1
    explanation: "Chaque binaire Go contient ses informations de build : modules, versions, empreintes, révision Git. govulncheck sait les lire directement."
    concept: go-buildinfo
---

## Pourquoi c'est important

Relay part en production. Trois questions arrivent la même semaine :

- le binaire doit contenir ses gabarits d'e-mail et son aide, sans fichiers à copier à côté ;
- l'équipe sécurité demande quelles versions de bibliothèques tournent sur le serveur ;
- un développeur sous Windows ne peut plus compiler le projet.

La chaîne d'outils de Go répond aux trois. Cette leçon passe en revue les outils que tu utiliseras chaque semaine, et les pièges qui ne produisent aucun message d'erreur.

## Lancer et installer

`go run main.go` compile le programme dans un répertoire temporaire, le lance, puis efface le binaire. Pratique pour un essai : Go s'utilise alors comme un langage de script.

`go install` télécharge le code d'un outil, le compile et place le binaire dans `GOBIN` (par défaut `~/go/bin`) :

```
$ go install github.com/rakyll/hey@latest
```

Depuis Go 1.24, après la parution du livre, un projet peut aussi **versionner ses outils** dans son `go.mod`, avec une directive `tool`, et les lancer avec `go tool nom`. Vérifié dans le bac à sable : avec `tool lab/cmd/hello` dans le `go.mod`, `go tool hello` affiche `hello from tool`.

## Les linters

`go vet` fait partie de Go. Il signale des erreurs probables, comme un format qui ne correspond pas à son argument :

```
main.go:8:14: fmt.Printf format %d has arg "x" of wrong type string
```

D'autres outils vont plus loin. Le livre conseille de les adopter dans cet ordre :

1. **`go vet`**, obligatoire dans le build ;
2. **`staticcheck`**, plus de 150 vérifications et très peu de faux positifs. Il trouve par exemple `s := fmt.Sprintf("Hello")`, inutile (S1039), et une erreur affectée mais jamais lue (SA4006). `go vet` laisse passer les deux ;
3. **`revive`**, configurable, pour le style ;
4. **`golangci-lint`**, qui en regroupe plus de 50, à configurer avec l'équipe dans un `.golangci.yml` commité.

Un linter peut se tromper : tu n'es pas obligé de suivre chaque suggestion. Pour en ignorer une, ajoute le commentaire prévu par l'outil, avec la raison.

Les failles de sécurité demandent un outil à part : **`govulncheck`**. Il compare tes dépendances à la base de vulnérabilités de l'équipe Go, et ne signale fortement que celles dont ton code **appelle** la fonction fautive, avec la ligne d'appel. Le livre conseille ensuite le plus petit changement possible : `go get -u=patch`.

## Embarquer des fichiers

Un programme Go se livre en un seul binaire. Pour garder cet avantage quand il a besoin de fichiers (gabarits, aide, données), on les **embarque** :

```go
import _ "embed"

//go:embed passwords.txt
var passwords string
```

Deux conditions :

- importer `embed`. Avec un `_` si tu n'utilises pas `embed.FS` ;
- placer la directive juste au-dessus d'une variable **de package**, de type `string`, `[]byte` ou `embed.FS`.

Le chemin est vérifié à la compilation : un fichier absent donne une erreur, pas une variable vide. Mais la directive doit être **exacte** :

::checkpoint{id="c1"}

Pour un répertoire, on utilise `embed.FS`, un système de fichiers en lecture seule qui implémente `fs.FS`. On le parcourt avec `fs.WalkDir` et on le lit avec `ReadFile`. Le nom du répertoire fait partie des chemins : on lit `help/jobs.txt`, pas `jobs.txt`. Vérifié : `ReadFile("a.txt")` sur `//go:embed help` répond `open a.txt: file does not exist`.

Les fichiers dont le nom commence par `.` ou `_` sont **ignorés** quand on embarque un répertoire. Deux façons de les inclure :

::checkpoint{id="c2"}

Autre piège vérifié avec Go 1.27 : `//go:embed help/*` échoue si un sous-répertoire ne contient que des fichiers ignorés : `cannot embed directory help/sub: contains no embeddable files`.

## Générer du code

`go generate` ne fait rien par lui-même. Il cherche les commentaires `//go:generate` et exécute leurs commandes, dans le répertoire du fichier :

```go
//go:generate stringer -type=Direction
```

On s'en sert pour produire du code à partir d'un schéma (protobuf avec `protoc`) ou d'un type (`stringer`, qui écrit la méthode `String` d'une énumération). Les commandes reçoivent des variables comme `$GOFILE` et `$GOPACKAGE`, et `go generate -n` les affiche sans les lancer. Vérifié dans le bac à sable : `echo "GOFILE=$GOFILE GOPACKAGE=$GOPACKAGE"` affiche `GOFILE=d.go GOPACKAGE=lab`.

::checkpoint{id="c4"}

## Ce que sait un binaire

Chaque binaire construit par `go build` contient ses informations de build. `go version -m` les affiche :

```
app: go1.27.2
	path	lab
	mod	lab	(devel)
	build	-ldflags="-X main.version=1.4.2"
	build	CGO_ENABLED=1
	build	GOARCH=arm64
	build	GOOS=linux
```

Dans un dépôt Git, on y trouve aussi `vcs.revision`, `vcs.time` et `vcs.modified`. Le livre cite Log4j : en Java, il a fallu chercher partout quelle version tournait. En Go, la liste est dans le binaire, et `govulncheck -mode binary` la lit directement. Depuis le programme, `runtime/debug.ReadBuildInfo()` renvoie les mêmes informations.

::checkpoint{id="c5"}

## Compiler pour une autre plateforme

Un binaire Go est natif : il ne fonctionne que sur un système et un processeur. Mais compiler pour un autre est trivial : il suffit de fixer `GOOS` et `GOARCH`.

```
$ GOOS=linux GOARCH=amd64 go build
```

Vérifié dans le bac à sable, sous Linux : `GOOS=darwin go build` produit un binaire qui commence par les octets `cf fa ed fe`, la signature d'un exécutable Mach-O de macOS.

Quand une plateforme a besoin de code différent, deux outils réservent un fichier à certaines plateformes :

- **le nom du fichier** : `open_windows.go`, `cpu_arm64.go`, `x_windows_arm64.go`. Seules les valeurs de `GOOS` et `GOARCH` comptent comme suffixes ;
- **une contrainte de build** en tête du fichier, avant la clause `package` et suivie d'une ligne vide : `//go:build linux || darwin`. Elle accepte `&&`, `||`, `!`, les parenthèses, les versions de Go (`go1.22`), les méta-contraintes `unix` et `cgo`, et des étiquettes à toi, activées avec `-tags`. `//go:build ignore` exclut un fichier.

::checkpoint{id="c3"}

Le lab de cette leçon réunit ces pièges : quatre bugs, aucun message du compilateur sous Linux.

> **Sous le capot :** le package `go/build` applique les mêmes règles que `go build`, et on peut l'interroger depuis un test : `ctx := build.Default; ctx.GOOS = "windows"; p, _ := ctx.ImportDir(".", 0)` donne dans `p.GoFiles` les fichiers compilés pour Windows. C'est ainsi que le lab vérifie quatre plateformes sans les compiler. De même, `go list -f '{{.EmbedFiles}}'` affiche les fichiers qu'une directive `//go:embed` a retenus : le moyen le plus rapide de voir qu'un `_order.txt` manque. Enfin, `-ldflags "-X main.version=1.4.2"` remplace à l'édition de liens la valeur d'une variable `string` de package : vérifié, le programme affiche `version 1.4.2`, et `go version -m` garde la trace du drapeau.

> **Si tu viens de Java/Groovy :** `//go:embed` remplace les ressources du classpath (`getResourceAsStream`), mais tout est vérifié à la compilation. `go generate` ressemble aux plug-ins de génération de Maven ou Gradle et aux processeurs d'annotations, sauf qu'il ne s'exécute **jamais** tout seul pendant le build. Les linters jouent le rôle de SpotBugs, Checkstyle ou PMD, et `govulncheck` celui de l'OWASP Dependency-Check, en plus précis puisqu'il suit les appels. Il n'y a pas de JVM : un binaire par plateforme, mais la compilation croisée tient en deux variables d'environnement.

> **Dans Laravel Go :** la documentation de déploiement résume les avantages du binaire unique : « Your application compiles to a single binary, with your migrations, seeders, and views built in », et pour un serveur différent de ta machine : `GOOS=linux GOARCH=amd64 go build -o app .` ([Deployment](https://laravel.com/go/docs/deployment)). Un package réutilisable embarque ses propres vues : « embed your package's views with //go:embed » ([Packages](https://laravel.com/go/docs/packages)). Et avant chaque pull request, la documentation recommande `go test ./...`, `gofmt -w .` et `go vet ./...` ([Development](https://laravel.com/go/docs/development)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Un espace dans une directive** (`// go:embed`, `// go:build`) : elle devient un commentaire, sans aucun message.
- **Oublier `all:`** : les fichiers `.` et `_` d'un répertoire ne sont pas embarqués.
- **Oublier le nom du répertoire** dans `ReadFile` : les chemins d'un `embed.FS` le contiennent.
- **Nommer un fichier `_unix.go`** en croyant le réserver à Unix : il faut `//go:build unix`.
- **Ne pas commiter le code généré**, ou oublier de régénérer avant le build.

## À retenir

- `go vet` toujours, puis `staticcheck` ; `govulncheck` dans chaque build.
- `//go:embed` met des fichiers dans le binaire ; `all:` pour les fichiers cachés.
- `go generate` lance des générateurs ; le résultat se commite.
- `go version -m` dit ce qu'un binaire contient ; `debug.ReadBuildInfo` le dit au programme.
- `GOOS`/`GOARCH` pour la cible ; suffixe de nom ou `//go:build` pour le code propre à une plateforme.

## Pour aller plus loin

- [La documentation du package embed](https://pkg.go.dev/embed)
- [Contraintes de build (go/build)](https://pkg.go.dev/go/build#hdr-Build_Constraints)
- [Le blog Go : Generating code](https://go.dev/blog/generate)
- [Tutoriel : Find and fix vulnerable dependencies with govulncheck](https://go.dev/doc/tutorial/govulncheck)
- [Les vérifications de staticcheck](https://staticcheck.dev/docs/checks/)

> **Source :** *Learning Go*, 2e éd., chapitre 11, pages 287 à 310.
