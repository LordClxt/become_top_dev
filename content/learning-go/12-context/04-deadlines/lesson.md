---
id: go-ch12-l04
title: "Les échéances : limiter le temps d'une requête"
source: { chapter: 14, pages: "387-392" }
duration_min: 45
concepts:
  - id: go-context-withtimeout
    label: "context.WithTimeout(parent, durée) et context.WithDeadline(parent, instant) renvoient un enfant annulé automatiquement à l'échéance, et une fonction cancel qu'il faut appeler quand même"
  - id: go-context-deadline-bounded
    label: "Un enfant ne vit jamais plus longtemps que son parent : son échéance effective est la plus proche de la sienne et de celle de ses ancêtres ; ctx.Deadline() la renvoie avec ok = true"
  - id: go-context-err-sentinels
    label: "ctx.Err() vaut nil tant que le contexte est actif, puis context.Canceled après un cancel explicite, ou context.DeadlineExceeded après une échéance"
  - id: go-context-timeout-cause
    label: "WithTimeoutCause et WithDeadlineCause fixent l'erreur que renverra context.Cause quand l'échéance est atteinte ; Err reste context.DeadlineExceeded"
  - id: go-context-own-code
    label: "Un calcul long qui n'appelle aucune bibliothèque attentive au contexte doit vérifier context.Cause(ctx) à intervalles réguliers, et renvoyer un résultat partiel ou par défaut"
glossary:
  - term: "échéance"
    definition: "Instant après lequel un travail n'a plus le droit de continuer. En anglais : deadline."
  - term: "enveloppe de performance"
    definition: "Temps maximal qu'une requête peut prendre avant que l'utilisateur la juge trop lente. Il sert à fixer les échéances."
visuals: [go-ch12-deadline-budget]
labs: [go-ch12-l04-lab-time-budget]
xp: 60
checkpoints:
  - id: c1
    type: code-output
    prompt: "Le parent expire après 200 ms, l'enfant demande 300 ms. Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"context"
      	"fmt"
      	"time"
      )

      func main() {
      	parent, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
      	defer cancel()
      	child, cancel2 := context.WithTimeout(parent, 300*time.Millisecond)
      	defer cancel2()

      	start := time.Now()
      	<-child.Done()
      	fmt.Println(time.Since(start).Truncate(100*time.Millisecond), child.Err())
      }
    answer: |
      200ms context deadline exceeded
    explanation: "C'est l'exemple du livre, en millisecondes : l'enfant ne peut pas vivre plus longtemps que son parent. Vérifié avec Go 1.27 : child.Deadline() renvoie d'ailleurs exactement l'échéance du parent."
    concept: go-context-deadline-bounded
  - id: c2
    type: single
    prompt: "Un contexte créé avec `WithTimeout(ctx, 5*time.Second)` est annulé au bout d'une seconde par un appel à cancel(). Que vaut ctx.Err() ?"
    choices:
      - "context.DeadlineExceeded"
      - "context.Canceled : l'annulation explicite est arrivée avant l'échéance"
      - "nil, jusqu'aux 5 secondes"
      - "Une erreur qui joint les deux"
    answer: 1
    explanation: "Err dit ce qui s'est passé en premier : Canceled pour un cancel explicite, DeadlineExceeded pour l'échéance."
    concept: go-context-err-sentinels
  - id: c3
    type: code-output
    prompt: "Qu'affiche ce programme ?"
    code: |
      package main

      import (
      	"context"
      	"errors"
      	"fmt"
      	"time"
      )

      var errSlow = errors.New("pricing service too slow")

      func main() {
      	ctx, cancel := context.WithTimeoutCause(context.Background(), 10*time.Millisecond, errSlow)
      	defer cancel()
      	<-ctx.Done()
      	fmt.Println(ctx.Err())
      	fmt.Println(context.Cause(ctx))
      	fmt.Println(errors.Is(ctx.Err(), context.DeadlineExceeded), context.Cause(ctx) == errSlow)
      }
    answer: |
      context deadline exceeded
      pricing service too slow
      true true
    explanation: "Err garde la sentinelle standard, pour le code qui la teste déjà ; Cause porte ton erreur, plus parlante dans un journal."
    concept: go-context-timeout-cause
  - id: c4
    type: single
    prompt: "Une fonction calcule un score sur 10 millions de lignes en mémoire, sans appel réseau. Son contexte expire. Que se passe-t-il si elle ne vérifie jamais le contexte ?"
    choices:
      - "Go l'interrompt à l'échéance"
      - "Elle va jusqu'au bout : rien dans sa boucle ne regarde le contexte. Il faut tester context.Cause(ctx) régulièrement"
      - "Elle panique à l'échéance"
      - "Le ramasse-miettes l'arrête"
    answer: 1
    explanation: "Le livre décrit ce cas : un code qui tourne longtemps doit vérifier le contexte périodiquement, et renvoyer un résultat partiel s'il a un sens."
    concept: go-context-own-code
  - id: c5
    type: single
    prompt: "Que donne `context.WithDeadline(ctx, time.Now().Add(-time.Second))` ?"
    choices:
      - "Une panique : l'instant est dans le passé"
      - "Un contexte déjà terminé, dont Err vaut context.DeadlineExceeded"
      - "Un contexte sans échéance"
      - "Un contexte qui expire dans une seconde"
    answer: 1
    explanation: "Le livre le précise, et Go 1.27 le confirme : le contexte est créé déjà annulé. Il faut tout de même appeler cancel."
    concept: go-context-withtimeout
