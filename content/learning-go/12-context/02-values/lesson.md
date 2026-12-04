---
id: go-ch12-l02
title: "Les valeurs du contexte : des métadonnées, pas des paramètres cachés"
source: { chapter: 14, pages: "376-382" }
duration_min: 45
concepts:
  - id: go-context-value
    label: "context.WithValue(parent, clé, valeur) renvoie un enfant qui porte une paire ; ctx.Value(clé) la cherche en remontant la chaîne jusqu'à la racine, et renvoie nil si elle n'existe pas"
  - id: go-context-keys
    label: "Une clé de contexte doit être d'un type non exporté (type ctxKey int avec iota, ou type userKey struct{}) : deux packages ne peuvent alors jamais écrire sous la même clé"
  - id: go-context-value-api
    label: "Un package expose ses valeurs par une paire de fonctions, ContextWithX et XFromContext, qui cachent la clé et l'assertion de type"
  - id: go-context-value-usage
    label: "Le contexte transporte des métadonnées de gestion (identifiant de suivi, données de journal) ; une donnée dont la logique métier a besoin est extraite dans le handler puis passée en paramètre explicite"
  - id: go-context-withoutcancel
    label: "context.WithoutCancel garde les valeurs d'un contexte mais pas son annulation ni son échéance : utile pour un travail qui doit survivre à la réponse"
glossary:
  - term: "identifiant de suivi"
    definition: "Valeur unique attribuée à une requête et transmise aux services qu'elle appelle, pour retrouver toutes les traces d'un même travail. On parle aussi de request ID ou de correlation ID."
  - term: "collision de clés"
    definition: "Deux morceaux de code qui rangent des valeurs différentes sous la même clé : l'un écrase ou lit la valeur de l'autre sans le savoir."
visuals: []
labs: [go-ch12-l02-lab-request-tracing]
xp: 60
checkpoints:
  - id: c1
    type: code-output
    prompt: "Qu'affiche ce programme ?"
    code: |
      package main

      import (
      	"context"
      	"fmt"
      )

      type key int

      const userKey key = 1

      func main() {
      	ctx := context.WithValue(context.Background(), userKey, "ana")
      	ctx2 := context.WithValue(ctx, userKey, "bob")
      	fmt.Println(ctx.Value(userKey), ctx2.Value(userKey), ctx2.Value(1))
      }
    answer: |
      ana bob <nil>
    explanation: "ctx2 masque la valeur de son parent, sans la modifier : ctx garde ana. Et la clé 1 (un int) n'est pas userKey (un key), même si les deux valent 1 : les clés sont comparées avec leur type."
    concept: go-context-keys
  - id: c2
    type: single
    prompt: "Deux bibliothèques rangent chacune une valeur sous la clé `\"id\"`. Que se passe-t-il ?"
    choices:
      - "Le compilateur refuse la seconde"
      - "La dernière écrite masque l'autre : une bibliothèque lit la valeur de l'autre, peut-être d'un autre type, sans erreur"
      - "Value renvoie les deux valeurs dans une tranche"
      - "WithValue panique"
    answer: 1
    explanation: "Une chaîne est un type prédéclaré, partagé par tout le programme. Avec un type de clé non exporté, aucun autre package ne peut fabriquer une clé égale à la tienne."
    concept: go-context-keys
  - id: c3
    type: single
    prompt: "Un middleware place l'utilisateur authentifié dans le contexte. Comment la logique métier `Transfer` doit-elle l'obtenir ?"
    choices:
      - "En appelant UserFromContext(ctx) au fond de Transfer"
      - "Le handler appelle UserFromContext, puis passe l'utilisateur à Transfer en paramètre explicite"
      - "Par une variable globale mise à jour par le middleware"
      - "En relisant le cookie dans Transfer"
    answer: 1
    explanation: "Le livre : « you shouldn't use the context as a way to sneak values past the API ». Une donnée dont la logique dépend doit apparaître dans la signature. Le contexte sert aux métadonnées de gestion, comme l'identifiant de suivi."
    concept: go-context-value-usage
  - id: c4
    type: multiple
    prompt: "Lesquelles de ces données ont leur place dans le contexte ?"
    choices:
      - "L'identifiant de suivi de la requête, pour les journaux et les appels sortants"
      - "La connexion à la base de données"
      - "Le montant d'un virement"
      - "L'identifiant de trace d'un outil de traçage distribué"
    answer: [0, 3]
    explanation: "Les métadonnées qui servent à gérer l'application traversent la logique métier sans qu'elle les connaisse. Une dépendance (la base) s'injecte dans une struct ; une donnée métier (le montant) est un paramètre."
    concept: go-context-value-usage
  - id: c5
    type: single
    prompt: "Après la réponse, le handler doit envoyer un webhook, en gardant l'identifiant de suivi dans les journaux. Quel contexte donner à la goroutine ?"
    choices:
      - "r.Context() : il contient l'identifiant"
      - "context.Background() : il ne sera jamais annulé"
      - "context.WithoutCancel(r.Context()) : les valeurs restent, l'annulation de la requête ne s'applique plus"
      - "context.TODO()"
    answer: 2
    explanation: "r.Context() sera annulé à la fin du handler ; Background perd l'identifiant. WithoutCancel (Go 1.21) garde les valeurs sans l'annulation ni l'échéance. Ajoute-lui ensuite un délai à toi avec WithTimeout."
    concept: go-context-withoutcancel
