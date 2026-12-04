---
id: go-ch12-l01
title: "Le contexte : un paramètre qui dit quand s'arrêter"
source: { chapter: 14, pages: "373-376" }
duration_min: 40
concepts:
  - id: go-context-interface
    label: "context.Context est une interface de quatre méthodes : Deadline, Done, Err et Value ; ce n'est pas une fonction du langage, juste une valeur passée en paramètre"
  - id: go-context-parameter
    label: "Par convention, le contexte est le premier paramètre d'une fonction et s'appelle ctx ; on le passe tel quel aux fonctions appelées, sans le ranger dans une struct"
  - id: go-context-background
    label: "context.Background() crée un contexte vide, à utiliser seulement au point d'entrée (main, test) ; context.TODO() marque un endroit à corriger et n'a rien à faire en production"
  - id: go-context-tree
    label: "Un contexte est immuable : chaque fonction With… enveloppe un parent et renvoie un enfant ; les contextes forment un arbre où l'annulation descend vers les enfants et ne remonte jamais"
  - id: go-context-http
    label: "Côté serveur, r.Context() donne le contexte de la requête, annulé quand le client part ou quand le handler a fini ; un middleware le remplace avec r.WithContext ; côté client, http.NewRequestWithContext le transmet"
glossary:
  - term: "contexte"
    definition: "Valeur de type context.Context qui accompagne un travail : jusqu'à quand il a le droit de tourner, s'il a été annulé, et quelques données liées à la requête."
  - term: "métadonnée de requête"
    definition: "Information qui accompagne une requête sans faire partie de son contenu métier : identifiant de suivi, utilisateur authentifié, échéance."
  - term: "thread-local"
    definition: "Variable dont chaque thread a sa propre copie. Java s'en sert pour transporter des métadonnées de requête ; Go n'en a pas."
visuals: [go-ch12-context-tree]
labs: [go-ch12-l01-lab-thread-the-context]
xp: 50
checkpoints:
  - id: c1
    type: single
    prompt: "Dans un handler HTTP, d'où doit venir le contexte que tu passes à ta logique métier ?"
    choices:
      - "De context.Background(), créé au début du handler"
      - "De r.Context() : il est annulé quand le client abandonne la requête, et il transporte ce que les middlewares y ont ajouté"
      - "D'une variable globale initialisée dans main"
      - "De context.TODO(), en attendant mieux"
    answer: 1
    explanation: "Un nouveau context.Background() ne sait rien de la requête : il ne sera jamais annulé, et il ne contient aucune des valeurs ajoutées par les middlewares."
    concept: go-context-http
  - id: c2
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
      	ctx := context.Background()
      	ctx2, cancel := context.WithTimeout(ctx, time.Second)
      	defer cancel()

      	fmt.Println(ctx)
      	fmt.Println(ctx.Done() == nil, ctx2.Done() == nil)
      	_, ok := ctx.Deadline()
      	fmt.Println(ok, ctx2.Err())
      }
    answer: |
      context.Background
      true false
      false <nil>
    explanation: "Background ne peut jamais être annulé : Done renvoie nil, et Deadline répond ok = false. ctx2 a un canal Done, mais il n'est pas encore fermé : Err vaut nil tant que la seconde n'est pas écoulée."
    concept: go-context-interface
  - id: c3
    type: single
    prompt: "Un handler lance `go sendWebhook(r.Context(), job)` puis répond 202 tout de suite. Le webhook échoue toujours avec `context canceled`. Pourquoi ?"
    choices:
      - "Le serveur distant refuse les requêtes"
      - "Le contexte de la requête est annulé dès que le handler a fini : la goroutine hérite d'un contexte déjà terminé ou sur le point de l'être"
      - "Une goroutine ne peut pas recevoir de contexte"
      - "r.Context() vaut nil après WriteHeader"
    answer: 1
    explanation: "Vérifié avec Go 1.27 : une goroutine qui attend r.Context().Done() reçoit context canceled dès le retour du handler. Pour un travail qui doit survivre à la réponse, la leçon sur les valeurs présente context.WithoutCancel."
    concept: go-context-http
  - id: c4
    type: multiple
    prompt: "Lesquelles de ces signatures suivent les conventions du contexte ?"
    choices:
      - "`func (s *Store) Find(ctx context.Context, id string) (Job, error)`"
      - "`func (s *Store) Find(id string, ctx context.Context) (Job, error)`"
      - "`type Store struct { ctx context.Context }` puis `func (s *Store) Find(id string) (Job, error)`"
      - "`func Notify(ctx context.Context, j Job) error`"
    answer: [0, 3]
    explanation: "Le contexte vient en premier et s'appelle ctx. Le ranger dans une struct le fige au moment de la construction : chaque appel utiliserait le contexte d'une requête déjà terminée."
    concept: go-context-parameter
  - id: c5
    type: single
    prompt: "Un middleware écrit `ctx := addTrace(r.Context())`, puis `r.WithContext(ctx)`, puis `next.ServeHTTP(w, r)`. Le handler ne voit pas la trace. Pourquoi ?"
    choices:
      - "WithContext ne fonctionne qu'avant ParseForm"
      - "WithContext ne modifie pas r : il renvoie une nouvelle requête, ignorée ici. Il faut r = r.WithContext(ctx)"
      - "Il faut appeler next avant WithContext"
      - "Le contexte d'une requête ne peut pas être remplacé"
    answer: 1
    explanation: "Comme les contextes, la requête n'est pas modifiée sur place : WithContext renvoie une copie qui porte le nouveau contexte."
    concept: go-context-http