---

## Pourquoi c'est important

Un serveur est une ressource partagée. Un client qui lance une recherche énorme, ou une base qui ralentit, peut occuper des goroutines, des connexions et de la mémoire au détriment de tous les autres. Le livre liste quatre façons de protéger un serveur :

- limiter le nombre de requêtes simultanées ;
- limiter le nombre de requêtes en attente ;
- limiter **le temps** qu'une requête peut prendre ;
- limiter les ressources (mémoire, disque) qu'une requête utilise.

Les deux premières se font avec des goroutines en nombre fixe et des canaux avec tampon, vus au module sur la concurrence. La troisième, c'est le rôle des **échéances** du contexte. Pour la quatrième, Go ne fournit rien de prêt : `GOMEMLIMIT` limite la mémoire du programme entier, pas d'une requête.

## WithTimeout et WithDeadline

Il faut d'abord connaître ton **enveloppe de performance** : combien de temps une requête peut prendre avant que l'utilisateur la juge trop lente. Ensuite :

```go
ctx, cancel := context.WithTimeout(ctx, 2*time.Second)  // une durée
defer cancel()

ctx, cancel := context.WithDeadline(ctx, closingTime)  // un instant
defer cancel()
```

Le contexte obtenu s'annule tout seul à l'échéance. La fonction `cancel` permet d'arrêter plus tôt, et **il faut l'appeler quand même** : tant qu'elle ne l'est pas, le contexte garde un minuteur actif jusqu'à l'échéance.

::checkpoint{id="c5"}

`ctx.Deadline()` renvoie l'échéance et un booléen, sur le modèle « comma ok » des maps : `false` s'il n'y en a pas.

## Un enfant ne vit pas plus longtemps que son parent

Une requête a 2 secondes. Elle appelle un service, et tu veux limiter cet appel à 3 secondes. Lequel gagne ? Le plus proche : l'enfant est annulé quand son parent l'est.

::checkpoint{id="c1"}

L'intérêt réel des échéances imbriquées est l'inverse : **découper** le temps de la requête. Si l'appel au service de tarification peut prendre les 2 secondes entières, il ne reste rien pour écrire en base et répondre. Mieux vaut lui donner une part du temps, et garder une réserve. Le visuel montre ces échéances en barres de temps ; règle-les, puis déplace l'instant observé :

::visual{id="go-ch12-deadline-budget"}

## Pourquoi s'est-il arrêté ?

`ctx.Err()` renvoie `nil` tant que le contexte est actif. Ensuite, l'une des deux sentinelles :

- `context.Canceled` après un appel explicite à `cancel` ;
- `context.DeadlineExceeded` après l'échéance.

::checkpoint{id="c2"}