---

## Pourquoi c'est important

Un client écrit au support : « ma relance a échoué à 10 h 14 ». Dans les journaux de Relay, des milliers de lignes à cette minute-là, mêlant des centaines de requêtes. Pour retrouver les siennes, chaque ligne devrait porter un **identifiant de suivi**, attribué à l'arrivée de la requête et recopié dans chaque appel sortant.

Ajouter un paramètre `requestID` à toutes les fonctions ? Ce serait polluer la logique métier avec une information qui ne la concerne pas, et ça ne marcherait pas avec les bibliothèques qui ne connaissent pas ce paramètre. C'est le rôle des **valeurs du contexte**.

## Ranger et lire une valeur

```go
ctx = context.WithValue(ctx, requestIDKey, "r-42")

id, ok := ctx.Value(requestIDKey).(string)
```

`WithValue` ne modifie pas `ctx` : il renvoie un enfant qui porte la paire. `Value` cherche la clé dans le contexte, puis dans son parent, et ainsi de suite. Si aucun maillon n'a la clé, il renvoie `nil`. La clé et la valeur sont de type `any` : il faut une assertion de type, avec la forme « comma ok ».

::checkpoint{id="c1"}

> **Sous le capot :** la recherche est linéaire. Mesuré avec Go 1.27 : 3 ns pour une clé dans le premier maillon, 13 ns à travers 10 maillons, 156 ns à travers 100. Le livre le dit : si ton programme empile des dizaines de valeurs, c'est le signe qu'il faut le revoir, pas d'optimiser `Value`.

## Des clés qui ne peuvent pas entrer en collision

Comme pour une map, la clé doit être comparable. Mais n'utilise pas une chaîne comme `"id"` : n'importe quel package peut écrire la même.

::checkpoint{id="c2"}

La solution : une clé d'un **type non exporté**. Aucun code hors de ton package ne peut fabriquer une valeur de ce type, donc aucune collision n'est possible. Deux formes sont courantes :

```go
// plusieurs clés : un type entier et iota
type ctxKey int

const (
	_ ctxKey = iota
	requestIDKey
	userKey
)

// une seule clé : une struct vide
type userKey struct{}
```

## Une API autour de la clé

La clé reste privée. Le package expose deux fonctions, dont les noms suivent une convention que le livre recommande : `ContextWith…` pour ajouter, `…FromContext` pour lire.

```go
func ContextWithUser(ctx context.Context, user string) context.Context {
	return context.WithValue(ctx, userKey, user)
}

func UserFromContext(ctx context.Context) (string, bool) {
	user, ok := ctx.Value(userKey).(string)
	return user, ok
}
```

L'assertion de type est faite une fois, au bon endroit, et personne ne peut ranger une valeur du mauvais type sous ta clé.

Un middleware place ensuite la valeur, en réutilisant le nom `ctx`, comme le veut l'usage :

```go
ctx := r.Context()
ctx = ContextWithUser(ctx, user)
r = r.WithContext(ctx)
next.ServeHTTP(w, r)
```

## Quoi mettre dans le contexte ?

C'est la question qui compte. La règle du livre :