---

## Pourquoi c'est important

Un client de Relay demande la relance d'un job, puis ferme son navigateur au bout d'une seconde. Côté serveur, rien ne s'arrête : la requête à la base continue, l'appel au service distant attend sa réponse pendant trente secondes. Multiplie par mille clients impatients, et le serveur passe son temps à travailler pour personne.

Pour s'arrêter, le code doit savoir **quand** son travail n'est plus utile. Et un serveur a souvent besoin de faire suivre quelques informations le long d'une requête, comme un identifiant de suivi. Go règle ces deux besoins avec un seul outil : le **contexte**.

## Pas de magie : un paramètre

Beaucoup de langages rangent ces informations dans des variables **thread-local**, attachées au thread qui exécute la requête. Go ne peut pas : une goroutine n'a pas d'identité qu'on pourrait utiliser comme clé. Et le livre ajoute que ces variables « ressemblent à de la magie » : une valeur entre à un endroit et ressort ailleurs.

Le contexte est donc une simple valeur, que l'on passe en paramètre. Par convention, c'est **le premier paramètre**, et il s'appelle `ctx` :

```go
func logic(ctx context.Context, info string) (string, error) {
	// …
}
```

C'est le pendant de l'autre convention de Go : l'erreur est la dernière valeur de retour.

## L'interface

`context.Context` est une interface de quatre méthodes :

```go
type Context interface {
	Deadline() (deadline time.Time, ok bool) // l'échéance, s'il y en a une
	Done() <-chan struct{}                    // fermé quand le travail doit s'arrêter
	Err() error                               // nil tant que Done n'est pas fermé, puis la raison
	Value(key any) any                        // une donnée liée à la requête
}
```

Retiens surtout `Done` : c'est un canal qui **se ferme** au moment où il faut s'arrêter. Une lecture sur un canal fermé répond tout de suite, ce qui permet de l'attendre dans un `select`, comme au module sur la concurrence. Les leçons suivantes détaillent chaque méthode.

## D'où vient le premier contexte ?

Au point d'entrée du programme (`main`, une commande, un test), il n'existe encore aucun contexte. `context.Background()` en crée un vide : jamais annulé, sans échéance, sans valeur.

`context.TODO()` crée le même contexte vide, mais il dit autre chose : « je ne sais pas encore d'où le contexte doit venir ». C'est un marqueur temporaire. Le livre est net : pas de `context.TODO` en production.

::checkpoint{id="c2"}

## Un arbre de contextes

Un contexte est **immuable**. Pour ajouter une échéance, une possibilité d'annulation ou une valeur, une fonction du package `context` **enveloppe** le contexte existant et renvoie un nouveau contexte, son enfant :

```go
ctx, cancel := context.WithTimeout(parent, 2*time.Second)
defer cancel()
```

Comme chaque fonction enveloppe à son tour le contexte qu'elle a reçu, les contextes d'un programme forment un **arbre**, avec `Background` à la racine. Trois règles en découlent :

1. quand un contexte est annulé, **tous ses descendants** le sont aussi ;
2. l'annulation **ne remonte jamais** vers le parent ;
3. `Value` cherche la clé dans le contexte, puis dans son parent, et ainsi de suite jusqu'à la racine.

Le visuel montre l'arbre d'une requête. Annule un nœud, avance l'horloge, et interroge les méthodes depuis différents nœuds :

::visual{id="go-ch12-context-tree"}