Pour une raison plus précise, Go 1.21 a ajouté `WithTimeoutCause` et `WithDeadlineCause` : l'erreur que tu donnes sera renvoyée par `context.Cause` à l'échéance.

::checkpoint{id="c3"}

Le livre montre aussi la combinaison des deux mécanismes : un `WithTimeout` enveloppé par un `WithCancelCause`. Si une goroutine annule avec `cancel(errors.New("bad status"))`, `Cause` renvoie `bad status` ; si c'est l'échéance qui arrive d'abord, `Cause` renvoie `context deadline exceeded`. Dans les deux cas, il faut différer les deux fonctions d'annulation.

## L'annulation dans ton propre code

La plupart du temps, ton code n'a rien à faire de plus : il passe le contexte à la base et au client HTTP, qui surveillent l'annulation eux-mêmes. Le livre identifie deux cas où tu dois agir :

1. une fonction qui lit ou écrit des canaux dans un `select` : ajoute un cas `<-ctx.Done()`, comme à la leçon précédente ;
2. un **calcul long** qui n'appelle rien d'attentif au contexte. Il doit vérifier le contexte de temps en temps :

```go
for i, row := range rows {
	if i%64 == 0 {
		if err := context.Cause(ctx); err != nil {
			return partial, err // un résultat partiel s'il a un sens
		}
	}
	partial += score(row)
}
```

::checkpoint{id="c4"}

Vérifier à chaque tour coûte un peu ; tous les quelques dizaines ou centaines de tours suffit, tant que l'intervalle entre deux vérifications reste court par rapport à l'échéance.

> **Sous le capot :** vérifié avec Go 1.27. `WithDeadline` sur un parent dont l'échéance est plus proche ne crée pas de minuteur : il se contente d'un enfant annulable qui suit le parent, si bien que `child.Deadline()` renvoie exactement celle du parent. Et `go vet` signale aussi un `cancel` ignoré pour `WithTimeout` et `WithDeadline`, pas seulement pour `WithCancel`.

> **Si tu viens de Java/Groovy :** une échéance de contexte ressemble au `timeout` d'un `@Transactional` ou à `CompletableFuture.orTimeout`, mais elle se propage : un seul délai fixé à l'entrée de la requête borne la base, les appels HTTP et les goroutines lancées en chemin. En Java, chaque client a son propre réglage de délai, sans lien avec le temps qu'il reste à la requête.

> **Dans Laravel Go :** chaque route a un délai, et le framework annule le contexte de la requête quand il est dépassé : « Laravel cancels the context when the visitor leaves (by closing the page, for example), when the route's timeout passes, when the server is shutting down and the request is still running at the deadline, and once Laravel has sent the response ». Pour un calcul sans appel, la documentation donne la même consigne que le livre : « A loop that only computes, without waiting on a query or a call, never sees the cancellation. If the loop runs long, check the context yourself on each pass » ([The Context](https://laravel.com/go/docs/context)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Oublier `cancel`** parce que « le délai finira bien par expirer ».
- **Croire qu'un enfant peut prolonger** le délai de son parent.
- **Donner tout le temps restant au premier appel**, sans réserve pour la suite.
- **Un calcul long sans vérification** du contexte.
- **Tester `err == context.DeadlineExceeded`** sur une erreur enveloppée : `errors.Is`.

## À retenir

- `WithTimeout` (une durée) ou `WithDeadline` (un instant), toujours suivis de `defer cancel()`.
- L'échéance effective est la plus proche de toute la chaîne de parents.
- `Err` : `Canceled` ou `DeadlineExceeded` ; `Cause` pour une raison précise, avec les variantes `…Cause`.
- Découpe le temps de la requête entre ses appels, et garde une réserve.
- Un calcul long vérifie `context.Cause(ctx)` à intervalles réguliers.

## Pour aller plus loin

- [La documentation de context.WithDeadlineCause](https://pkg.go.dev/context#WithDeadlineCause)
- [La documentation de context.WithTimeout](https://pkg.go.dev/context#WithTimeout)
- [La documentation de http.Server et de ses délais](https://pkg.go.dev/net/http#Server)

> **Source :** *Learning Go*, 2e éd., chapitre 14, pages 387 à 392.
