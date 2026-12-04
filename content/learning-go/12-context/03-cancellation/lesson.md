---
id: go-ch12-l03
title: "Annuler : arrêter le travail devenu inutile"
source: { chapter: 14, pages: "382-387" }
duration_min: 50
concepts:
  - id: go-context-withcancel
    label: "context.WithCancel(parent) renvoie un enfant annulable et sa fonction cancel ; appeler cancel ferme Done de l'enfant et de tous ses descendants ; un second appel ne fait rien"
  - id: go-context-cancel-defer
    label: "Toute fonction cancel doit être appelée, même si le travail a réussi, sinon le contexte fuit ; le réflexe est defer cancel() juste après la création, dans la fonction qui utilise le contexte jusqu'au bout"
  - id: go-context-done
    label: "Le code surveille l'annulation avec un cas <-ctx.Done() dans chaque select qui peut bloquer : envoi, réception, attente ; ctx.Err() dit ensuite pourquoi"
  - id: go-context-cause
    label: "WithCancelCause donne une fonction cancel(err) ; context.Cause(ctx) renvoie l'erreur du premier appel, alors que ctx.Err() reste context.Canceled"
  - id: go-context-afterfunc
    label: "context.AfterFunc(ctx, f) lance f dans sa propre goroutine quand ctx est annulé ; la fonction stop qu'il renvoie l'empêche de s'exécuter si elle n'a pas encore démarré"
glossary:
  - term: "annulation"
    definition: "Signal envoyé au code qui travaille pour lui dire que son résultat n'est plus attendu. En Go, il est coopératif : le code doit le surveiller."
  - term: "fuite de goroutine"
    definition: "Goroutine bloquée pour toujours (sur un canal que plus personne ne lit, par exemple). Elle garde sa mémoire jusqu'à la fin du programme."
visuals: []
labs: [go-ch12-l03-lab-first-error, go-ch12-l03-lab-leaky-poller]
xp: 60
checkpoints:
  - id: c1
    type: code-output
    prompt: "Qu'affiche ce programme ?"
    code: |
      package main

      import (
      	"context"
      	"errors"
      	"fmt"
      )

      func main() {
      	ctx, cancel := context.WithCancelCause(context.Background())
      	cancel(errors.New("bad status"))
      	cancel(errors.New("timeout"))
      	fmt.Println(ctx.Err())
      	fmt.Println(context.Cause(ctx))
      }
    answer: |
      context canceled
      bad status
    explanation: "Err reste context.Canceled, pour que le code existant qui teste cette valeur continue de marcher. Cause renvoie l'erreur du premier appel ; les suivants ne l'écrasent pas, comme dans l'exemple du livre."
    concept: go-context-cause
  - id: c2
    type: single
    prompt: "Une fonction écrit `ctx, cancel := context.WithCancel(ctx)`, utilise ctx, et ne rappelle jamais cancel quand tout se passe bien. Quel est le problème ?"
    choices:
      - "Aucun : cancel ne sert qu'en cas d'erreur"
      - "Le contexte fuit : le parent garde une référence vers cet enfant, avec ses ressources, tant qu'il n'est pas lui-même annulé"
      - "Le programme panique à la sortie de la fonction"
      - "ctx est annulé immédiatement"
    answer: 1
    explanation: "Le livre : appelle toujours cancel, que le traitement réussisse ou non, sinon le programme fuit de la mémoire et des goroutines. defer cancel() juste après la création règle le problème. go vet signale un cancel ignoré."
    concept: go-context-cancel-defer
  - id: c3
    type: single
    prompt: "Une goroutine fait `results <- r` puis vérifie `ctx.Done()`. Le consommateur abandonne et annule ctx. Que devient la goroutine ?"
    choices:
      - "Elle voit l'annulation et s'arrête"
      - "Elle reste bloquée pour toujours sur l'envoi : personne ne lit plus, et la vérification de ctx.Done() n'est jamais atteinte"
      - "L'envoi échoue avec une erreur"
      - "Le canal est fermé automatiquement"
    answer: 1
    explanation: "Une opération qui peut bloquer doit être dans un select avec un cas <-ctx.Done(). C'est le bug principal du lab de débogage."
    concept: go-context-done
  - id: c4
    type: single
    prompt: "Pourquoi `Cause` est-il une fonction du package (`context.Cause(ctx)`) et pas une méthode `ctx.Cause()` ?"
    choices:
      - "Par souci de performance"
      - "Ajouter une méthode à l'interface Context aurait cassé toutes les implémentations existantes ; une fonction du package n'oblige personne à changer"
      - "Parce que les interfaces ne peuvent pas renvoyer d'erreur"
      - "Parce que Cause est réservé aux tests"
    answer: 1
    explanation: "Le livre en fait une leçon de conception : pour faire évoluer une API, choisis la voie qui gêne le moins ses utilisateurs."
    concept: go-context-cause
  - id: c5
    type: code-output
    prompt: "Qu'affiche ce programme ?"
    code: |
      package main

      import (
      	"context"
      	"fmt"
      	"time"
      )

      func main() {
      	a, cancelA := context.WithCancel(context.Background())
      	b, cancelB := context.WithCancel(context.Background())
      	context.AfterFunc(a, func() { fmt.Println("cleanup A") })
      	stop := context.AfterFunc(b, func() { fmt.Println("cleanup B") })

      	fmt.Println(stop())
      	cancelA()
      	cancelB()
      	time.Sleep(10 * time.Millisecond)
      	fmt.Println("end")
      }
    answer: |
      true
      cleanup A
      end
    explanation: "stop() renvoie true : il a empêché la fonction de B de démarrer. Celle de A s'exécute dans sa propre goroutine après cancelA ; la pause laisse le temps de l'afficher."
    concept: go-context-afterfunc