Le contexte ne sert qu'à faire **descendre** des informations vers le code appelé. Il ne remonte jamais de résultat : pour ça, il y a les valeurs de retour.

## Le contexte dans un serveur HTTP

Le contexte est arrivé dans Go bien après `net/http`. La promesse de compatibilité interdisait de changer l'interface `http.Handler`. L'équipe Go a donc ajouté deux méthodes à `*http.Request` :

- `r.Context()` renvoie le contexte de la requête ;
- `r.WithContext(ctx)` renvoie **une copie** de la requête qui porte un autre contexte.

Le serveur annule `r.Context()` quand le client ferme la connexion, et quand le handler a terminé. Dans un handler, c'est donc le point de départ de tout le travail :

```go
func (s Service) retry(w http.ResponseWriter, r *http.Request) {
	err := s.Retry(r.Context(), r.PathValue("id"))
	// …
}
```

::checkpoint{id="c1"}

Un middleware qui veut enrichir le contexte suit ce modèle :

```go
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		// envelopper ctx…
		r = r.WithContext(ctx)
		next.ServeHTTP(w, r)
	})
}
```

::checkpoint{id="c5"}

Côté client, tu connais déjà `http.NewRequestWithContext` : il attache le contexte à la requête sortante, et `client.Do` s'arrête quand ce contexte est annulé. En faisant suivre le contexte de la requête entrante jusqu'à la requête sortante, l'abandon d'un client arrête toute la chaîne.

::checkpoint{id="c3"}

## Où ne pas mettre le contexte

Le contexte appartient à **un appel**, pas à un objet. Un `Store` qui garderait un contexte dans un champ utiliserait celui de la requête qui l'a créé, terminée depuis longtemps. La documentation du package le dit : ne range pas un contexte dans une struct, passe-le à chaque fonction qui en a besoin.

::checkpoint{id="c4"}

> **Sous le capot :** vérifié avec Go 1.27. `fmt.Println(context.Background())` affiche `context.Background`, et un contexte enveloppé décrit toute sa chaîne, par exemple `context.Background.WithValue(main.key, ana).WithCancel`. C'est pratique pour comprendre d'où vient un contexte en débogage. Autre détail : `go vet` refuse un `cancel` ignoré (`ctx, _ := context.WithCancel(…)`) avec le message « the cancel function returned by context.WithCancel should be called, not discarded, to avoid a context leak ». Mais `go test` ne lance pas cette vérification : lance `go vet` toi-même.

> **Si tu viens de Java/Groovy :** le contexte remplace ce que Java range dans des `ThreadLocal` : le `MDC` de SLF4J, le `SecurityContextHolder` de Spring Security, la transaction courante. En Go, rien n'est caché : une fonction qui a besoin du contexte le déclare dans sa signature. L'annulation correspond à `Thread.interrupt()` ou à `Future.cancel(true)`, mais coopérative et explicite : le code appelé surveille `ctx.Done()`.

> **Dans Laravel Go :** chaque requête et chaque commande s'exécutent dans leur propre contexte : « In a handler, the request r is that context ». La documentation reprend la convention du premier paramètre : « give the function a ctx context.Context as its first parameter », et conseille de préférer un `context.Context` à la requête elle-même, car « A function that takes a *web.Request can only run during a request, while a function that takes a context also runs from a job, a command, or a test » ([The Context](https://laravel.com/go/docs/context)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Créer un `context.Background()` au milieu du code** : la chaîne d'annulation est coupée.
- **Ranger le contexte dans une struct** au lieu de le passer à chaque appel.
- **Oublier de réaffecter** `r = r.WithContext(ctx)`.
- **Laisser des `context.TODO()`** en production.
- **Lancer une goroutine avec `r.Context()`** pour un travail qui doit survivre à la réponse.

## À retenir

- Le contexte est le premier paramètre, `ctx`, passé tel quel jusqu'au bout de la chaîne.
- `Background` au point d'entrée seulement ; `TODO` jamais en production.
- Les `With…` enveloppent : un arbre où l'annulation descend et ne remonte jamais.
- Dans un handler, tout part de `r.Context()` ; vers l'extérieur, `http.NewRequestWithContext`.

## Pour aller plus loin

- [La documentation du package context](https://pkg.go.dev/context)
- [Le blog Go : Go Concurrency Patterns: Context](https://go.dev/blog/context)
- [Le blog Go : Contexts and structs](https://go.dev/blog/context-and-structs)

> **Source :** *Learning Go*, 2e éd., chapitre 14, pages 373 à 376.