- une donnée **dont la logique métier a besoin** (l'utilisateur qui fait un virement, son montant) : le handler la lit dans le contexte, puis la passe **en paramètre explicite**. Le livre : « you shouldn't use the context as a way to sneak values past the API » ;
- une donnée **de gestion** (identifiant de suivi, informations pour les journaux et le traçage) peut rester dans le contexte. Elle traverse la logique métier sans que celle-ci la connaisse, et elle est là quand on écrit un journal ou qu'on appelle un autre service.

::checkpoint{id="c3"}

Ce qui n'a rien à faire dans le contexte : les dépendances (une connexion à la base, un client HTTP), qui s'injectent dans une struct, et les paramètres facultatifs d'une fonction.

::checkpoint{id="c4"}

## L'identifiant de suivi, de bout en bout

Le modèle du livre a trois pièces, toutes dans un même petit package :

1. un **middleware** lit l'en-tête de suivi de la requête entrante, ou en crée un, et le range dans le contexte ;
2. un **logger** qui reçoit un contexte ajoute l'identifiant à chaque ligne ;
3. une fonction qui **décore les requêtes sortantes** recopie l'identifiant dans leurs en-têtes.

La logique métier, elle, ne fait que passer `ctx`. Seul `main` sait que ces pièces vont ensemble. Avec `log/slog`, la pièce 2 est un `slog.Handler` qui enveloppe un autre handler : sa méthode `Handle(ctx, record)` reçoit le contexte passé à `log.InfoContext(ctx, …)`. Le lab la construit.

## Un travail qui survit à la réponse

Le contexte d'une requête est annulé à la fin du handler. Pour un travail lancé en arrière-plan, comme un webhook, il faut un contexte qui garde les valeurs (l'identifiant, pour les journaux) mais pas l'annulation. `context.WithoutCancel(ctx)`, arrivé avec Go 1.21, fait exactement ça : vérifié avec Go 1.27, le contexte obtenu a `Err() == nil` et pas d'échéance, même quand son parent est annulé, et il garde les valeurs.

::checkpoint{id="c5"}

Un travail sans limite de temps est un risque : donne-lui ensuite une échéance à lui, avec `context.WithTimeout`, que la leçon sur les délais détaille.

> **Si tu viens de Java/Groovy :** `ContextWithUser` / `UserFromContext` jouent le rôle du `SecurityContextHolder` de Spring, et l'identifiant de suivi celui du `MDC` de SLF4J. Différence majeure : en Java, ces valeurs suivent le **thread** et disparaissent si tu passes le travail à un autre thread (il faut alors recopier le `MDC` à la main). En Go, elles suivent le **contexte** : une goroutine qui reçoit `ctx` les a automatiquement.

> **Dans Laravel Go :** le framework applique la même règle des clés privées : « Keep the context key private to one package, and give that package a function that reads the value, so no other package can overwrite the value or read it as the wrong type ». Son exemple utilise une clé `type contextKey struct{}`. Pour le travail d'arrière-plan, il met en garde : « If you pass r, the goroutine's queries fail as soon as the response is sent, because the request's context has ended by then » ([The Context](https://laravel.com/go/docs/context)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Une chaîne ou un `int` comme clé** : collision possible avec n'importe quel package.
- **Exporter la clé** au lieu d'exposer `ContextWith…` / `…FromContext`.
- **Faire passer des paramètres métier par le contexte**, ce qui les cache de la signature.
- **Oublier `r = r.WithContext(ctx)`** dans le middleware.
- **Envelopper un `slog.Handler` sans redéfinir `WithAttrs` et `WithGroup`** : après `log.With(…)`, l'enveloppe disparaît.
- **Lancer un travail d'arrière-plan avec `r.Context()`**, ou avec `Background()`, qui perd l'identifiant.

## À retenir

- `WithValue` enveloppe ; `Value` remonte la chaîne et renvoie `nil` si rien n'est trouvé.
- Clé d'un type non exporté, et une paire `ContextWithX` / `XFromContext`.
- Contexte pour les métadonnées de gestion ; paramètres pour les données métier.
- `context.WithoutCancel` pour garder les valeurs sans l'annulation.

## Pour aller plus loin

- [La documentation de context.WithValue](https://pkg.go.dev/context#WithValue)
- [La documentation de context.WithoutCancel](https://pkg.go.dev/context#WithoutCancel)
- [Le guide d'écriture d'un slog.Handler](https://github.com/golang/example/blob/master/slog-handler-guide/README.md)

> **Source :** *Learning Go*, 2e éd., chapitre 14, pages 376 à 382.
