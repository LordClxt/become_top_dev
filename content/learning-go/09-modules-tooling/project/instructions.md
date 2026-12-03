## Contexte

Relay part en production, et trois problèmes apparaissent :

- lancé depuis `/usr/local/bin`, il s'arrête aussitôt : `open config/defaults/relay.json: no such file or directory`. Il lit ses valeurs par défaut sur le disque, avec un chemin relatif ;
- les drivers de file vivent dans une map globale remplie par `init`. Les tests ne peuvent pas en avoir deux versions, et un doublon fait paniquer le programme au démarrage ;
- l'équipe sécurité demande quelle version tourne, et avec quelles dépendances. Personne ne sait répondre.

Le module est découpé en trois packages : `lab/config`, `lab/drivers` et le package racine `lab`.

## Jalon 1 : une configuration embarquée (`config/config.go`)

- **`Defaults()`** renvoie le contenu de `config/defaults/relay.json`, **embarqué** dans le binaire avec `//go:embed`. Les tests l'appellent depuis un autre répertoire.
- **`Load(fsys fs.FS)`** part de `Defaults()` et applique chaque fichier `conf.d/*.json` de `fsys`, **dans l'ordre alphabétique** :
  - un fichier ne remplace que les champs qu'il contient : `{"workers": 8}` garde `queue` et `retries` ;
  - un fichier dont le nom commence par `_` est désactivé ;
  - un champ inconnu (`{"worker": 8}`) est une erreur. Toute erreur d'un fichier commence par son chemin : `conf.d/50-bad.json: json: unknown field "worker"` ;
  - un `fsys` sans `conf.d` donne les valeurs par défaut ;
  - si `Workers` vaut moins de 1 à la fin, renvoie une erreur qui enveloppe `ErrInvalid`.

## Jalon 2 : un registre explicite, sans init (`drivers/drivers.go`)

Supprime la map globale et la fonction `init`. À la place :

- **`Registry`**, dont la **valeur zéro** fonctionne et qui supporte des appels concurrents ;
- **`(*Registry).Register(name, f)`** : un nom déjà pris renvoie `a: driver already registered`, qui enveloppe **`ErrDuplicate`**, au lieu de paniquer ;
- **`(*Registry).Names()`** : les noms, triés ;
- **`(*Registry).Open(name, cfg)`** : un nom inconnu renvoie une erreur qui enveloppe **`ErrUnknown`** et liste les drivers disponibles : `"redis" (available: log, memory)` ;
- **`Builtin()`** renvoie un **nouveau** registre qui contient `memory` et `log`.

Un test parcourt tout le module : aucun fichier ne doit plus déclarer de fonction `init`.

## Jalon 3 : un binaire qui dit ce qu'il est (`version.go`, `relay.go`)

- **`Version(bi *debug.BuildInfo)`**, dans cet ordre de priorité :
  1. la variable `version` si elle n'est pas vide (remplie par `go build -ldflags "-X lab.version=v1.4.2"`) ;
  2. `bi.Main.Version` si elle n'est ni vide ni `(devel)` (cas d'un `go install module@v1.3.0`) ;
  3. sinon `dev`, suivi de `+` et des 7 premiers caractères du réglage `vcs.revision` s'il existe, puis de `-dirty` si `vcs.modified` vaut `true`. Un `bi` nil donne `dev`.
- **`About(bi)`** renvoie le rapport de `relay version -m` :
  ```
  relay v2.1.0
  go 1.27.2
  dep example.com/add v1.0.1 => ./add
  dep github.com/acme/tax v1.2.0 => github.com/me/tax v1.2.1
  dep github.com/zeta/log v1.0.0
  ```
  Les dépendances sont triées par chemin, **sans modifier** `bi.Deps`. Un remplacement s'affiche après `=>`, avec sa version s'il en a une.
- **`New(fsys, reg)`** reçoit le registre au lieu d'utiliser un état global.

Lance `go test ./... -run TestM1` (puis `TestM2`, `TestM3`) pour valider jalon par jalon.

### Pour réfléchir

1. Pourquoi `Builtin()` crée-t-elle un nouveau registre à chaque appel, plutôt que de renvoyer une variable de package ?
2. Le livre déconseille `init`. Qu'est-ce que `New(fsys, reg)` rend visible, que `init` cachait ?
3. Laravel Go exige que chaque package soit listé dans `bootstrap/app.go` pour « garder le démarrage transparent ». En quoi est-ce le même choix que ton registre ?