---

## Pourquoi c'est important

Le tableau de bord d'un client demande cinq jobs au service distant, en parallèle. Le deuxième appel échoue au bout de 20 millisecondes : la page affichera une erreur, quoi qu'il arrive. Pourtant, les trois autres appels continuent pendant 5 secondes, occupent des connexions, et leurs résultats partent à la poubelle.

Il faut pouvoir dire au code qui travaille : « arrête, ton résultat n'est plus attendu ». C'est l'**annulation**.

## Créer un contexte annulable

```go
ctx, cancel := context.WithCancel(parent)
defer cancel()
```

`WithCancel` renvoie un enfant de `parent` et une fonction `cancel`. Appeler `cancel` annule l'enfant et tous ses descendants, comme dans l'arbre de la première leçon. Un second appel ne fait rien : on peut appeler `cancel` depuis plusieurs endroits sans danger.

**Toute** fonction `cancel` doit être appelée, même si tout s'est bien passé. Le parent garde une trace de chaque enfant annulable jusqu'à ce que l'un des deux soit annulé : sans appel, le livre prévient que le programme fuit de la mémoire et des goroutines. Le réflexe : `defer cancel()` juste après la création.

::checkpoint{id="c2"}

Attention au « juste après » : le `defer` doit être dans la fonction qui **utilise** le contexte jusqu'au bout. Une fonction qui démarre une goroutine et rend la main tout de suite ne doit pas annuler en sortant ; elle renvoie `cancel` à son appelant. Le lab de débogage contient ce bug.

## Surveiller l'annulation

Annuler ne stoppe pas une goroutine de force : Go n'a aucun moyen d'arrêter du code de l'extérieur. L'annulation est **coopérative** : le code doit surveiller `ctx.Done()`, un canal fermé au moment de l'annulation.

Chaque opération qui peut bloquer reçoit donc un cas de plus dans un `select` :

```go
select {
case results <- r:
case <-ctx.Done():
	return ctx.Err()
}
```

Sans ce `select`, une goroutine bloquée sur un envoi que plus personne ne lira reste bloquée pour toujours : c'est une **fuite de goroutine**.

::checkpoint{id="c3"}

Les bibliothèques bien écrites font ce travail pour toi. Le client HTTP, par exemple, arrête la requête dès que son contexte est annulé, et `Do` renvoie une erreur qui enveloppe `context.Canceled`. Passe le contexte à ces bibliothèques, et l'annulation se propage toute seule.

## L'exemple du livre : la première erreur arrête tout

Deux goroutines appellent chacune un service en boucle et envoient leurs résultats sur un canal. Si l'une reçoit une erreur, elle appelle `cancel()`. La boucle principale lit les résultats jusqu'à l'annulation :

