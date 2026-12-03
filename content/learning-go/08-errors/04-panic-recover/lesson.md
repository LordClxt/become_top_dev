---
id: go-ch08-l04
title: "panic et recover : pour les bugs, pas pour le contrôle"
source: { chapter: 9, pages: "242-245" }
duration_min: 45
concepts:
  - id: go-panic
    label: "Une panique signale une situation que le programme ne sait pas traiter (presque toujours un bug) : la fonction s'arrête, ses defers s'exécutent, puis ceux de l'appelant, jusqu'en haut de la goroutine, et le programme s'arrête avec la pile d'appels"
  - id: go-recover
    label: "recover, appelé directement par une fonction différée, arrête la panique et renvoie sa valeur ; appelé ailleurs (dans une fonction utilitaire, hors panique), il renvoie nil"
  - id: go-goroutine-panic
    label: "Une panique non rattrapée dans n'importe quelle goroutine arrête tout le programme : un recover de main ne protège pas les autres goroutines"
  - id: go-panic-boundary
    label: "On transforme une panique en erreur à la frontière d'une API ou d'un exécuteur de tâches (avec la pile, via runtime/debug.Stack), et on renvoie des erreurs pour tout échec prévisible"
glossary:
  - term: "panique"
    definition: "Arrêt brutal de la fonction en cours, qui remonte la pile en exécutant les defers. Déclenchée par le runtime (index hors limites, map nil) ou par panic(v)."
  - term: "recover"
    definition: "Fonction prédéfinie qui, dans un defer, arrête une panique en cours et renvoie la valeur passée à panic."
visuals: []
labs: [go-ch08-l04-lab-lying-importer]
xp: 50
checkpoints:
  - id: c1
    type: code-output
    prompt: "L'exemple du livre : chaque appel a son propre defer avec recover. Qu'affiche le programme ?"
    code: |
      package main

      import "fmt"

      func div60(i int) {
      	defer func() {
      		if v := recover(); v != nil {
      			fmt.Println(v)
      		}
      	}()
      	fmt.Println(60 / i)
      }

      func main() {
      	for _, val := range []int{1, 2, 0, 6} {
      		div60(val)
      	}
      }
    answer: |
      60
      30
      runtime error: integer divide by zero
      10
    explanation: "La division par zéro panique dans div60(0) ; le defer de cet appel rattrape la panique, affiche sa valeur, et div60 se termine normalement. La boucle de main continue avec 6."
    concept: go-recover
  - id: c2
    type: single
    prompt: "Pour ne pas répéter le code, un collègue écrit `func capture() any { return recover() }` et, dans chaque handler, `defer func() { if p := capture(); p != nil { log(p) } }()`. Que se passe-t-il lors d'une panique ?"
    choices:
      - "La panique est rattrapée et journalisée, comme avec recover directement"
      - "capture renvoie nil : recover n'arrête une panique que s'il est appelé directement par la fonction différée. La panique continue et arrête le programme"
      - "Le compilateur refuse d'appeler recover hors d'un defer"
      - "La panique est rattrapée, mais sa valeur est perdue"
    answer: 1
    explanation: "Vérifié avec Go 1.27 : recover appelé depuis une fonction utilitaire renvoie nil et la panique continue. Rien ne le signale à la compilation. Écris recover() dans la fonction différée elle-même, ou fais de l'utilitaire la fonction différée : defer capture(&err)."
    concept: go-recover
  - id: c3
    type: single
    prompt: "main contient `defer func() { recover() }()`, puis lance `go worker()`, et worker panique. Que se passe-t-il ?"
    choices:
      - "Le recover de main rattrape la panique du worker"
      - "Seule la goroutine worker s'arrête, le reste continue"
      - "Tout le programme s'arrête : la panique remonte les defers de la goroutine worker seulement, et personne ne la rattrape"
      - "La panique est mise en attente jusqu'à la fin de main"
    answer: 2
    explanation: "Chaque goroutine a sa propre pile de defers. Une panique non rattrapée dans n'importe quelle goroutine arrête le programme (code de sortie 2). Chaque goroutine qui peut paniquer doit avoir son propre recover."
    concept: go-goroutine-panic
  - id: c4
    type: code-output
    prompt: "Depuis Go 1.21, que renvoie recover après `panic(nil)` ?"
    code: |
      defer func() {
      	r := recover()
      	fmt.Printf("%T\n", r)
      }()
      panic(nil)
    answer: "*runtime.PanicNilError"
    explanation: "Avant Go 1.21, recover renvoyait nil : impossible de savoir qu'une panique avait eu lieu. Depuis, panic(nil) équivaut à panic(new(runtime.PanicNilError)), et un recover qui teste != nil la voit."
    concept: go-panic