```go
loop:
	for {
		select {
		case s := <-ch:
			fmt.Println("in main:", s)
		case <-ctx.Done():
			fmt.Println("in main: cancelled!")
			break loop
		}
	}
	wg.Wait()
```

L'autre goroutine, en plein appel HTTP, reçoit aussitôt `context canceled` et s'arrête. Ce motif est si courant que l'équipe Go l'a emballé dans `errgroup`, du module `golang.org/x/sync`. Le premier lab te le fait écrire.

## Dire pourquoi : WithCancelCause

`ctx.Err()` ne dit que `context canceled`. Pour savoir **pourquoi**, Go 1.20 a ajouté `WithCancelCause`, dont la fonction d'annulation reçoit une erreur, et `context.Cause` pour la relire :

```go
ctx, cancel := context.WithCancelCause(context.Background())
defer cancel(nil)
// …
cancel(errors.New("bad status"))
```

::checkpoint{id="c1"}

`Cause` est une fonction du package, pas une méthode. Ajouter une méthode à l'interface `Context` aurait cassé toutes ses implémentations existantes.

::checkpoint{id="c4"}

> **Sous le capot :** vérifié avec Go 1.27. Si l'on annule avec `cancel(nil)`, `context.Cause` renvoie `context.Canceled`. Si le contexte n'a jamais été annulé, `Cause` renvoie `nil`. Et pour un contexte enfant, `Cause` renvoie la cause de l'annulation qui l'a atteint, même si elle vient d'un ancêtre.

## Réagir à l'annulation : AfterFunc

Parfois, il faut faire quelque chose au moment de l'annulation, sans goroutine qui attend `Done` exprès : fermer une connexion, réveiller un `sync.Cond`. `context.AfterFunc(ctx, f)` (Go 1.21) lance `f` dans sa propre goroutine quand `ctx` est annulé. Il renvoie une fonction `stop` qui empêche `f` de démarrer, et renvoie `true` si elle l'a effectivement empêchée.

::checkpoint{id="c5"}

> **Si tu viens de Java/Groovy :** l'annulation ressemble à `Thread.interrupt()` : coopérative, elle ne fait rien si le code ne la vérifie pas. Mais elle concerne tout un arbre de travail, pas un thread, et elle traverse les appels réseau. `errgroup` joue le rôle d'un `CompletableFuture.allOf` qui annulerait les autres futures dès le premier échec, ou d'un `StructuredTaskScope.ShutdownOnFailure`, en préversion depuis Java 21.

> **Dans Laravel Go :** le framework rappelle la même limite : « Go can't stop a running function from outside, so canceling the context doesn't end your handler. Instead, it ends the work that watches the context ». Une requête à la base ou un appel HTTP qui reçoivent le contexte s'arrêtent d'eux-mêmes ([The Context](https://laravel.com/go/docs/context)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Ne pas appeler `cancel`** quand tout va bien.
- **`defer cancel()` dans une fonction qui rend la main** avant la fin du travail.
- **Un envoi ou une réception sans cas `<-ctx.Done()`** : fuite de goroutine.
- **Comparer avec `==`** : `err == context.Canceled` échoue si l'erreur a été enveloppée, comme celles du client HTTP. Utilise `errors.Is`.
- **Compter sur `ctx.Err()`** pour connaître la raison : utilise `WithCancelCause` et `context.Cause`.

## À retenir

- `ctx, cancel := context.WithCancel(parent)`, puis `defer cancel()`.
- L'annulation est coopérative : un `<-ctx.Done()` dans chaque `select` qui peut bloquer.
- Passe le contexte aux bibliothèques : elles s'arrêtent d'elles-mêmes.
- `WithCancelCause` et `context.Cause` pour savoir pourquoi ; la première cause gagne.
- `context.AfterFunc` pour réagir à l'annulation.

## Pour aller plus loin

- [La documentation de context.WithCancelCause](https://pkg.go.dev/context#WithCancelCause)
- [Le package errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup)
- [Le blog Go : Go Concurrency Patterns: Pipelines and cancellation](https://go.dev/blog/pipelines)

> **Source :** *Learning Go*, 2e éd., chapitre 14, pages 382 à 387.