---

## Pourquoi c'est important

Un soir, une ligne mal formée dans un fichier d'import fait paniquer le code d'enregistrement de Relay : `assignment to entry in nil map`. La panique remonte, personne ne la rattrape, et **tout le service s'arrête**, avec les cinquante imports en cours des autres clients.

Le lendemain, quelqu'un propose de mettre un `recover` partout « pour ne plus jamais planter ». Mais un programme qui continue après un bug peut écrire des données incohérentes, et le bug n'est jamais corrigé.

`panic` et `recover` ressemblent aux exceptions, mais ne s'utilisent pas comme elles. Cette leçon explique ce qu'ils font, ce qu'ils ne font pas, et où les placer.

## Ce que fait une panique

Une panique est déclenchée par le runtime quand il ne sait pas quoi faire : index hors limites, déréférencement d'un pointeur nil, écriture dans une map nil, division entière par zéro. On peut aussi en déclencher une avec `panic(v)`, où `v` est de n'importe quel type.

Dès qu'une panique survient :

1. la fonction en cours s'arrête ;
2. ses `defer` s'exécutent, du dernier au premier ;
3. puis ceux de la fonction appelante, et ainsi de suite jusqu'en haut de la goroutine ;
4. si personne ne l'a arrêtée, le programme affiche la valeur et la pile d'appels, et s'arrête avec le code de sortie 2.

## recover : arrêter une panique

`recover` renvoie la valeur de la panique en cours et l'arrête. La fonction dont le `defer` a appelé `recover` se termine alors normalement, et son appelant continue :

::checkpoint{id="c1"}

Trois règles, toutes vérifiées avec Go 1.27 :

- `recover` n'a d'effet que **dans une fonction différée**, et **appelé directement par elle**. Dans une fonction utilitaire appelée par le `defer`, il renvoie `nil` et la panique continue ;
- hors panique, `recover` renvoie `nil` ;
- depuis Go 1.21, `panic(nil)` devient une `*runtime.PanicNilError` : `recover() != nil` détecte bien toutes les paniques.

::checkpoint{id="c2"}

::checkpoint{id="c4"}

## Une panique dans une goroutine

Chaque goroutine a sa propre pile, et ses propres `defer`. Une panique remonte seulement la goroutine où elle a lieu. Si personne ne la rattrape **dans cette goroutine**, tout le programme s'arrête, quoi que fasse `main`.

::checkpoint{id="c3"}

Conséquence : toute goroutine qui exécute du code dont tu n'es pas sûr (un job d'un client, un plugin) doit avoir son propre `recover`.

## Quand utiliser panic et recover

Le livre est net : **réserve les paniques aux situations fatales**, et renvoie des erreurs pour tout le reste. Un fichier absent, une entrée invalide, un service indisponible sont des échecs **prévisibles** : ils méritent une `error`, que l'appelant peut traiter. `recover` ne dit pas ce qui a échoué ; il permet seulement de continuer, souvent sur le même bug.

Il y a un cas où `recover` est recommandé : **la frontière**. Une bibliothèque ne laisse pas une panique sortir de son API publique ; un exécuteur de tâches ne laisse pas un job planter tout le service. On rattrape la panique, on la **transforme en erreur** (avec la pile, pour pouvoir corriger le bug), et on laisse l'appelant décider :

```go
func SafeRun(job func() error) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("job panicked: %v\n%s", p, debug.Stack())
		}
	}()
	return job()
}
```

Si la panique vient d'un manque de ressources (mémoire, disque), le plus sûr reste souvent de journaliser et d'arrêter le programme avec `os.Exit(1)`.

## Et les piles d'appels ?

Une erreur Go n'a pas de pile d'appels. Le contexte ajouté avec `%w` à chaque niveau en tient lieu, et c'est souvent plus lisible. Certaines bibliothèques tierces ajoutent une pile aux erreurs (le livre cite `cockroachdb/errors`, affichée avec `%+v`). Le chemin complet des fichiers apparaît alors dans la pile ; l'option `-trimpath` de `go build` le remplace par le nom du package.

> **Sous le capot :** quelques mesures dans le bac à sable du cours (Go 1.27). Une fonction avec `defer` et `recover` qui ne panique pas coûte environ 1,4 ns de plus qu'une fonction sans (3,5 ns contre 2,1 ns), grâce aux « defers en ligne » ajoutés en Go 1.14. Une panique rattrapée coûte environ 225 ns : soixante fois plus qu'un retour d'erreur, ce qui confirme qu'on ne s'en sert pas pour le contrôle. Une panique dans un handler `net/http` est rattrapée par le serveur, qui journalise `http: panic serving 127.0.0.1:…: assignment to entry in nil map` et ferme la connexion : le client ne reçoit **aucune réponse**, pas même un 500. Le livre rapporte qu'en 2015 un membre de l'équipe Go a écrit que l'équipe considère désormais ce `recover` intégré comme une erreur. Enfin, une panique non rattrapée dans une goroutine affiche `panic: …`, la pile de la goroutine avec « created by main.main », et le programme sort avec le code 2.

> **Si tu viens de Java/Groovy :** une panique ressemble à une `RuntimeException` non vérifiée, ou plutôt à une `Error` (le livre fait la comparaison), et `recover` à un `catch (Throwable t)` placé dans un `finally`. Mais il n'y a pas de `catch` ciblé : `recover` attrape **tout**, sans type. En Java, une exception non attrapée dans un thread arrête ce thread seulement ; en Go, une panique non rattrapée dans une goroutine arrête **tout le programme**. Et le réflexe Java « attraper pour continuer » n'a pas cours : en Go, un échec prévisible est une `error`, pas une panique.

> **Dans Laravel Go :** le framework applique la règle de la frontière. Si un handler ou un middleware panique, il rattrape la panique, rapporte une `*web.PanicError` qui garde la valeur et la pile, et répond 500 en continuant à servir les autres requêtes ; la documentation ajoute : « return errors for failures you anticipate and reserve panics for bugs ». Il ne rattrape **pas** une panique dans une goroutine que tu lances toi-même : elle arrête le processus. D'où le package `task` : « A panic in the function comes back to you as an error that responds with a 500, where a panic in a goroutine of your own ends the whole process » ([Error Handling](https://laravel.com/go/docs/errors), [Tasks](https://laravel.com/go/docs/tasks)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Paniquer pour un échec prévisible** (fichier absent, entrée invalide) : renvoie une erreur.
- **Appeler `recover` dans une fonction utilitaire** : il renvoie `nil`, la panique continue.
- **Compter sur le `recover` de `main` pour les goroutines** : il ne les protège pas.
- **Avaler une panique sans trace** : garde la valeur et la pile (`debug.Stack()`), sinon le bug restera.
- **Continuer après une panique due à un manque de ressources** : journalise et arrête.

## À retenir

- Une panique remonte les `defer` de sa goroutine, puis arrête le programme.
- `recover` ne fonctionne que dans une fonction différée, appelé directement.
- Une panique non rattrapée dans n'importe quelle goroutine arrête tout.
- Panique pour les bugs, erreur pour les échecs prévisibles.
- À la frontière (API, exécuteur de tâches), transforme la panique en erreur avec sa pile.

## Pour aller plus loin

- [Le blog Go : Defer, Panic, and Recover](https://go.dev/blog/defer-panic-and-recover)
- [La spécification : gestion des paniques](https://go.dev/ref/spec#Handling_panics)
- [La documentation de runtime/debug.Stack](https://pkg.go.dev/runtime/debug#Stack)

> **Source :** *Learning Go*, 2e éd., chapitre 9, pages 242 à 245.
